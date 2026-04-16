variable "cluster_name" {
  type    = string
  default = "deployiq"
}

variable "use_kind" {
  description = "Use kind for local development (false = EKS)"
  type        = bool
  default     = true
}
