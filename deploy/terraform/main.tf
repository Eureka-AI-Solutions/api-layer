locals {
  services = [
    "compute.googleapis.com",
    "storage.googleapis.com",
    "iamcredentials.googleapis.com",
    "iam.googleapis.com",
    "sts.googleapis.com",
  ]
}

resource "google_project_service" "this" {
  for_each           = toset(local.services)
  service            = each.value
  disable_on_destroy = false
}

data "google_compute_default_service_account" "default" {}

# used by the api for GCS uploads and V4 signed URLs
resource "google_service_account" "api" {
  account_id   = "eureka"
  display_name = "eureka"
}

resource "google_project_iam_member" "api_token_creator" {
  project = var.project_id
  role    = "roles/iam.serviceAccountTokenCreator"
  member  = google_service_account.api.member
}

resource "google_storage_bucket" "documents" {
  name                        = var.documents_bucket
  location                    = "EUROPE-CENTRAL2"
  storage_class               = "STANDARD"
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"

  hierarchical_namespace {
    enabled = true
  }

  soft_delete_policy {
    retention_duration_seconds = 604800
  }

  lifecycle {
    prevent_destroy = true
  }
}

resource "google_storage_bucket_iam_member" "api_documents" {
  bucket = google_storage_bucket.documents.name
  role   = "roles/storage.admin"
  member = google_service_account.api.member
}

resource "google_compute_firewall" "web" {
  name          = "allow-web"
  description   = "HTTP/HTTPS for eureka demo"
  network       = "default"
  direction     = "INGRESS"
  source_ranges = ["0.0.0.0/0"]
  target_tags   = ["http-server", "https-server"]

  allow {
    protocol = "tcp"
    ports    = ["80"]
  }

  allow {
    protocol = "tcp"
    ports    = ["443"]
  }
}

resource "google_compute_address" "app" {
  name   = "eureka-vm-ip"
  region = var.region

  depends_on = [google_project_service.this]
}

resource "google_compute_instance" "app" {
  name                      = "eureka-vm"
  machine_type              = var.machine_type
  zone                      = var.zone
  tags                      = ["http-server", "https-server"]
  allow_stopping_for_update = true
  # required to match the existing VM, anything else forces a rebuild
  key_revocation_action_type = "NONE"

  boot_disk {
    auto_delete = true

    initialize_params {
      image = "debian-cloud/debian-13"
      size  = 50
      type  = "pd-balanced"
    }
  }

  network_interface {
    network = "default"

    access_config {
      nat_ip       = google_compute_address.app.address
      network_tier = "PREMIUM"
    }
  }

  service_account {
    email = data.google_compute_default_service_account.default.email
    scopes = [
      "https://www.googleapis.com/auth/devstorage.read_only",
      "https://www.googleapis.com/auth/logging.write",
      "https://www.googleapis.com/auth/monitoring.write",
      "https://www.googleapis.com/auth/service.management.readonly",
      "https://www.googleapis.com/auth/servicecontrol",
      "https://www.googleapis.com/auth/trace.append",
    ]
  }

  metadata = {
    enable-osconfig = "TRUE"
    startup-script  = file("${path.module}/startup.sh")
  }

  lifecycle {
    # the boot disk holds the postgres, qdrant and rabbitmq volumes
    prevent_destroy = true
    ignore_changes = [
      metadata["ssh-keys"],
      boot_disk[0].initialize_params[0].image,
    ]
  }
}

resource "terraform_data" "duckdns" {
  count            = nonsensitive(var.duckdns_token != "") ? 1 : 0
  triggers_replace = google_compute_address.app.address

  provisioner "local-exec" {
    command     = "curl -fsS \"https://www.duckdns.org/update?domains=${var.duckdns_domain}&ip=${google_compute_address.app.address}&token=$DUCKDNS_TOKEN\" | grep -qx OK"
    environment = { DUCKDNS_TOKEN = var.duckdns_token }
  }
}
