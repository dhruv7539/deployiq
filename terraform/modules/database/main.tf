# PostgreSQL with pgvector - local dev uses docker-compose
# For cloud environments, use RDS with pgvector extension

resource "kubernetes_namespace" "database" {
  count = var.deploy_in_cluster ? 1 : 0
  metadata {
    name = var.namespace
  }
}

resource "helm_release" "postgresql" {
  count      = var.deploy_in_cluster ? 1 : 0
  name       = "postgresql"
  repository = "https://charts.bitnami.com/bitnami"
  chart      = "postgresql"
  namespace  = kubernetes_namespace.database[0].metadata[0].name
  version    = "13.4.4"

  set {
    name  = "auth.username"
    value = var.db_user
  }

  set {
    name  = "auth.password"
    value = var.db_password
  }

  set {
    name  = "auth.database"
    value = var.db_name
  }

  set {
    name  = "primary.initdb.scripts.init\\.sql"
    value = file("${path.module}/../../../scripts/init.sql")
  }

  depends_on = [kubernetes_namespace.database]
}
