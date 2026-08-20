package operator

import (
	"context"
	"fmt"

	configv1 "github.com/openshift/api/config/v1"
	configclient "github.com/openshift/client-go/config/clientset/versioned"
	"github.com/openshift/library-go/pkg/config/client"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"
	"k8s.io/klog/v2"
)

// ClusterTLSServingInfoMutator returns a mutator that applies the cluster TLS
// security profile to the operator metrics HTTPS server when required by tlsAdherence.
func ClusterTLSServingInfoMutator() func(*configv1.ServingInfo) error {
	return func(servingInfo *configv1.ServingInfo) error {
		kubeConfig, err := client.GetKubeConfigOrInClusterConfig("", nil)
		if err != nil {
			return fmt.Errorf("failed to get kubeconfig for TLS profile: %w", err)
		}

		configClient, err := configclient.NewForConfig(rest.AddUserAgent(kubeConfig, operatorName))
		if err != nil {
			return fmt.Errorf("failed to create config client for TLS profile: %w", err)
		}

		apiServer, err := configClient.ConfigV1().APIServers().Get(context.Background(), clusterAPIServerName, metav1.GetOptions{})
		if errors.IsNotFound(err) {
			klog.Warningf("APIServer/%s not found, using default TLS settings for operator metrics server", clusterAPIServerName)
			return nil
		}
		if err != nil {
			return fmt.Errorf("failed to get APIServer/%s: %w", clusterAPIServerName, err)
		}

		ApplyClusterTLSSecurityProfileToServingInfo(apiServer, servingInfo)
		return nil
	}
}
