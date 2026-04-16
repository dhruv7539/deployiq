output "connection_string" {
  value     = var.deploy_in_cluster ? "host=postgresql.${var.namespace} port=5432 user=${var.db_user} dbname=${var.db_name} sslmode=disable" : "host=localhost port=5432 user=${var.db_user} dbname=${var.db_name} sslmode=disable"
  sensitive = true
}
