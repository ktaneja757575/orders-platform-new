#!/usr/bin/env bash
# Bring the cluster back and put back everything up to the given stage.
# Usage: ./scripts/up.sh [stage]      stage = 4, 5, 6, 7 or 8
# With no number the script looks at which files you have and picks the stage.
set -euo pipefail
cd "$(dirname "$0")/.."              # always work from the project root

REGION=ca-central-1
CLUSTER=orders

stage="${1:-}"
if [ -z "$stage" ]; then
  stage=4
  [ -f k8s/api.yaml ]     && stage=5
  [ -f k8s/monitor.yaml ] && stage=7
  [ -f k8s/gateway.yaml ] && stage=8
fi

step() { echo; echo "==> $*"; }
echo "Bringing the cluster back, stage $stage"

for tool in aws terraform kubectl; do
  command -v "$tool" >/dev/null || { echo "Missing tool: $tool"; exit 1; }
done
if [ "$stage" -ge 7 ]; then
  command -v helm >/dev/null || { echo "Missing tool: helm"; exit 1; }
fi

step "AWS login"
if ! aws sts get-caller-identity >/dev/null 2>&1; then
  echo "Your AWS login is missing or has expired."
  echo "If you use SSO run: aws sso login    Then run this script again."
  exit 1
fi

step "Cluster and workers (about 15 minutes)"
terraform -chdir=infra apply -var cluster_on=true -auto-approve
aws eks update-kubeconfig --region "$REGION" --name "$CLUSTER"
tries=0
until [ "$(kubectl get nodes --no-headers 2>/dev/null | grep -c ' Ready')" -ge 2 ]; do
  tries=$((tries + 1))
  if [ "$tries" -gt 60 ]; then echo "The workers are not Ready after 10 minutes."; exit 1; fi
  echo "waiting for 2 Ready workers..."
  sleep 10
done
kubectl get nodes

if [ "$stage" -ge 5 ]; then
  step "Database"
  kubectl apply -f k8s/pg.yaml
  kubectl rollout status deploy/pg --timeout=180s
  until kubectl exec deploy/pg -- pg_isready -U postgres >/dev/null 2>&1; do
    echo "the database is starting..."
    sleep 3
  done
  kubectl exec -i deploy/pg -- psql -U postgres orders < migrations/001_orders.sql

  step "Your service"
  kubectl create secret generic orders-secret \
    --from-literal=DATABASE_URL='postgres://postgres:dev@pg:5432/orders?sslmode=disable' \
    --dry-run=client -o yaml | kubectl apply -f -
  kubectl apply -f k8s/api.yaml
  kubectl rollout status deploy/orders-api --timeout=180s
  echo "running image: $(kubectl get deploy orders-api -o jsonpath='{.spec.template.spec.containers[0].image}')"
fi

if [ "$stage" -ge 7 ]; then
  step "Monitoring (a few minutes)"
  helm repo add prometheus-community https://prometheus-community.github.io/helm-charts --force-update >/dev/null
  helm upgrade --install mon prometheus-community/kube-prometheus-stack \
    -n monitoring --create-namespace --wait --timeout 10m
  kubectl apply -f k8s/monitor.yaml
  if [ -f k8s/alert.yaml ]; then
    kubectl apply -f k8s/alert.yaml
  fi
fi

if [ "$stage" -ge 8 ]; then
  step "Front door (Envoy Gateway)"
  helm upgrade --install eg oci://docker.io/envoyproxy/gateway-helm --version v1.10.1 \
    -n envoy-gateway-system --create-namespace
  kubectl wait --timeout=5m -n envoy-gateway-system deployment/envoy-gateway --for=condition=Available
  kubectl apply -f k8s/gateway.yaml
  kubectl apply -f k8s/netpol.yaml
  echo "The Gateway gets a new address every time:"
  kubectl get gateway eg
fi

echo
echo "Done. The cluster costs about \$0.25 an hour. Switch it off with: ./scripts/down.sh $stage"
