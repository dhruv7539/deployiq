# kind cluster provisioning using null_resource + local-exec
# For EKS, replace with aws_eks_cluster resources

resource "null_resource" "kind_cluster" {
  count = var.use_kind ? 1 : 0

  provisioner "local-exec" {
    command = <<-EOF
      if ! kind get clusters 2>/dev/null | grep -q "${var.cluster_name}"; then
        cat <<KINDCONFIG | kind create cluster --name ${var.cluster_name} --config -
kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
nodes:
  - role: control-plane
    extraPortMappings:
      - containerPort: 80
        hostPort: 8888
        protocol: TCP
  - role: worker
  - role: worker
KINDCONFIG
      else
        echo "Cluster ${var.cluster_name} already exists"
      fi
    EOF
  }

  triggers = {
    cluster_name = var.cluster_name
  }
}
