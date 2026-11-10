# adopt the resources that were created by hand; no-ops once they are in state

import {
  to = google_service_account.api
  id = "projects/${var.project_id}/serviceAccounts/eureka@${var.project_id}.iam.gserviceaccount.com"
}

import {
  to = google_project_iam_member.api_token_creator
  id = "${var.project_id} roles/iam.serviceAccountTokenCreator serviceAccount:eureka@${var.project_id}.iam.gserviceaccount.com"
}

import {
  to = google_storage_bucket.documents
  id = var.documents_bucket
}

import {
  to = google_storage_bucket_iam_member.api_documents
  id = "b/${var.documents_bucket} roles/storage.admin serviceAccount:eureka@${var.project_id}.iam.gserviceaccount.com"
}

import {
  to = google_compute_firewall.web
  id = "projects/${var.project_id}/global/firewalls/allow-web"
}

import {
  to = google_compute_instance.app
  id = "projects/${var.project_id}/zones/${var.zone}/instances/eureka-vm"
}
