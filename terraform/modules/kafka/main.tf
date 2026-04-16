resource "kubernetes_namespace" "kafka" {
  metadata {
    name = var.namespace
  }
}

# Install Strimzi Kafka Operator
resource "helm_release" "strimzi_operator" {
  name       = "strimzi-kafka-operator"
  repository = "https://strimzi.io/charts/"
  chart      = "strimzi-kafka-operator"
  namespace  = kubernetes_namespace.kafka.metadata[0].name
  version    = "0.38.0"

  wait    = true
  timeout = 300

  depends_on = [kubernetes_namespace.kafka]
}

# Kafka cluster CR
resource "kubernetes_manifest" "kafka_cluster" {
  manifest = {
    apiVersion = "kafka.strimzi.io/v1beta2"
    kind       = "Kafka"
    metadata = {
      name      = "deployiq-kafka"
      namespace = var.namespace
    }
    spec = {
      kafka = {
        version  = "3.6.1"
        replicas = 1
        listeners = [
          {
            name = "plain"
            port = 9092
            type = "internal"
            tls  = false
          }
        ]
        config = {
          "offsets.topic.replication.factor"         = "1"
          "transaction.state.log.replication.factor" = "1"
          "transaction.state.log.min.isr"            = "1"
        }
        storage = {
          type = "ephemeral"
        }
      }
      zookeeper = {
        replicas = 1
        storage = {
          type = "ephemeral"
        }
      }
    }
  }

  depends_on = [helm_release.strimzi_operator]
}
