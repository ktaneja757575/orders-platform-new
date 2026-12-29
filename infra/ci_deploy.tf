# 1. the AWS door: may the pipeline role ask EKS "does cluster orders exist?"
data "aws_iam_policy_document" "deploy" {
  statement {
    actions   = ["eks:DescribeCluster"]
    resources = ["arn:aws:eks:ca-central-1:*:cluster/orders"] # this one cluster only
  }
}

resource "aws_iam_role_policy" "deploy" {
  name   = "look-at-cluster"
  role   = aws_iam_role.ci.id
  policy = data.aws_iam_policy_document.deploy.json
}

# 2. the Kubernetes door: what may the role do INSIDE the cluster?
resource "aws_eks_access_entry" "ci" {
  count         = var.cluster_on ? 1 : 0 # exists only while the cluster exists
  cluster_name  = aws_eks_cluster.main[0].name
  principal_arn = aws_iam_role.ci.arn # "this role may come in"
}

resource "aws_eks_access_policy_association" "ci" {
  count         = var.cluster_on ? 1 : 0
  cluster_name  = aws_eks_cluster.main[0].name
  principal_arn = aws_iam_role.ci.arn
  policy_arn    = "arn:aws:eks::aws:cluster-access-policy/AmazonEKSEditPolicy" # may edit, not administer
  access_scope {
    type       = "namespace"
    namespaces = ["default"] # only where orders-api lives
  }
  depends_on = [aws_eks_access_entry.ci]
}