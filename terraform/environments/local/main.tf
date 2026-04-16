terraform {
  required_version = ">= 1.7.0"

  required_providers {
    helm = {
      source  = "hashicorp/helm"
      version = ">= 2.12.0"
    }
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = ">= 2.26.0"
    }
    null = {
      source  = "hashicorp/null"
      version = ">= 3.2.0"
    }
  }
}

provider "helm" {
  kubernetes {
    config_path    = "~/.kube/config"
    config_context = "kind-deployiq"
  }
}

provider "kubernetes" {
  config_path    = "~/.kube/config"
  config_context = "kind-deployiq"
}

module "k8s_cluster" {
  source = "../../modules/k8s-cluster"

  cluster_name = "deployiq"
  use_kind     = true
}

module "monitoring" {
  source = "../../modules/monitoring"

  namespace              = "monitoring"
  grafana_admin_password = var.grafana_password

  depends_on = [module.k8s_cluster]
}

module "kafka" {
  source = "../../modules/kafka"

  namespace = "kafka"

  depends_on = [module.k8s_cluster]
}

variable "grafana_password" {
  type    = string
  default = "admin"
}
