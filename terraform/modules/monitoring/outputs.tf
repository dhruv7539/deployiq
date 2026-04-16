output "prometheus_service" {
  value = "kube-prometheus-stack-prometheus.${var.namespace}:9090"
}

output "grafana_service" {
  value = "kube-prometheus-stack-grafana.${var.namespace}:80"
}
