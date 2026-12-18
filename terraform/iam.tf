# --- Node service account: least privilege for GKE nodes -----------------
resource "google_service_account" "gke_nodes" {
  account_id   = "gke-nodes"
  display_name = "GKE node service account"
}

resource "google_project_iam_member" "gke_nodes" {
  for_each = toset([
    "roles/logging.logWriter",
    "roles/monitoring.metricWriter",
    "roles/monitoring.viewer",
    "roles/artifactregistry.reader",
  ])
  project = var.project_id
  role    = each.value
  member  = "serviceAccount:${google_service_account.gke_nodes.email}"
}

# --- Workload service account: identity for the tasks-api pods -----------
resource "google_service_account" "tasks_api" {
  account_id   = "tasks-api"
  display_name = "tasks-api workload identity"
}

# The app only needs to write logs/metrics. Add narrowly scoped roles here
# (for example roles/cloudsql.client) as the service grows dependencies.
resource "google_project_iam_member" "tasks_api" {
  for_each = toset([
    "roles/logging.logWriter",
    "roles/monitoring.metricWriter",
  ])
  project = var.project_id
  role    = each.value
  member  = "serviceAccount:${google_service_account.tasks_api.email}"
}

# Bind the Kubernetes service accounts (dev + prod namespaces) to the
# Google service account via Workload Identity.
resource "google_service_account_iam_member" "tasks_api_workload_identity" {
  for_each           = toset(["tasks", "tasks-dev"])
  service_account_id = google_service_account.tasks_api.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "serviceAccount:${var.project_id}.svc.id.goog[${each.value}/tasks-api]"
}

# --- CI deployer: used by GitHub Actions (WIF) and Cloud Build -----------
resource "google_service_account" "deployer" {
  account_id   = "ci-deployer"
  display_name = "CI deployer (GitHub Actions / Cloud Build)"
}

resource "google_project_iam_member" "deployer" {
  for_each = toset([
    "roles/artifactregistry.writer",
    "roles/container.developer",
  ])
  project = var.project_id
  role    = each.value
  member  = "serviceAccount:${google_service_account.deployer.email}"
}

# Workload Identity Federation so GitHub Actions can deploy with short-lived
# OIDC tokens instead of stored service-account keys.
resource "google_iam_workload_identity_pool" "github" {
  workload_identity_pool_id = "github-actions"
  display_name              = "GitHub Actions"
}

resource "google_iam_workload_identity_pool_provider" "github" {
  workload_identity_pool_id          = google_iam_workload_identity_pool.github.workload_identity_pool_id
  workload_identity_pool_provider_id = "github"
  display_name                       = "GitHub OIDC"

  attribute_mapping = {
    "google.subject"       = "assertion.sub"
    "attribute.repository" = "assertion.repository"
  }
  # Only this repository may exchange tokens.
  attribute_condition = "assertion.repository == '${var.github_repository}'"

  oidc {
    issuer_uri = "https://token.actions.githubusercontent.com"
  }
}

resource "google_service_account_iam_member" "deployer_wif" {
  service_account_id = google_service_account.deployer.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "principalSet://iam.googleapis.com/${google_iam_workload_identity_pool.github.name}/attribute.repository/${var.github_repository}"
}
