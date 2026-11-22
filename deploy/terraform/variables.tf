variable "project_id" {
  type    = string
  default = "eureka-ai-479121"
}

variable "region" {
  type    = string
  default = "us-central1"
}

variable "zone" {
  type    = string
  default = "us-central1-a"
}

variable "machine_type" {
  type    = string
  default = "e2-standard-4"
}

variable "documents_bucket" {
  type    = string
  default = "user_documents_bucket"
}

variable "duckdns_domain" {
  description = "subdomain only, without .duckdns.org"
  type        = string
  default     = "eureka-ai"
}

variable "github_org" {
  type    = string
  default = "Eureka-AI-Solutions"
}

variable "deploy_repos" {
  description = "repos whose cd.yml may start the VM"
  type        = list(string)
  default     = ["api-layer", "ai-layer", "web-dashboard"]
}

variable "duckdns_token" {
  description = "set via TF_VAR_duckdns_token; empty skips the DNS update"
  type        = string
  default     = ""
  sensitive   = true
}
