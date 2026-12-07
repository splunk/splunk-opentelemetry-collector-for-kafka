# Splunk OpenTelemetry Collector for Kafka - Helm Chart

Helm chart for deploying the Splunk OpenTelemetry Collector for Kafka (SOC4Kafka) on Kubernetes.

## Quick Start

```yaml
kafkaReceivers:
  - name: main
    brokers:
      - "kafka-broker:9092"
    logs:
      topics:
        - "application-logs"
      encoding: text
    group_id: "soc4kafka-main"

splunkExporters:
  - name: primary
    endpoint: "https://splunk-hec:8088/services/collector"
    token: "my-splunk-hec-secret"
    source: "soc4kafka"
    sourcetype: "otel:logs"
    index: "main"
    sending_queue:
      enabled: true
      num_consumers: 10
      queue_size: 10000
      block_on_overflow: true
      sizer: items
      batch:
        min_size: 1000

pipelines:
  - name: main-logs
    type: logs
    receivers:
      - main
    exporters:
      - primary
    # processors optional; defaults to ["resourcedetection"] (see defaults.pipelineProcessors)
```

```bash
helm upgrade --install soc4kafka splunk-opentelemetry-collector-for-kafka/splunk-opentelemetry-collector-for-kafka -f values.yaml
```

## Documentation

- [Installation Guide](../../docs/helm/installation.md) - How to install and upgrade the chart
- [Configuration](../../docs/helm/configuration.md) - Detailed configuration options
- [TLS Configuration](../../docs/helm/tls.md) - TLS for Kafka receivers and Splunk HEC exporters
- [Examples](../../docs/helm/examples.md) - Example configurations for common scenarios
- [Secret Management](../../docs/helm/secrets.md) - Managing secrets for Splunk HEC tokens and Kafka authentication
- [Troubleshooting](../../docs/helm/troubleshooting.md) - Common issues and solutions

## Platform compatibility

This Helm chart uses **only standard Kubernetes APIs** (no vendor-specific CRDs or APIs) and is designed to be **portable** across distributions. It may require **configuration adjustments** for your environment.

The chart requires **Kubernetes 1.23 or later** (see `kubeVersion` in Chart.yaml).

We have tested the chart on a **limited set of platforms** only. If the chart does not work in your environment, we encourage you to **open an issue** in the project repository so we can track compatibility and consider improvements.

## Features

- **Simple Configuration** - Define Kafka receivers, Splunk exporters, and pipelines in `values.yaml`
- **Secret Management** - Auto-create secrets or reference existing Kubernetes secrets
- **Collector Logs** - Optional collection and forwarding of collector's own logs
- **Metrics Collection** - Optional collection of collector internal and system metrics
- **Automatic Pod Restarts** - Pods restart automatically when configuration or secrets change
- **Production Ready** - Supports HPA, PDB, PVC, and resource limits
- **Remote Management** - Optionally deploys an OpAMP Bridge to manage the collector remotely

## Remote Management

Set `remoteManagement.enabled` and configure the OpAMP endpoint and its
authentication headers. The chart passes `extraEnvs` to the bridge container,
so headers can reference environment variables backed by Kubernetes Secrets:

```yaml
remoteManagement:
  enabled: true
  opampBridge:
    endpoint: https://opamp.example.com/v1/opamp
    headers:
      Authorization: "Bearer ${OPAMP_TOKEN}"
    tls:
      insecure_skip_verify: false
    extraEnvs:
      - name: OPAMP_TOKEN
        valueFrom:
          secretKeyRef:
            name: opamp-token
            key: token
```

The bridge manages the collector Deployment and its `config.yaml` ConfigMap
entry. By default, Helm preserves remotely managed collector config after the
first remote config has been applied. Set
`remoteManagement.collectorConfig.upgradeStrategy: resetFromHelm` to replace it
with the configuration rendered from chart values on each Helm upgrade.
