output "prometheus_url" {
  description = "Prometheus service URL within cluster"
  value       = "http://kube-prometheus-stack-prometheus.${var.monitoring_namespace}:9090"
}

output "grafana_url" {
  description = "Grafana service URL within cluster"
  value       = "http://kube-prometheus-stack-grafana.${var.monitoring_namespace}:80"
}

output "kafka_bootstrap" {
  description = "Kafka bootstrap server address"
  value       = "kafka.${var.kafka_namespace}:9092"
}
