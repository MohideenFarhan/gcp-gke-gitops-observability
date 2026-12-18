variable "project_id" {
  description = "GCP project ID that will host the platform."
  type        = string
}

variable "region" {
  description = "GCP region for the cluster and Artifact Registry."
  type        = string
  default     = "asia-south1"
}

variable "cluster_name" {
  description = "Name of the GKE cluster."
  type        = string
  default     = "tasks-gke"
}

variable "environment" {
  description = "Environment label applied to resources (dev, prod, ...)."
  type        = string
  default     = "prod"
}

variable "private_nodes" {
  description = "Use private GKE nodes (no external IPs). Requires Cloud NAT for egress, which this module creates."
  type        = bool
  default     = true
}

variable "node_machine_type" {
  description = "Machine type for the default node pool."
  type        = string
  default     = "e2-standard-2"
}

variable "node_count" {
  description = "Initial nodes per zone in the default node pool."
  type        = number
  default     = 1
}

variable "alert_email" {
  description = "Email address for Cloud Monitoring alert notifications. Leave empty to skip creating a notification channel."
  type        = string
  default     = ""
}

variable "github_repository" {
  description = "GitHub repository allowed to deploy via Workload Identity Federation, in owner/repo form."
  type        = string
  default     = "MohideenFarhan/gcp-gke-gitops-observability"
}
