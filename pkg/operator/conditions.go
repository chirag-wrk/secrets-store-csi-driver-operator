package operator

import (
	opv1 "github.com/openshift/api/operator/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/openshift/library-go/pkg/operator/v1helpers"
)

type staticResourceSyncAction int

const (
	staticResourceSyncManaged staticResourceSyncAction = iota
	staticResourceSyncRemoved
	staticResourceSyncUnmanaged
)

type operatorStateReader interface {
	GetOperatorState() (*opv1.OperatorSpec, *opv1.OperatorStatus, string, error)
	GetObjectMeta() (*metav1.ObjectMeta, error)
}

func staticResourceSyncState(client operatorStateReader) staticResourceSyncAction {
	opSpec, _, _, err := client.GetOperatorState()
	if err != nil {
		return staticResourceSyncUnmanaged
	}

	meta, err := client.GetObjectMeta()
	if err != nil {
		return staticResourceSyncUnmanaged
	}

	if meta.DeletionTimestamp != nil {
		return staticResourceSyncRemoved
	}
	if opSpec.ManagementState == opv1.Removed {
		return staticResourceSyncRemoved
	}
	if opSpec.ManagementState == opv1.Managed {
		return staticResourceSyncManaged
	}

	return staticResourceSyncUnmanaged
}

func shouldCreateStaticResources(client operatorStateReader) bool {
	return staticResourceSyncState(client) == staticResourceSyncManaged
}

func shouldDeleteStaticResources(client operatorStateReader) bool {
	return staticResourceSyncState(client) == staticResourceSyncRemoved
}

func staticResourceConditionFuncs(client v1helpers.OperatorClient) (func() bool, func() bool) {
	return func() bool {
			return shouldCreateStaticResources(client)
		}, func() bool {
			return shouldDeleteStaticResources(client)
		}
}
