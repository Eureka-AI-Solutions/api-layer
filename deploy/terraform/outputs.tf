output "external_ip" {
  value = google_compute_address.app.address
}

output "app_url" {
  value = "https://${var.duckdns_domain}.duckdns.org"
}

output "ssh" {
  value = "gcloud compute ssh ${google_compute_instance.app.name} --zone ${var.zone} --project ${var.project_id}"
}

output "documents_bucket" {
  value = google_storage_bucket.documents.url
}

output "wif_provider" {
  value = google_iam_workload_identity_pool_provider.github.name
}

output "deployer_email" {
  value = google_service_account.deployer.email
}
