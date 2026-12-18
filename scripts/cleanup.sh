#!/usr/bin/env bash
# Tear down everything Terraform created. This deletes the GKE cluster,
# VPC, Artifact Registry images, and IAM bindings. There is no undo.
set -euo pipefail

read -r -p "Destroy all Terraform-managed GCP resources? Type 'destroy' to continue: " answer
if [ "${answer}" != "destroy" ]; then
  echo "Aborted."
  exit 1
fi

terraform -chdir=terraform destroy
echo "Cleanup complete. Remember to delete the GCS state bucket manually if you created one."
