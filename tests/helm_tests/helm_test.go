package helm_tests

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type manifest map[string]interface{}

func renderChart(t *testing.T, args ...string) ([]manifest, string, error) {
	t.Helper()

	chartPath := chartDirectory(t)
	commandArgs := []string{"template", "test-release", chartPath, "--namespace", "test-namespace", "--set", "fullnameOverride=soc4kafka"}
	commandArgs = append(commandArgs, args...)
	output, err := exec.Command("helm", commandArgs...).CombinedOutput()
	if err != nil {
		return nil, string(output), err
	}

	decoder := yaml.NewDecoder(bytes.NewReader(output))
	manifests := make([]manifest, 0)
	for {
		var document manifest
		err := decoder.Decode(&document)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("decode rendered Helm manifest: %v", err)
		}
		if len(document) > 0 {
			manifests = append(manifests, document)
		}
	}
	return manifests, string(output), nil
}

func chartDirectory(t *testing.T) string {
	t.Helper()
	_, testFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("could not locate Helm test source")
	}
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(testFile), "../.."))
	return filepath.Join(repoRoot, "helm-chart", "splunk-opentelemetry-collector-for-kafka")
}

func runCommand(t *testing.T, command string, args ...string) string {
	t.Helper()
	output, err := exec.Command(command, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v failed: %v\n%s", command, args, err, output)
	}
	return string(output)
}

func findResource(manifests []manifest, kind, name string) manifest {
	for _, document := range manifests {
		metadata := asMap(document["metadata"])
		if document["kind"] == kind && metadata["name"] == name {
			return document
		}
	}
	return nil
}

func hasKind(manifests []manifest, kind string) bool {
	for _, document := range manifests {
		if document["kind"] == kind {
			return true
		}
	}
	return false
}

func asMap(value interface{}) map[string]interface{} {
	switch result := value.(type) {
	case map[string]interface{}:
		return result
	case manifest:
		return map[string]interface{}(result)
	}
	return map[string]interface{}{}
}

func nestedMap(value interface{}, keys ...string) map[string]interface{} {
	current := asMap(value)
	for _, key := range keys {
		current = asMap(current[key])
	}
	return current
}

func stringList(value interface{}) []string {
	values, ok := value.([]interface{})
	if !ok {
		return nil
	}
	result := make([]string, 0, len(values))
	for _, value := range values {
		item, ok := value.(string)
		if !ok {
			return nil
		}
		result = append(result, item)
	}
	return result
}

func TestRemoteManagementDisabledByDefault(t *testing.T) {
	manifests, _, err := renderChart(t)
	if err != nil {
		t.Fatalf("helm template failed: %v", err)
	}
	for _, kind := range []string{"Role", "RoleBinding", "ClusterRole", "ClusterRoleBinding"} {
		if hasKind(manifests, kind) {
			t.Errorf("remote management disabled, but rendered a %s", kind)
		}
	}
	for _, name := range []string{"soc4kafka-opamp-bridge", "soc4kafka-opamp-bridge-config"} {
		for _, kind := range []string{"Deployment", "ConfigMap", "ServiceAccount"} {
			if findResource(manifests, kind, name) != nil {
				t.Errorf("remote management disabled, but rendered %s %q", kind, name)
			}
		}
	}

	collectorConfig := findResource(manifests, "ConfigMap", "soc4kafka-config")
	if collectorConfig == nil {
		t.Fatal("collector ConfigMap was not rendered")
	}
	metadata := asMap(collectorConfig["metadata"])
	if annotations := asMap(metadata["annotations"]); annotations["splunk.com/remote-management-config"] != nil {
		t.Errorf("remote-management annotation should be absent when disabled; got %v", annotations)
	}
}

