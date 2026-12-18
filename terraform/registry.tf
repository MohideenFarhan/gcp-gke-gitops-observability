# Artifact Registry repository for the tasks-api container image.
resource "google_artifact_registry_repository" "tasks" {
  location      = var.region
  repository_id = "tasks"
  description   = "Container images for the tasks API"
  format        = "DOCKER"

  labels = {
    environment = var.environment
    managed-by  = "terraform"
  }

  cleanup_policies {
    id     = "keep-recent"
    action = "KEEP"
    most_recent_versions {
      keep_count = 10
    }
  }
}
