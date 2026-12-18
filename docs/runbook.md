# Runbook: tasks-api on GKE

## Service level objectives

| SLI | SLO (30-day window) |
|---|---|
| Availability: successful (non-5xx) responses / total responses | 99.9% |
| Latency: mean request duration from `/metrics` | < 200 ms |
| Freshness: Argo CD sync lag after a merge to `main` | < 10 minutes |

Error budget: 0.1% of requests may fail per 30 days (~43 minutes of full
outage). If the budget is exhausted, freeze feature releases and prioritise
reliability work until it recovers.

## First checks (any alert)

```bash
kubectl -n tasks get pods,deploy,svc,hpa
kubectl -n tasks describe deploy prod-tasks-api
kubectl -n tasks logs -l app=tasks-api --tail=100
argocd app get tasks-api-prod        # if Argo CD CLI is installed
```

Cloud Logging query for application errors:

```
resource.type="k8s_container"
resource.labels.namespace_name="tasks"
severity>=ERROR
```

## High error rate

1. Check whether a rollout just happened: `kubectl -n tasks rollout history deploy/prod-tasks-api`.
2. Read recent error logs (query above). Look for a single failing route.
3. If correlated with a release, roll back (see Rollback) and page the author.
4. Check HPA and node pressure: `kubectl top pods -n tasks`.

## Service down

1. `kubectl -n tasks get pods` - are pods Running and Ready?
2. If pods are Pending, check node capacity and quotas:
   `kubectl describe pod <pod> -n tasks`, GKE node pool autoscaling limits.
3. If the Service has no endpoints, check the selector/labels match and the
   readiness probe: `kubectl -n tasks get endpoints prod-tasks-api`.

## CrashLoopBackOff

1. `kubectl -n tasks logs <pod> --previous` for the crash reason.
2. Common causes: bad config/env, OOMKill (check `lastState.terminated.reason`),
   or a broken image tag pinned in the prod overlay.
3. Fix forward in Git or roll back; Argo CD self-heal will fight manual edits,
   so always change Git, not the live object.

## High CPU or memory

1. Confirm the HPA is scaling: `kubectl -n tasks get hpa`.
2. If at max replicas, raise `maxReplicas` in the prod overlay or increase
   node pool max nodes in Terraform.
3. Profile before raising limits: check the Grafana dashboard request rate -
   a traffic spike and a code regression look similar.

## No traffic

1. Check the Gateway/HTTPRoute status and DNS.
2. Verify the Service endpoints and NetworkPolicy (ingress is only allowed
   from the `gke-gateway` and `monitoring` namespaces by default).
3. Confirm the latest Argo CD sync succeeded.

## Rollback

GitOps rollback is a Git revert:

```bash
git revert <bad-commit>
git push
# Argo CD syncs the previous state automatically.
```

Emergency imperative rollback (then reconcile Git immediately after):

```bash
kubectl -n tasks rollout undo deploy/prod-tasks-api
```

## Deploy checklist

- [ ] Tests green in CI, image pushed with an immutable tag
- [ ] Prod overlay `newTag` pinned to that tag
- [ ] Argo CD app Healthy and Synced
- [ ] `/healthz`, `/readyz`, `/version` verified (scripts/smoke-test.sh)
- [ ] Grafana dashboard shows traffic, error ratio within SLO
