package preview_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOperatorConfigMapHasTLSInjection(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("secrets-store-csi-driver-operator-config.yaml"))
	if err != nil {
		t.Fatalf("read config manifest: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "config.openshift.io/inject-tls: \"true\"") {
		t.Fatal("expected config.openshift.io/inject-tls annotation on operator ConfigMap")
	}
	if !strings.Contains(content, "kind: GenericOperatorConfig") {
		t.Fatal("expected GenericOperatorConfig in operator ConfigMap data")
	}
	if !strings.Contains(content, "bindAddress: 0.0.0.0:8443") {
		t.Fatal("expected servingInfo bindAddress 0.0.0.0:8443 in operator ConfigMap")
	}
}

func TestMetricsServiceHasServingCertAnnotation(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("secrets-store-csi-driver-operator-metrics-service.yaml"))
	if err != nil {
		t.Fatalf("read metrics service manifest: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "service.beta.openshift.io/serving-cert-secret-name: secrets-store-csi-driver-operator-metrics-serving-cert") {
		t.Fatal("expected serving-cert-secret-name annotation on metrics Service")
	}
	if !strings.Contains(content, "targetPort: 8443") {
		t.Fatal("expected metrics Service targetPort 8443")
	}
}

func TestClusterServiceVersionDeploymentUsesCentralTLSConfig(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("secrets-store-csi-driver-operator.clusterserviceversion.yaml"))
	if err != nil {
		t.Fatalf("read CSV manifest: %v", err)
	}
	content := string(data)
	required := []string{
		"--config=/var/run/configmaps/config/operator-config.yaml",
		"--terminate-on-files=/var/run/configmaps/config/operator-config.yaml",
		"--terminate-on-files=/var/run/secrets/serving-cert/tls.crt",
		"--terminate-on-files=/var/run/secrets/serving-cert/tls.key",
		"name: secrets-store-csi-driver-operator-config",
		"secretName: secrets-store-csi-driver-operator-metrics-serving-cert",
		"containerPort: 8443",
	}
	for _, fragment := range required {
		if !strings.Contains(content, fragment) {
			t.Fatalf("CSV deployment missing %q", fragment)
		}
	}
}
