# lets the cd.yml workflows start a stopped VM, keyless via GitHub OIDC

resource "google_service_account" "deployer" {
  account_id   = "github-deployer"
  display_name = "GitHub Actions deployer"
}

resource "google_project_iam_custom_role" "vm_starter" {
  role_id     = "eurekaVmStarter"
  title       = "Eureka VM starter"
  permissions = ["compute.instances.get", "compute.instances.start", "compute.instances.resume"]
}

# granted on this one VM, not the project
resource "google_compute_instance_iam_member" "deployer_vm" {
  instance_name = google_compute_instance.app.name
  zone          = var.zone
  role          = google_project_iam_custom_role.vm_starter.name
  member        = google_service_account.deployer.member
}

resource "google_iam_workload_identity_pool" "github" {
  workload_identity_pool_id = "github"
  display_name              = "GitHub Actions"

  depends_on = [google_project_service.this]
}

resource "google_iam_workload_identity_pool_provider" "github" {
  workload_identity_pool_id          = google_iam_workload_identity_pool.github.workload_identity_pool_id
  workload_identity_pool_provider_id = "github-oidc"
  display_name                       = "GitHub OIDC"
  attribute_mapping                  = { "google.subject" = "assertion.sub" }
  attribute_condition                = "assertion.repository_owner == '${var.github_org}'"

  oidc {
    issuer_uri = "https://token.actions.githubusercontent.com"
  }
}

# only jobs running in the production environment of these repos, matched by id so a recreated repo gets nothing
resource "google_service_account_iam_member" "deployer_wif" {
  for_each           = var.deploy_repos
  service_account_id = google_service_account.deployer.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "principal://iam.googleapis.com/${google_iam_workload_identity_pool.github.name}/subject/repo:${var.github_org}@${var.github_org_id}/${each.key}@${each.value}:environment:production"
}
