output "cluster_name" {
  description = "GKE cluster name."
  value       = google_container_cluster.primary.name
}

output "cluster_location" {
  description = "GKE cluster region."
  value       = google_container_cluster.primary.location
}

output "get_credentials_command" {
  description = "Command to configure kubectl for this cluster."
  value       = "gcloud container clusters get-credentials ${google_container_cluster.primary.name} --region ${var.region} --project ${var.project_id}"
}

output "artifact_registry_image" {
  description = "Full image path prefix for the tasks-api image."
  value       = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.tasks.repository_id}/tasks-api"
}

output "workload_service_account" {
  description = "Google service account bound to the tasks-api Kubernetes SA (set the iam.gke.io/gcp-service-account annotation to this)."
  value       = google_service_account.tasks_api.email
}

output "deployer_service_account" {
  description = "Service account impersonated by CI via Workload Identity Federation."
  value       = google_service_account.deployer.email
}

output "workload_identity_provider" {
  description = "Full WIF provider resource name for the GitHub Actions auth step."
  value       = google_iam_workload_identity_pool_provider.github.name
}
