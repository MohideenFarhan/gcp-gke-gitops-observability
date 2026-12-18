terraform {
  required_version = ">= 1.6.0"

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 6.0"
    }
  }

  # Remote state in Google Cloud Storage. Create the bucket once, outside
  # this module, with versioning enabled, then uncomment and fill in:
  #
  # backend "gcs" {
  #   bucket = "YOUR_PROJECT_ID-tfstate"
  #   prefix = "gke-gitops-observability"
  # }
  #
  # Example bootstrap:
  #   gcloud storage buckets create gs://YOUR_PROJECT_ID-tfstate \
  #     --location=asia-south1 --uniform-bucket-level-access
  #   gcloud storage buckets update gs://YOUR_PROJECT_ID-tfstate --versioning
}

provider "google" {
  project = var.project_id
  region  = var.region
}
