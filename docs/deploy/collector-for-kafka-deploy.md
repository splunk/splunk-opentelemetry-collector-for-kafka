# Deploy the Splunk Distribution of OpenTelemetry Collector for Kafka

Select a deployment method for your environment:

- [Install the Collector for Kubernetes using Helm](collector-for-kafka-kubernetes-install-helm.md)
- [Install the Collector for Linux using Ansible](collector-for-kafka-ansible-install.md)
- [Install the Collector manually](collector-for-kafka-manual-install.md)
- [Deploy the Collector for OCI Streaming](collector-for-kafka-oci-streaming.md)

For an overview of each method, see [Deploy the Splunk Distribution of OpenTelemetry Collector for Kafka on Kubernetes](collector-for-kafka-kubernetes.md), [Deploy the Splunk Distribution of OpenTelemetry Collector for Kafka with Ansible](collector-for-kafka-ansible.md), or [Deploy the Splunk Distribution of OpenTelemetry Collector for Kafka manually](collector-for-kafka-manual.md).

## Remote management and Supervisor installation

Remote management requires an OpAMP Supervisor in addition to the Kafka
Collector. Choose the setup for the collector's runtime:

| Collector installation | Supervisor setup |
| --- | --- |
| Kubernetes with this Kafka Helm chart | Set `remoteManagement.enabled: true`. Helm deploys the OpAMP Bridge in the same release. See [Enable OpAMP remote management](collector-for-kafka-kubernetes-install-helm.md#enable-opamp-remote-management). |
| Manual Linux binary install | Download the separate `opampsupervisor` binary and configure it to launch the SOC4Kafka binary. See [Install SOC4Kafka with the OpAMP Supervisor](collector-for-kafka-opamp-supervisor-linux.md). |
| Ansible quickstart | The existing playbook installs only the Collector. To manage it, follow the [Linux Supervisor guide](collector-for-kafka-opamp-supervisor-linux.md) after Ansible generates the config; the playbook can be extended to automate these steps. |
| OCI Streaming systemd install | The systemd procedure runs `opampsupervisor` as the service process, and the Supervisor launches the Collector. See the [OCI systemd steps](collector-for-kafka-oci-streaming.md#oci-streaming-on-ubuntu-with-systemd). |

The Kubernetes OpAMP Bridge and the standalone Linux OpAMP Supervisor are
different deployment integrations. The Helm chart installs its bridge for the
collector workload in Kubernetes; on standalone hosts, install the Supervisor
binary alongside the Collector binary.
