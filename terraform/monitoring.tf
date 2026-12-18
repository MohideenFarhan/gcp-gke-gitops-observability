# Cloud Monitoring alert: GKE container restarts for the tasks-api workload.
# Application-level SLO alerts live in observability/prometheus/alerts.yaml;
# this policy covers infrastructure signals available without Prometheus.

resource "google_monitoring_notification_channel" "email" {
  count        = var.alert_email == "" ? 0 : 1
  display_name = "Platform alerts email"
  type         = "email"
  labels = {
    email_address = var.alert_email
  }
}

resource "google_monitoring_alert_policy" "container_restarts" {
  display_name = "tasks-api container restarts"
  combiner     = "OR"

  conditions {
    display_name = "Container restart rate above threshold"
    condition_threshold {
      filter = join(" AND ", [
        "resource.type = \"k8s_container\"",
        "resource.labels.cluster_name = \"${var.cluster_name}\"",
        "resource.labels.namespace_name = \"tasks\"",
        "metric.type = \"kubernetes.io/container/restart_count\"",
      ])
      duration        = "300s"
      comparison      = "COMPARISON_GT"
      threshold_value = 3
      aggregations {
        alignment_period     = "300s"
        per_series_aligner   = "ALIGN_RATE"
        cross_series_reducer = "REDUCE_SUM"
      }
    }
  }

  notification_channels = google_monitoring_notification_channel.email[*].id

  documentation {
    content   = "tasks-api pods are restarting repeatedly. See docs/runbook.md (CrashLoopBackOff)."
    mime_type = "text/markdown"
  }

  alert_strategy {
    auto_close = "1800s"
  }
}
