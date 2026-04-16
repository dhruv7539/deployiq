module "monitoring" {
  source = "./modules/monitoring"

  namespace              = var.monitoring_namespace
  grafana_admin_password = var.grafana_admin_password
}

module "kafka" {
  source = "./modules/kafka"

  namespace = var.kafka_namespace
}
