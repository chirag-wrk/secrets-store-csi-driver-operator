package operator

import (
	"errors"
	"testing"
	"time"

	opv1 "github.com/openshift/api/operator/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type fakeOperatorStateReader struct {
	spec *opv1.OperatorSpec
	meta *metav1.ObjectMeta
	err  error
}

func (f *fakeOperatorStateReader) GetOperatorState() (*opv1.OperatorSpec, *opv1.OperatorStatus, string, error) {
	if f.err != nil {
		return nil, nil, "", f.err
	}
	return f.spec, &opv1.OperatorStatus{}, "", nil
}

func (f *fakeOperatorStateReader) GetObjectMeta() (*metav1.ObjectMeta, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.meta, nil
}

func TestStaticResourceSyncState(t *testing.T) {
	now := metav1.NewTime(time.Now())

	tests := []struct {
		name           string
		management     opv1.ManagementState
		deletionTime   *metav1.Time
		wantCreate     bool
		wantDelete     bool
		wantSyncAction staticResourceSyncAction
	}{
		{
			name:           "managed without deletion timestamp creates resources",
			management:     opv1.Managed,
			wantCreate:     true,
			wantDelete:     false,
			wantSyncAction: staticResourceSyncManaged,
		},
		{
			name:           "managed with deletion timestamp deletes resources",
			management:     opv1.Managed,
			deletionTime:   &now,
			wantCreate:     false,
			wantDelete:     true,
			wantSyncAction: staticResourceSyncRemoved,
		},
		{
			name:           "removed management state deletes resources",
			management:     opv1.Removed,
			wantCreate:     false,
			wantDelete:     true,
			wantSyncAction: staticResourceSyncRemoved,
		},
		{
			name:           "unmanaged skips sync",
			management:     opv1.Unmanaged,
			wantCreate:     false,
			wantDelete:     false,
			wantSyncAction: staticResourceSyncUnmanaged,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := &fakeOperatorStateReader{
				spec: &opv1.OperatorSpec{ManagementState: tt.management},
				meta: &metav1.ObjectMeta{DeletionTimestamp: tt.deletionTime},
			}

			if got := staticResourceSyncState(reader); got != tt.wantSyncAction {
				t.Fatalf("staticResourceSyncState() = %v, want %v", got, tt.wantSyncAction)
			}
			if got := shouldCreateStaticResources(reader); got != tt.wantCreate {
				t.Fatalf("shouldCreateStaticResources() = %v, want %v", got, tt.wantCreate)
			}
			if got := shouldDeleteStaticResources(reader); got != tt.wantDelete {
				t.Fatalf("shouldDeleteStaticResources() = %v, want %v", got, tt.wantDelete)
			}
		})
	}
}

func TestStaticResourceSyncStateOnError(t *testing.T) {
	reader := &fakeOperatorStateReader{err: errors.New("get operator state failed")}
	if got := staticResourceSyncState(reader); got != staticResourceSyncUnmanaged {
		t.Fatalf("staticResourceSyncState() = %v, want %v", got, staticResourceSyncUnmanaged)
	}
}
