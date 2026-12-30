# Install SOC4Kafka with the OpAMP Supervisor on Linux

Use the OpAMP Supervisor to register a standalone SOC4Kafka Collector with
Splunk Agent Management and receive remote Collector configuration. The
Supervisor and Collector run on the same Linux host. Stop any existing direct
Collector process before starting the Supervisor; it launches the Collector as
its managed child process.

This procedure uses the standalone `opampsupervisor` and SOC4Kafka Collector
binaries. Replace the example versions with versions supported by your
environment. Confirm compatibility before mixing Supervisor and Collector
versions.

## 1. Enable Agent Management

In Splunk Enterprise, open **Settings → Agent management → OTel Collectors**.
If prompted, select **Enable OTel Collectors management** and restart Splunk
Enterprise.

Under **Settings → Tokens**, create an authentication token for a user with the
`data_management_agent` role. Store the token securely; you will place it in
the Supervisor configuration in the next steps.

## 2. Download the binaries

Run these commands on the collector host. This example uses `/home/splunker`
and Linux AMD64. Use matching binaries for your host architecture.

```bash
mkdir -p /home/splunker
cd /home/splunker
curl -fL -o opampsupervisor \
  'https://github.com/open-telemetry/opentelemetry-collector-releases/releases/download/cmd%2Fopampsupervisor%2Fv0.167.0/opampsupervisor_0.167.0_linux_amd64'
curl -fL -o otelcol_linux_amd64 \
  'https://github.com/signalfx/splunk-otel-collector/releases/download/v0.167.0/otelcol_linux_amd64'
chmod 0755 opampsupervisor otelcol_linux_amd64
```

## 3. Create the Supervisor configuration

Put your working SOC4Kafka pipeline in `/home/splunker/config.yaml`. If
necessary, start with the [SOC4Kafka configuration examples](../configure/collector-for-kafka-configure.md).
Use environment variable references for Kafka and HEC secrets in this file.

Save the following as `/home/splunker/supervisor.yaml`. Replace the Agent
Management hostname, bearer token, and metadata values. The TLS setting below
skips server certificate verification for a lab. In production, trust the
server certificate and omit the `tls` block.

```yaml
server:
  endpoint: https://agent-manager.example.com:8089/services/tenant/agent-management/v2/opamp/otel
  headers:
    Authorization: "Bearer <agent-management-token>"
  tls:
    insecure_skip_verify: true
storage:
  directory: /home/splunker/storage
capabilities:
  accepts_remote_config: true
  reports_effective_config: true
  reports_health: true
agent:
  executable: /home/splunker/otelcol_linux_amd64
  config_files:
    - /home/splunker/config.yaml
  validate_config: true
  description:
    identifying_attributes:
      service.name: soc4kafka
      service.namespace: data-ingestion
    non_identifying_attributes:
      deployment.environment.name: production
      soc4kafka.kafka_cluster: kafka-eu1
      soc4kafka.owner: platform-ingestion
```

Restrict access to the Supervisor configuration because it contains the Agent
Management token:

```bash
chmod 600 /home/splunker/supervisor.yaml
```

## 4. Start the Supervisor and check registration

If you already run this Collector directly, stop that instance first. Set any
environment variables referenced by `config.yaml` in the shell where you start
the Supervisor. For example, source a protected environment file before
starting the process.

```bash
/home/splunker/opampsupervisor --config=/home/splunker/supervisor.yaml
```

Leave the Supervisor running. In Splunk Enterprise, open **Settings → Agent
management → OTel Collectors**. Find Service Name `soc4kafka` and confirm it
has a recent Check-In. Open the collector's **Details** to check its metadata
and **Effective configuration** to inspect the Kafka pipeline.

## 5. Create and assign a configuration set

Open **OTel Collectors → Configuration Sets → Create Configuration Set**. Name
it `soc4kafka-lab`, upload the Collector's `config.yaml`, and select **Save**.
Use environment variable references for Kafka and HEC secrets in the uploaded
configuration.

Return to **OTel Collectors**, select the collector, and choose **Actions →
Assign configuration set**. Select `soc4kafka-lab` and click **Assign**.

## Run it as a Linux service

For a persistent service, run `opampsupervisor` under systemd. Store the
environment variables needed by the Collector in a protected environment file
and reference it with `EnvironmentFile=` in the service unit. Ensure the
service account can read `supervisor.yaml` and `config.yaml`, write the
Supervisor storage directory, and execute both binaries. See the [OCI
Streaming systemd procedure](collector-for-kafka-oci-streaming.md#oci-streaming-on-ubuntu-with-systemd)
for a complete unit-file example that starts the Supervisor.

For remote management from Kubernetes, use the [Kafka Helm chart's OpAMP
Bridge](collector-for-kafka-kubernetes-install-helm.md#enable-opamp-remote-management);
the standalone-host Supervisor procedure is for collectors running directly on
Linux hosts.
