package common

import (
	"reflect"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/record"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"
)

// FieldManager is the stable Server-Side Apply field manager name shared by
// every controller of this operator. Changing it orphans every field applied
// under the old name, so treat it as part of the API contract.
const FieldManager = "{{.ProjectName}}"

// InjectTypeMeta is a safety net that sets apiVersion/kind (TypeMeta) on the
// given objects using the provided scheme. Server-Side Apply requires apiVersion
// and kind in the apply patch, so this guards against a builder that forgets to
// set them; the sample builders set TypeMeta explicitly. Objects that already
// carry a non-empty kind are left untouched, and objects the scheme cannot
// resolve are skipped instead of failing the reconcile.
func InjectTypeMeta[T client.Object](scheme *runtime.Scheme, objs ...T) {
	for _, obj := range objs {
		v := reflect.ValueOf(obj)
		if v.Kind() == reflect.Pointer && v.IsNil() {
			continue
		}
		if obj.GetObjectKind().GroupVersionKind().Kind != "" {
			continue
		}
		if gvks, _, err := scheme.ObjectKinds(obj); err == nil && len(gvks) > 0 {
			obj.GetObjectKind().SetGroupVersionKind(gvks[0])
		}
	}
}

// LegacyEventRecorder returns the legacy record.EventRecorder consumed by the
// operator-sdk-extra reconcilers. controller-runtime deprecates
// Manager.GetEventRecorderFor in favor of the new events API, but the library
// still requires record.EventRecorder, so the legacy accessor must be used
// until it migrates.
func LegacyEventRecorder(mgr manager.Manager, name string) record.EventRecorder {
	//nolint:staticcheck // kept for the legacy operator-sdk-extra record.EventRecorder API
	//lint:ignore SA1019 kept for the legacy operator-sdk-extra record.EventRecorder API
	return mgr.GetEventRecorderFor(name)
}
