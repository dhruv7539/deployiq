variable "namespace" {
  type    = string
  default = "database"
}

variable "deploy_in_cluster" {
  description = "Deploy PostgreSQL in the K8s cluster (false = use docker-compose for local dev)"
  type        = bool
  default     = false
}

variable "db_user" {
  type    = string
  default = "deployiq"
}

variable "db_password" {
  type      = string
  sensitive = true
  default   = "deployiq"
}

variable "db_name" {
  type    = string
  default = "deployiq"
}