func TestRemoteManagementRendersBridgeAndSecretReference(t *testing.T) {
	valuesFile := filepath.Join("testdata", "remote-management.yaml")
	manifests, rendered, err := renderChart(t, "--values", valuesFile)
	if err != nil {
		t.Fatalf("helm template failed: %v\n%s", err, rendered)
	}

	bridgeName := "soc4kafka-opamp-bridge"
	bridgeConfig := findResource(manifests, "ConfigMap", bridgeName+"-config")
	if bridgeConfig == nil {
		t.Fatal("OpAMP Bridge ConfigMap was not rendered")
	}
	configYAML := asMap(bridgeConfig["data"])["config.yaml"]
	configString, ok := configYAML.(string)
	if !ok {
		t.Fatal("OpAMP Bridge ConfigMap has no config.yaml string")
	}
	var bridge map[string]interface{}
	if err := yaml.Unmarshal([]byte(configString), &bridge); err != nil {
		t.Fatalf("decode OpAMP Bridge config: %v", err)
	}
	if got := bridge["endpoint"]; got != "https://agent-management.example:8089/services/tenant/agent-management/v2/opamp/otel" {
		t.Errorf("unexpected OpAMP endpoint: %v", got)
	}
	if got := nestedMap(bridge, "headers")["Authorization"]; got != "Bearer ${OPAMP_TOKEN}" {
		t.Errorf("Authorization header should reference the secret-backed environment variable; got %v", got)
	}
	if got := nestedMap(bridge, "tls")["insecure_skip_verify"]; got != false {
		t.Errorf("TLS certificate verification should remain enabled; got %v", got)
	}
	capabilities := nestedMap(bridge, "capabilities")
	for _, capability := range []string{"AcceptsRemoteConfig", "ReportsEffectiveConfig", "ReportsHealth", "ReportsOwnMetrics", "ReportsRemoteConfig"} {
		if capabilities[capability] != true {
			t.Errorf("bridge capability %s should be enabled; got %v", capability, capabilities[capability])
		}
	}
	agents, ok := nestedMap(bridge, "standalone")["agents"].([]interface{})
	if !ok || len(agents) != 1 {
		t.Fatalf("expected one standalone agent mapping, got %v", nestedMap(bridge, "standalone")["agents"])
	}
	agent := asMap(agents[0])
	if got := agent["namespace"]; got != "test-namespace" {
		t.Errorf("agent mapping namespace = %v, want test-namespace", got)
	}
	if got := nestedMap(agent, "workloadRef")["name"]; got != "soc4kafka" {
		t.Errorf("workload reference name = %v", got)
	}
	bridgeDescriptionAttributes := nestedMap(bridge, "description", "non_identifying_attributes")
	if got := bridgeDescriptionAttributes["splunk.connector.product"]; got != "connectors" {
		t.Errorf("Kafka connector product attribute = %v, want connectors", got)
	}
	if got := bridgeDescriptionAttributes["splunk.connector.type"]; got != "kafka" {
		t.Errorf("Kafka connector type attribute = %v, want kafka", got)
	}
	workloadDescriptionAttributes := nestedMap(agent, "description", "non_identifying_attributes")
	if _, ok := workloadDescriptionAttributes["splunk.connector.product"]; ok {
		t.Error("Kafka connector product attribute should be on bridge description, not workload description")
	}
	if _, ok := workloadDescriptionAttributes["splunk.connector.type"]; ok {
		t.Error("Kafka connector type attribute should be on bridge description, not workload description")
	}
	if _, ok := nestedMap(agent, "config")["kafka"]; !ok {
		t.Error("bridge config should map the kafka collector config file")
	}

	for _, kind := range []string{"Role", "RoleBinding", "ClusterRole", "ClusterRoleBinding"} {
		if !hasKind(manifests, kind) {
			t.Errorf("expected bridge RBAC resource %s", kind)
		}
	}
	clusterRole := findResource(manifests, "ClusterRole", bridgeName)
	if clusterRole == nil {
		t.Fatal("bridge ClusterRole was not rendered")
	}
	clusterRules, ok := clusterRole["rules"].([]interface{})
	if !ok || len(clusterRules) != 1 {
		t.Fatalf("expected one bridge ClusterRole rule, got %v", clusterRole["rules"])
	}
	clusterRule := asMap(clusterRules[0])
	if got := strings.Join(stringList(clusterRule["resources"]), ","); got != "namespaces" {
		t.Errorf("ClusterRole resources = %q, want namespaces", got)
	}
	if got := strings.Join(stringList(clusterRule["resourceNames"]), ","); got != "kube-system" {
		t.Errorf("ClusterRole resourceNames = %q, want kube-system", got)
	}
	if got := strings.Join(stringList(clusterRule["verbs"]), ","); got != "get" {
		t.Errorf("ClusterRole verbs = %q, want get", got)
	}
	if findResource(manifests, "ServiceAccount", bridgeName) == nil {
		t.Error("bridge ServiceAccount was not rendered")
	}
	bridgeDeployment := findResource(manifests, "Deployment", bridgeName)
	if bridgeDeployment == nil {
		t.Fatal("bridge Deployment was not rendered")
	}
	containers, ok := nestedMap(bridgeDeployment, "spec", "template", "spec")["containers"].([]interface{})
	if !ok {
		t.Fatal("bridge Deployment containers were not rendered")
	}
	if len(containers) != 1 {
		t.Fatalf("expected one bridge container, got %d", len(containers))
	}
	container := asMap(containers[0])
	envs, ok := container["env"].([]interface{})
	if !ok {
		t.Fatal("bridge container environment variables were not rendered")
	}
	foundSecretRef := false
	for _, value := range envs {
		env := asMap(value)
		if env["name"] != "OPAMP_TOKEN" {
			continue
		}
		secretKeyRef := nestedMap(env, "valueFrom", "secretKeyRef")
		foundSecretRef = secretKeyRef["name"] == "opamp-token" && secretKeyRef["key"] == "token"
	}
	if !foundSecretRef {
		t.Error("OPAMP_TOKEN should come from the configured Kubernetes Secret key")
	}
	collectorConfig := findResource(manifests, "ConfigMap", "soc4kafka-config")
	if collectorConfig == nil {
		t.Fatal("collector ConfigMap was not rendered")
	}
	annotations := asMap(asMap(collectorConfig["metadata"])["annotations"])
	if annotations["splunk.com/remote-management-config"] != "true" {
		t.Errorf("collector ConfigMap missing remote-management annotation: %v", annotations)
	}
}

