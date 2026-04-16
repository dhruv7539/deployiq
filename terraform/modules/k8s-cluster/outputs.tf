output "kubeconfig_context" {
  value = var.use_kind ? "kind-${var.cluster_name}" : var.cluster_name
}
