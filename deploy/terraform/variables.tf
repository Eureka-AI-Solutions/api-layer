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

variable "github_org_id" {
  type    = number
  default = 245890860
}

variable "deploy_repos" {
  description = "repos whose cd.yml may start the VM, name to immutable repo id"
  type        = map(number)
  default = {
    "api-layer"     = 1467037443
    "ai-layer"      = 1467040124
    "web-dashboard" = 1467040244
  }
}

variable "duckdns_token" {
  description = "set via TF_VAR_duckdns_token; empty skips the DNS update"
  type        = string
  default     = ""
  sensitive   = true
}