func TestRemoteManagementRequiresEndpoint(t *testing.T) {
	_, output, err := renderChart(t, "--set", "remoteManagement.enabled=true")
	if err == nil {
		t.Fatal("helm template succeeded without a required OpAMP endpoint")
	}
	if !strings.Contains(output, "/remoteManagement/opampBridge/endpoint is required") {
		t.Errorf("unexpected Helm error: %s", output)
	}
}

func TestRemoteManagementCanUseExistingServiceAccountWithoutRBAC(t *testing.T) {
	valuesFile := filepath.Join("testdata", "remote-management.yaml")
	manifests, rendered, err := renderChart(t,
		"--values", valuesFile,
		"--set", "remoteManagement.opampBridge.serviceAccount.create=false",
		"--set", "remoteManagement.opampBridge.serviceAccount.name=existing-opamp-bridge",
		"--set", "remoteManagement.opampBridge.rbac.create=false",
	)
	if err != nil {
		t.Fatalf("helm template failed: %v\n%s", err, rendered)
	}
	if findResource(manifests, "ServiceAccount", "existing-opamp-bridge") != nil {
		t.Error("chart rendered a ServiceAccount configured as externally managed")
	}
	bridgeDeployment := findResource(manifests, "Deployment", "soc4kafka-opamp-bridge")
	if bridgeDeployment == nil {
		t.Fatal("bridge Deployment was not rendered")
	}
	if got := nestedMap(bridgeDeployment, "spec", "template", "spec")["serviceAccountName"]; got != "existing-opamp-bridge" {
		t.Errorf("bridge serviceAccountName = %v, want existing-opamp-bridge", got)
	}
	for _, kind := range []string{"Role", "RoleBinding", "ClusterRole", "ClusterRoleBinding"} {
		if hasKind(manifests, kind) {
			t.Errorf("RBAC disabled, but rendered a %s", kind)
		}
	}
}

