#!/usr/bin/env bash
# Build, push, and roll out tasks-api without Argo CD.
# Prefer the GitOps path (pin the tag in k8s/overlays/prod and let Argo CD
# sync); this script is the manual fallback.
#
# Required environment: PROJECT_ID, REGION (default asia-south1),
# CLUSTER (default tasks-gke), TAG (default git short SHA).
set -euo pipefail

PROJECT_ID="${PROJECT_ID:?set PROJECT_ID}"
REGION="${REGION:-asia-south1}"
CLUSTER="${CLUSTER:-tasks-gke}"
TAG="${TAG:-$(git rev-parse --short HEAD)}"
IMAGE="${REGION}-docker.pkg.dev/${PROJECT_ID}/tasks/tasks-api:${TAG}"

echo "Building ${IMAGE}"
gcloud builds submit --tag "${IMAGE}" .

echo "Fetching cluster credentials"
gcloud container clusters get-credentials "${CLUSTER}" \
  --region "${REGION}" --project "${PROJECT_ID}"

echo "Applying prod overlay"
kubectl apply -k k8s/overlays/prod
kubectl -n tasks set image deployment/prod-tasks-api "tasks-api=${IMAGE}"
kubectl -n tasks rollout status deployment/prod-tasks-api --timeout=300s

echo "Deployed ${IMAGE}"
