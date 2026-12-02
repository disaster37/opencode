package {{.GroupPackage}}

import (
	"context"

	"emperror.dev/errors"
	"github.com/disaster37/operator-sdk-extra/v3/pkg/apis/shared"
	"github.com/disaster37/operator-sdk-extra/v3/pkg/controller/multiphase"
	"github.com/sirupsen/logrus"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/tools/record"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	{{.GroupPackage}}v1 "{{.ModulePath}}/api/{{.Group}}/{{.APIVersion}}"
	"{{.ModulePath}}/internal/controller/common"
)

const (
	// ConfigMapCondition tracks whether the ConfigMap operand converged.
	ConfigMapCondition shared.ConditionName = "ConfigMapReady"
	// ConfigMapPhase is the reconcile phase that owns the ConfigMap operand.
	ConfigMapPhase shared.PhaseName = "ConfigMap"
)

type configMapReconciler struct {
	*multiphase.DefaultMultiPhaseStepReconcilerAction[*{{.GroupPackage}}v1.{{.Kind}}, *corev1.ConfigMap]
}

func newConfigMapReconciler(c client.Client, recorder record.EventRecorder) *configMapReconciler {
	return &configMapReconciler{
		DefaultMultiPhaseStepReconcilerAction: multiphase.NewMultiPhaseStepReconcilerAction[*{{.GroupPackage}}v1.{{.Kind}}, *corev1.ConfigMap](
			c,
			ConfigMapPhase,
			ConfigMapCondition,
			recorder,
			common.FieldManager,
		).(*multiphase.DefaultMultiPhaseStepReconcilerAction[*{{.GroupPackage}}v1.{{.Kind}}, *corev1.ConfigMap]),
	}
}

// Read computes the current and expected ConfigMap operands for the diff.
func (r *configMapReconciler) Read(ctx context.Context, o *{{.GroupPackage}}v1.{{.Kind}}, data map[string]any, logger *logrus.Entry) (read multiphase.MultiPhaseRead[*corev1.ConfigMap], res reconcile.Result, err error) {
	cmList := &corev1.ConfigMapList{}
	read = multiphase.NewMultiPhaseRead[*corev1.ConfigMap]()

	labelSelectors, err := labels.Parse(labelSelector(o))
	if err != nil {
		return read, res, errors.Wrap(err, "Error when generate label selector")
	}
	if err = r.Client().List(ctx, cmList, &client.ListOptions{Namespace: o.GetNamespace(), LabelSelector: labelSelectors}); err != nil {
		return read, res, errors.Wrap(err, "Error when read configmaps")
	}

	for i := range cmList.Items {
		read.AddCurrentObject(&cmList.Items[i])
	}

	expected := newConfigMapBuilder(o)
	common.InjectTypeMeta(r.Client().Scheme(), expected)
	read.SetExpectedObjects([]*corev1.ConfigMap{expected})

	return read, res, nil
}