func TestCollectorConfigUpgradeStrategy(t *testing.T) {
	if os.Getenv("RUN_HELM_UPGRADE_TESTS") != "true" {
		t.Skip("set RUN_HELM_UPGRADE_TESTS=true to run against a Kubernetes cluster")
	}

	const namespace = "opamp-upgrade-test"
	const release = "opamp-upgrade-test"
	const configMapName = "soc4kafka-config"
	const remoteConfig = "remotely-managed-config-sentinel"
	chartPath := chartDirectory(t)
	valuesFile := filepath.Join("testdata", "remote-management.yaml")

	t.Cleanup(func() {
		_ = exec.Command("helm", "uninstall", release, "--namespace", namespace).Run()
		_ = exec.Command("kubectl", "delete", "namespace", namespace, "--wait=false").Run()
	})

	baseArgs := []string{"--namespace", namespace, "--set", "fullnameOverride=soc4kafka", "--values", valuesFile}
	installArgs := append([]string{"upgrade", "--install", release, chartPath, "--create-namespace"}, baseArgs...)
	runCommand(t, "helm", installArgs...)

	patch := `{"metadata":{"annotations":{"splunk.com/remote-management-config":"true"}},"data":{"config.yaml":"` + remoteConfig + `"}}`
	runCommand(t, "kubectl", "patch", "configmap", configMapName, "--namespace", namespace, "--type=merge", "--patch", patch)

	upgradeArgs := append([]string{"upgrade", release, chartPath}, baseArgs...)
	runCommand(t, "helm", upgradeArgs...)
	configAfterPreserve := getConfigMap(t, namespace, configMapName)
	if strings.TrimSuffix(configAfterPreserve, "\n") != remoteConfig {
		t.Fatalf("preserve strategy changed live config: got %q, want %q", configAfterPreserve, remoteConfig)
	}

	resetArgs := append([]string{"upgrade", release, chartPath}, baseArgs...)
	resetArgs = append(resetArgs, "--set", "remoteManagement.collectorConfig.upgradeStrategy=resetFromHelm")
	runCommand(t, "helm", resetArgs...)
	configAfterReset := getConfigMap(t, namespace, configMapName)

	resetValues := append([]string{"--values", valuesFile, "--set", "remoteManagement.collectorConfig.upgradeStrategy=resetFromHelm"}, "--set", "fullnameOverride=soc4kafka")
	expectedManifests, output, err := renderChart(t, resetValues...)
	if err != nil {
		t.Fatalf("helm template for resetFromHelm failed: %v\n%s", err, output)
	}
	expectedConfigMap := findResource(expectedManifests, "ConfigMap", configMapName)
	if expectedConfigMap == nil {
		t.Fatal("expected collector ConfigMap was not rendered")
	}
	expectedConfig := asMap(expectedConfigMap["data"])["config.yaml"]
	if _, ok := expectedConfig.(string); !ok {
		t.Fatal("rendered collector ConfigMap has no config.yaml string")
	}
	if configAfterReset != expectedConfig {
		t.Fatalf("resetFromHelm did not restore rendered Helm config")
	}

	runCommand(t, "kubectl", "patch", "configmap", configMapName, "--namespace", namespace, "--type=merge", "--patch", patch)
	disableArgs := append([]string{"upgrade", release, chartPath}, baseArgs...)
	disableArgs = append(disableArgs, "--set", "remoteManagement.enabled=false")
	runCommand(t, "helm", disableArgs...)
	configAfterDisable := getConfigMap(t, namespace, configMapName)
	if configAfterDisable != expectedConfig {
		t.Fatal("disabling remote management did not restore rendered Helm config")
	}
	collectorConfigYAML := runCommand(t, "kubectl", "get", "configmap", configMapName, "--namespace", namespace, "--output=yaml")
	var collectorConfig manifest
	if err := yaml.Unmarshal([]byte(collectorConfigYAML), &collectorConfig); err != nil {
		t.Fatalf("decode collector ConfigMap after disabling remote management: %v", err)
	}
	annotations := asMap(asMap(collectorConfig["metadata"])["annotations"])
	if annotations["splunk.com/remote-management-config"] != nil {
		t.Errorf("remote-management annotation remains after disabling: %v", annotations)
	}
	remainingManifest := runCommand(t, "helm", "get", "manifest", release, "--namespace", namespace)
	if strings.Contains(remainingManifest, "soc4kafka-opamp-bridge") {
		t.Error("Helm release still contains OpAMP Bridge resources after disabling remote management")
	}
}

func getConfigMap(t *testing.T, namespace, name string) string {
	t.Helper()
	output := runCommand(t, "kubectl", "get", "configmap", name, "--namespace", namespace, "--output=yaml")
	var configMap manifest
	if err := yaml.Unmarshal([]byte(output), &configMap); err != nil {
		t.Fatalf("decode live ConfigMap: %v", err)
	}
	config, ok := asMap(configMap["data"])["config.yaml"].(string)
	if !ok {
		t.Fatal("collector ConfigMap has no config.yaml string")
	}
	return config
}
