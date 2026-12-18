# GCP GKE GitOps + Observability Platform

A production-style DevOps platform on Google Cloud: a small Go HTTP service
running on **GKE**, delivered with **GitOps (Argo CD)**, provisioned with
**Terraform**, built by **Cloud Build / GitHub Actions** with keyless
**Workload Identity Federation**, and observed with **Prometheus, Grafana,
and Google Cloud Operations**.

Built by **Mohideen Farhan** — Google Cloud Professional Cloud DevOps
Engineer, AZ-400 / AZ-900.

## Architecture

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

More detail: [docs/architecture.md](docs/architecture.md) ·
[docs/runbook.md](docs/runbook.md) (SLOs, alerts, rollback)

## What's inside

| Area | Implementation |
|---|---|
| Service | Go (stdlib only): `/healthz`, `/readyz`, `/version`, Prometheus `/metrics`, in-memory tasks CRUD API, structured JSON logs, graceful shutdown, unit tests |
| Container | Multi-stage build, distroless non-root image, no shell |
| Kubernetes | Kustomize base + dev/prod overlays: Deployment, Service, HPA, PodDisruptionBudget, NetworkPolicy, probes, resource limits, restricted security context, optional Gateway API HTTPRoute |
| GitOps | Argo CD Applications for dev and prod (automated sync, prune, self-heal) |
| Infrastructure | Terraform: VPC + secondary ranges, private-node GKE with Workload Identity, Cloud NAT, Artifact Registry, least-privilege IAM, WIF for GitHub, Cloud Monitoring alert policy, GCS backend example |
| CI/CD | Cloud Build pipeline and GitHub Actions workflow, both keyless; immutable image tags pinned in Git for Argo CD |
| Config management | Ansible playbook for a bastion/ops VM (Docker, kubectl, gcloud, SSH/UFW/fail2ban hardening) |
| Observability | Prometheus alert rules, Grafana dashboard JSON, Cloud Logging/Monitoring, SLOs and runbook |

## Run locally

Requires Go 1.22+ (or Docker).

```bash
make test          # unit tests
make run           # http://localhost:8080
./scripts/smoke-test.sh
```

Or with Docker:

```bash
make docker-run
curl localhost:8080/healthz
curl -X POST localhost:8080/api/tasks -d '{"title":"hello"}'
curl localhost:8080/metrics
```

API:

| Method | Path | Description |
|---|---|---|
| GET | `/healthz` | Liveness probe |
| GET | `/readyz` | Readiness probe |
| GET | `/version` | Service name and build version |
| GET | `/metrics` | Prometheus text-format metrics |
| GET / POST | `/api/tasks` | List / create tasks |
| GET / PATCH / DELETE | `/api/tasks/{id}` | Read / update / delete a task |

## Deploy to GCP

> **Cost warning:** a regional GKE cluster, nodes, Cloud NAT, and load
> balancing incur real charges even when idle. Use a small node pool for
> demos and run `scripts/cleanup.sh` when finished. Nothing in this repo
> deploys automatically.

Prerequisites: a GCP project with billing enabled, `gcloud`, `terraform`,
`kubectl`, and the APIs enabled:

```bash
gcloud services enable container.googleapis.com artifactregistry.googleapis.com \
  compute.googleapis.com iam.googleapis.com cloudbuild.googleapis.com \
  monitoring.googleapis.com logging.googleapis.com
```

1. **Provision infrastructure**

   ```bash
   cd terraform
   cp terraform.tfvars.example terraform.tfvars   # fill in project_id etc.
   terraform init
   terraform plan
   terraform apply
   terraform output   # cluster, image path, WIF provider, service accounts
   ```

2. **Point the manifests at your project**

   Replace `PROJECT_ID` and `REGION` in `k8s/base/` (image and the
   Workload Identity annotation) and in the overlays, or use the Terraform
   outputs (`artifact_registry_image`, `workload_service_account`).

3. **Build and push the image** (either pipeline, or manually)

   ```bash
   gcloud builds submit --config cloudbuild.yaml
   # or trigger the GitHub Actions workflow by pushing to main
   ```

   For GitHub Actions, set repository variables from the Terraform outputs:
   `GCP_WORKLOAD_IDENTITY_PROVIDER`, `GCP_DEPLOYER_SERVICE_ACCOUNT`,
   `GCP_PROJECT_ID`, `GCP_REGION`. No secrets/keys are required.

4. **Install Argo CD and register the applications**

   ```bash
   kubectl create namespace argocd
   kubectl apply -n argocd -f https://raw.githubusercontent.com/argoproj/argo-cd/stable/manifests/install.yaml
   kubectl apply -f k8s/argocd/application-dev.yaml
   kubectl apply -f k8s/argocd/application.yaml   # prod
   ```

   Update `repoURL` in those files to your fork first. Argo CD then keeps
   the cluster synced with `k8s/overlays/dev` and `k8s/overlays/prod`.

   No Argo CD? Use the manual fallback: `./scripts/deploy.sh`.

5. **Verify**

   ```bash
   kubectl -n tasks get pods,svc,hpa
   kubectl -n tasks port-forward svc/prod-tasks-api 8080:80
   ./scripts/smoke-test.sh
   ```

6. **Observability**

   - Metrics: Managed Prometheus is enabled on the cluster; scrape
     `/metrics` (pod annotations are already set) or add a PodMonitoring
     resource. Alert rules: `observability/prometheus/alerts.yaml`.
   - Dashboard: import `observability/grafana/dashboard.json` into Grafana.
   - Logs: structured JSON on stdout flows to Cloud Logging; see the
     runbook for useful queries. A Cloud Monitoring restart alert is
     created by Terraform when `alert_email` is set.

7. **Bastion (optional)**

   ```bash
   cd ansible
   cp inventory.ini.example inventory.ini   # set your VM
   ansible-playbook -i inventory.ini playbook.yml
   ```

## Cleanup

```bash
./scripts/cleanup.sh   # terraform destroy, with confirmation
```

## Resume bullets

- Designed and built a production-style GitOps platform on GKE: Terraform-provisioned private-node cluster with Workload Identity, Artifact Registry, and least-privilege IAM; Argo CD automated sync with Kustomize dev/prod overlays.
- Implemented keyless CI/CD with Cloud Build and GitHub Actions using Workload Identity Federation (OIDC), immutable image tags pinned in Git, and a distroless non-root container image for a Go microservice with health/readiness probes, HPA, PDB, and NetworkPolicies.
- Built full observability for the platform: Prometheus metrics and alert rules, Grafana dashboards, Cloud Logging/Monitoring integration, defined SLOs/error budgets, and an operational runbook covering rollback and incident response.

## License

MIT — see [LICENSE](LICENSE).
