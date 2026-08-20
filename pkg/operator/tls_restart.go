package operator

import (
	"context"
	"os"
	"time"

	configv1 "github.com/openshift/api/config/v1"
	configinformers "github.com/openshift/client-go/config/informers/externalversions"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/tools/cache"
	"k8s.io/klog/v2"
)

const tlsRestartPollInterval = time.Minute

// watchAPIServerTLSProfileRestart exits the process when the cluster APIServer TLS
// security profile or tlsAdherence policy changes so the operator pod restarts with
// updated metrics server TLS settings.
func watchAPIServerTLSProfileRestart(ctx context.Context, configInformers configinformers.SharedInformerFactory) {
	go func() {
		if !wait.PollUntilContextCancel(ctx, tlsRestartPollInterval, true, func(ctx context.Context) (bool, error) {
			return configInformers.Config().V1().APIServers().Informer().HasSynced(), nil
		}) {
			klog.Error("failed to sync APIServer informer for TLS profile restart watcher")
			return
		}

		lister := configInformers.Config().V1().APIServers().Lister()
		initial, err := lister.Get(clusterAPIServerName)
		if err != nil {
			klog.Errorf("failed to read APIServer/%s for TLS profile restart watcher: %v", clusterAPIServerName, err)
			return
		}

		initialState, err := tlsProfileStateFromAPIServer(initial)
		if err != nil {
			klog.Errorf("failed to parse initial APIServer TLS profile state: %v", err)
			return
		}

		informer := configInformers.Config().V1().APIServers().Informer()
		_, _ = informer.AddEventHandler(cache.ResourceEventHandlerFuncs{
			AddFunc: func(obj interface{}) {
				checkAPIServerTLSProfileRestart(initialState, obj)
			},
			UpdateFunc: func(_, newObj interface{}) {
				checkAPIServerTLSProfileRestart(initialState, newObj)
			},
			DeleteFunc: func(obj interface{}) {
				checkAPIServerTLSProfileRestart(initialState, obj)
			},
		})
	}()
}

func checkAPIServerTLSProfileRestart(initial tlsProfileState, obj interface{}) {
	apiServer, ok := obj.(*configv1.APIServer)
	if !ok || apiServer == nil || apiServer.Name != clusterAPIServerName {
		return
	}

	current, err := tlsProfileStateFromAPIServer(apiServer)
	if err != nil {
		klog.Errorf("failed to parse APIServer TLS profile state: %v", err)
		return
	}

	if initial.equal(current) {
		return
	}

	klog.Info("cluster APIServer TLS configuration changed (tlsAdherence or tlsSecurityProfile), restarting operator to apply new metrics server TLS settings")
	os.Exit(0)
}
