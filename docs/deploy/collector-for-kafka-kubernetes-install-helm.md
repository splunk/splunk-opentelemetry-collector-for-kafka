# Install the Splunk Distribution of OpenTelemetry Collector for Kafka with Helm

## Install the Helm chart

1. Create a `values.yaml` file with your configuration:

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
    token: "your-splunk-hec-token"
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
    # processors optional; defaults to ["resourcedetection"] (defaults.pipelineProcessors in values.yaml)
```

2. Add the Helm repository:

```bash
helm repo add splunk-opentelemetry-collector-for-kafka https://splunk.github.io/splunk-opentelemetry-collector-for-kafka
```

3. Install the chart:

```bash
helm upgrade --install soc4kafka splunk-opentelemetry-collector-for-kafka/splunk-opentelemetry-collector-for-kafka -f values.yaml
```

!!! note

    For information about managing secrets (auto-created or existing Kubernetes secrets), see [Secret management](../configure/collector-for-kafka-configure-secrets.md).

## Enable OpAMP remote management

The chart can deploy an OpAMP Bridge (supervisor) to connect the Kafka collector
to an OpAMP-compatible Agent Management server. Add the following values to
`values.yaml`, replacing the endpoint with your server's URL:

Use the bridge when you want centralized Agent Management to monitor this
collector and send it remote configuration. The bridge runs in Kubernetes,
updates the collector ConfigMap with remotely assigned configuration, and lets
the Deployment roll out the change. It also reports the configured OpAMP health,
effective-configuration, and remote-configuration capabilities. If Helm values
are your only configuration source, you can leave remote management disabled.
Compared with connecting a collector directly through its OpAMP extension, the
bridge provides this Kubernetes-aware ConfigMap and Deployment integration; it
does not change the OpAMP protocol itself.
For details about assigning remote configurations and viewing collector status,
see [Remote configuration of OpenTelemetry Collectors](https://help.splunk.com/en/splunk-enterprise/administer/update-your-deployment/10.6/monitor-and-manage-opentelemetry-collectors/monitoring-the-status-of-opentelemetry-collectors/remote-configuration-of-opentelemetry-collectors)
and [Monitoring the status of OpenTelemetry Collectors](https://help.splunk.com/en/splunk-enterprise/administer/update-your-deployment/10.6/monitor-and-manage-opentelemetry-collectors/monitoring-the-status-of-opentelemetry-collectors).

```yaml
remoteManagement:
  enabled: true
  opampBridge:
    endpoint: https://<agent-management-host>:8089/services/tenant/agent-management/v2/opamp/otel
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
    workload:
      description:
        non_identifying_attributes:
          splunk.connector.product: connectors
          splunk.connector.type: kafka
```

Ensure the Secret exists in the same namespace as the Helm release before
installing or upgrading. For a new `soc4kafka` namespace, create it and the
Secret as follows. The token file should contain only the token, without a
trailing newline. Skip the creation commands if the namespace or Secret already
exists.

```bash
kubectl create namespace soc4kafka
kubectl -n soc4kafka create secret generic opamp-token \
  --from-file=token=/path/to/opamp-token
```

Then install or upgrade the chart with the values file:

```bash
helm upgrade --install soc4kafka \
  splunk-opentelemetry-collector-for-kafka/splunk-opentelemetry-collector-for-kafka \
  --namespace soc4kafka \
  -f values.yaml
```

Use Secret-backed environment variables for credentials in `headers`. Header
values are stored in the bridge ConfigMap and Helm release data, so do not put
literal tokens there. The chart preserves the collector's live remotely managed
configuration during later Helm upgrades by default. Set
`remoteManagement.collectorConfig.upgradeStrategy: resetFromHelm` to restore the
configuration rendered from Helm values during an upgrade.

## Disable OpAMP remote management

To stop the OpAMP Bridge while keeping the collector Helm release installed,
set `remoteManagement.enabled: false` in your values file and upgrade the
release:

```yaml
remoteManagement:
  enabled: false
```

```bash
helm upgrade soc4kafka \
  splunk-opentelemetry-collector-for-kafka/splunk-opentelemetry-collector-for-kafka \
  --namespace soc4kafka \
  -f values.yaml
```

The upgrade removes the bridge and its chart-managed RBAC resources. The
collector keeps running, and its ConfigMap is rendered from the Helm values
again; any configuration previously applied remotely is replaced. If you only
want to stop remote configuration while retaining Agent Management status
reporting, remove or unassign the configuration set in Agent Management instead
of disabling the bridge. See [Remote configuration of
OpenTelemetry Collectors](https://help.splunk.com/en/splunk-enterprise/administer/update-your-deployment/10.6/monitor-and-manage-opentelemetry-collectors/monitoring-the-status-of-opentelemetry-collectors/remote-configuration-of-opentelemetry-collectors).
