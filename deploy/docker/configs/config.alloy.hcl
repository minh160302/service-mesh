logging {
  level  = "info"
  format = "logfmt"
}

// ============================================
// Prometheus Metrics Scraping
// ============================================

// Scrape metrics from meshctl sidecar
prometheus.scrape "meshctl_metrics" {
  targets = [
    {"__address__" = "meshctl:8888", "__metrics_path__" = "/metrics"},
    {"__address__" = "meshctl:8889", "__metrics_path__" = "/metrics"},
  ]
  forward_to      = [prometheus.remote_write.to_prometheus.receiver]
  scrape_interval = "15s"
  scrape_timeout  = "10s"

  // Add labels to all scraped metrics
  clustering {
    enabled = false
  }
}

// Write metrics to Prometheus
prometheus.remote_write "to_prometheus" {
  endpoint {
    url = "http://prometheus:9090/api/v1/write"

    metadata_config {
      send_interval = "1m"
    }

    queue_config {
      capacity          = 10000
      max_shards        = 10
      min_shards        = 1
      max_samples_per_send = 2000
      batch_send_deadline  = "5s"
    }
  }
}

// ============================================
// OpenTelemetry Logs Pipeline
// ============================================

// Receive OTLP logs over HTTP
otelcol.receiver.otlp "meshctl_logs" {
  http {
    endpoint = "0.0.0.0:4318"
  }

  output {
    logs    = [otelcol.processor.batch.default.input]
    metrics = []
    traces  = []
  }
}

// Batch logs before exporting
otelcol.processor.batch "default" {
  timeout          = "5s"
  send_batch_size  = 100
  send_batch_max_size = 1000

  output {
    logs    = [otelcol.processor.attributes.add_labels.input]
    metrics = []
    traces  = []
  }
}

// Add resource attributes as labels
otelcol.processor.attributes "add_labels" {
  action {
    key    = "cluster"
    value  = "local-dev"
    action = "upsert"
  }

  action {
    key    = "environment"
    value  = "development"
    action = "upsert"
  }

  output {
    logs    = [otelcol.exporter.loki.default.input]
    metrics = []
    traces  = []
  }
}

// Export logs to Loki
otelcol.exporter.loki "default" {
  forward_to = [loki.write.local.receiver]
}

// Write logs to Loki
loki.write "local" {
  endpoint {
    url = "http://loki:3100/loki/api/v1/push"
  }

  // Add external labels to all log streams
  external_labels = {
    cluster     = "local-dev",
    job         = "meshctl",
    environment = "development",
  }
}

// ============================================
// Health Check
// ============================================

// Expose Alloy's own metrics
prometheus.exporter.self "alloy_metrics" {
}

prometheus.scrape "alloy_self" {
  targets    = prometheus.exporter.self.alloy_metrics.targets
  forward_to = [prometheus.remote_write.to_prometheus.receiver]
  job_name   = "alloy"
}