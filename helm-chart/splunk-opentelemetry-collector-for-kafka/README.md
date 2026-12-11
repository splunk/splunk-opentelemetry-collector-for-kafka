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

- [Installation Guide](../../docs/deploy/collector-for-kafka-kubernetes-install-helm.md) - How to install and upgrade the chart
- [Configuration](../../docs/deploy/collector-for-kafka-kubernetes-configure-helm.md) - Detailed configuration options
- [TLS Configuration](../../docs/configure/collector-for-kafka-configure-tls.md) - TLS for Kafka receivers and Splunk HEC exporters
- [Examples](../../docs/configure/collector-for-kafka-configure-examples.md) - Example configurations for common scenarios
- [Secret Management](../../docs/configure/collector-for-kafka-configure-secrets.md) - Managing secrets for Splunk HEC tokens and Kafka authentication
- [Troubleshooting](../../docs/deploy/collector-for-kafka-kubernetes-troubleshoot-helm.md) - Common issues and solutions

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
    endpoint: https://<agent-management-host>:8089/services/tenant/agent-management/v2/opamp/otel
    headers:
      Authorization: "Bearer ${OPAMP_TOKEN}"
    tls:
      insecure_skip_verify: false
    description:
      non_identifying_attributes:
        splunk.connector.product: connectors
        splunk.connector.type: kafka
    extraEnvs:
      - name: OPAMP_TOKEN
        valueFrom:
          secretKeyRef:
            name: opamp-token
            key: token
```

Use Secret-backed environment variables for credentials in `headers`. Header
values are written to the bridge ConfigMap and Helm release data, so do not put
literal tokens there.

The bridge manages the collector Deployment and its `config.yaml` ConfigMap
entry. Attributes under `opampBridge.description.non_identifying_attributes`
are reported as the bridge description and serve as defaults for its managed
agents, including the Kafka collector.
After the chart marks the collector ConfigMap as remotely managed, Helm
preserves its live config on later upgrades by default. Set
`remoteManagement.collectorConfig.upgradeStrategy: resetFromHelm` to replace it
with the configuration rendered from chart values on each Helm upgrade.
