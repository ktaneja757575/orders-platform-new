#!/usr/bin/env bash
# Switch the cluster off. The network, the image store, the roles and the state stay.
# Usage: ./scripts/down.sh [stage] [-y]     stage = 4, 5, 6, 7 or 8, -y = do not ask
# With no number the script looks at which files you have and picks the stage.
set -euo pipefail
cd "$(dirname "$0")/.."              # always work from the project root

REGION=ca-central-1

stage=""
yes=""
for arg in "$@"; do
  case "$arg" in
    -y) yes=1 ;;
    *)  stage="$arg" ;;
  esac
done
if [ -z "$stage" ]; then
  stage=4
  [ -f k8s/api.yaml ]     && stage=5
  [ -f k8s/monitor.yaml ] && stage=7
  [ -f k8s/gateway.yaml ] && stage=8
fi

step() { echo; echo "==> $*"; }
echo "Switching the cluster off, stage $stage"

for tool in aws terraform; do
  command -v "$tool" >/dev/null || { echo "Missing tool: $tool"; exit 1; }
done

step "AWS login"
if ! aws sts get-caller-identity >/dev/null 2>&1; then
  echo "Your AWS login is missing or has expired."
  echo "If you use SSO run: aws sso login    Then run this script again."
  exit 1
fi

# Is the cluster reachable right now? (a switched-off cluster makes kubectl wait, so the timeout is short)
up=""
if command -v kubectl >/dev/null && kubectl get nodes --request-timeout=8s >/dev/null 2>&1; then
  up=1
fi

if [ -n "$up" ] && [ "$stage" -ge 5 ] && kubectl get deploy orders-api >/dev/null 2>&1; then
  running=$(kubectl get deploy orders-api -o jsonpath='{.spec.template.spec.containers[0].image}')
  filed=$(awk '$1 == "image:" { print $2; exit }' k8s/api.yaml)
  if [ "$running" != "$filed" ]; then
    echo
    echo "WARNING: the cluster runs     $running"
    echo "         k8s/api.yaml names   $filed"
    echo "Tomorrow's apply starts the version in the file. If you want the running one,"
    echo "put it in k8s/api.yaml and merge it first."
  fi
fi

if [ -z "$yes" ]; then
  printf "\nSwitch the cluster off? Everything inside it is lost. [y/N] "
  read -r reply
  case "$reply" in
    y|Y|yes) ;;
    *) echo "Cancelled. Nothing was changed."; exit 0 ;;
  esac
fi

if [ "$stage" -ge 8 ] && [ -n "$up" ]; then
  step "Delete the load balancer first (Terraform does not know about it)"
  kubectl delete -f k8s/gateway.yaml --ignore-not-found
  tries=0
  while [ "$(kubectl get svc -A --no-headers 2>/dev/null | grep -c LoadBalancer)" -gt 0 ]; do
    tries=$((tries + 1))
    if [ "$tries" -gt 24 ]; then
      echo "A LoadBalancer service is still there. Check: kubectl get svc -A"
      exit 1
    fi
    echo "waiting for the load balancer to go..."
    sleep 5
  done
fi

step "Switching the cluster off (about 10 minutes)"
terraform -chdir=infra apply -var cluster_on=false -auto-approve

step "Checking that nothing still charges"
clusters=$(aws eks list-clusters --region "$REGION" --query 'clusters' --output text)
instances=$(aws ec2 describe-instances --region "$REGION" \
  --filters Name=instance-state-name,Values=running \
  --query 'Reservations[].Instances[].InstanceId' --output text)
balancers=""
if [ "$stage" -ge 8 ]; then
  balancers=$(aws elb describe-load-balancers --region "$REGION" \
    --query 'LoadBalancerDescriptions[].DNSName' --output text)
fi
if [ -n "$clusters$instances$balancers" ]; then
  echo "Something is still there:"
  echo "  clusters:       $clusters"
  echo "  running EC2:    $instances"
  echo "  load balancers: $balancers"
  exit 1
fi
echo "Everything is off. Start again with: ./scripts/up.sh $stage"
