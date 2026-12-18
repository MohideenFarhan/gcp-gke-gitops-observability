# Architecture

## Overview

A small Go HTTP service (`tasks-api`) runs on Google Kubernetes Engine and is
delivered with a GitOps workflow. Infrastructure is provisioned with
Terraform, images are built by Cloud Build or GitHub Actions and stored in
Artifact Registry, Argo CD keeps the cluster in sync with Git, and the whole
platform is observed with Prometheus-format metrics, Grafana, and Google
Cloud Operations (Logging + Monitoring).

```mermaid
flowchart LR
    Dev[Developer] -->|git push| GH[GitHub repo]
    GH -->|OIDC / WIF, no keys| GHA[GitHub Actions]
    GH --> CB[Cloud Build]
    GHA --> AR[(Artifact Registry)]
    CB --> AR
    GH -->|manifests| Argo[Argo CD]
    Argo -->|sync| GKE[GKE cluster]
    AR -->|image pull, Workload Identity| GKE
    User[Users] --> GW[GKE Gateway] --> GKE
    GKE -->|/metrics| Prom[Managed Prometheus]
    GKE -->|structured JSON logs| Logging[Cloud Logging]
    Prom --> Grafana[Grafana dashboard]
    Prom --> Alerts[Alert rules]
    TF[Terraform] -->|VPC, GKE, IAM, registry, alerts| GCP[GCP project]
    Ansible[Ansible] --> Bastion[Bastion / ops VM]
    Bastion -->|kubectl via IAP| GKE
```

## Design decisions

- **Private GKE nodes** in a dedicated VPC with secondary ranges for pods and
  services, Cloud NAT for egress, and Private Google Access.
- **Workload Identity** everywhere: pods and CI authenticate with short-lived
  tokens. There are no service-account JSON keys in the repo or in GitHub.
- **GitOps with Argo CD**: the desired state lives in `k8s/overlays/*`.
  CI only builds images and pins immutable tags; Argo CD reconciles the
  cluster, with prune and self-heal enabled.
- **Kustomize overlays** for dev/prod instead of templating: the base holds
  the secure defaults (non-root, read-only root filesystem, dropped
  capabilities, probes, resource limits, NetworkPolicy, PDB, HPA), and
  overlays only change namespace, replicas, and image tag.
- **Observability first**: the app exposes Prometheus metrics from the Go
  standard library only, logs structured JSON to stdout for Cloud Logging,
  and ships alert rules, a Grafana dashboard, and a runbook.
- **Least-privilege IAM**: separate Google service accounts for nodes, the
  workload, and the CI deployer, each with only the roles it needs.

## Environments

| | dev | prod |
|---|---|---|
| Namespace | `tasks-dev` | `tasks` |
| Replicas | 1 (HPA 1-3) | 3 (HPA 3-20) |
| Image tag | `dev` | pinned immutable tag per release |
| Argo CD app | `tasks-api-dev` | `tasks-api-prod` |

## Known limitations (deliberate, for a portfolio project)

- Tasks are stored in memory; a restart loses data. The natural next step is
  Cloud SQL (PostgreSQL) with the Cloud SQL Auth Proxy and Workload Identity.
- The Gateway/HTTPRoute is provided as an example and is not applied by
  default; enable the Gateway API and add a Gateway to expose the service.
- Binary Authorization is present but disabled until image signing is wired
  into CI.
