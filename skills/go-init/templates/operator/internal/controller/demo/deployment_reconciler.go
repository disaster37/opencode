package {{.GroupPackage}}

import (
	"context"

	"emperror.dev/errors"
	"github.com/disaster37/operator-sdk-extra/v3/pkg/apis/shared"
	"github.com/disaster37/operator-sdk-extra/v3/pkg/controller/multiphase"
	"github.com/sirupsen/logrus"
	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/tools/record"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	{{.GroupPackage}}v1 "{{.ModulePath}}/api/{{.Group}}/{{.APIVersion}}"
	"{{.ModulePath}}/internal/controller/common"
)

const (
	// DeploymentCondition tracks whether the Deployment operand converged.
	DeploymentCondition shared.ConditionName = "DeploymentReady"
	// DeploymentPhase is the reconcile phase that owns the Deployment operand.
	DeploymentPhase shared.PhaseName = "Deployment"
)

type deploymentReconciler struct {
	*multiphase.DefaultMultiPhaseStepReconcilerActionWithDiff[*{{.GroupPackage}}v1.{{.Kind}}, *appsv1.Deployment]
}

func newDeploymentReconciler(c client.Client, recorder record.EventRecorder) *deploymentReconciler {
	return &deploymentReconciler{
		DefaultMultiPhaseStepReconcilerActionWithDiff: multiphase.NewMultiPhaseStepReconcilerActionWithDiff[*{{.GroupPackage}}v1.{{.Kind}}, *appsv1.Deployment](
			c,
			DeploymentPhase,
			DeploymentCondition,
			recorder,
			common.FieldManager,
		).(*multiphase.DefaultMultiPhaseStepReconcilerActionWithDiff[*{{.GroupPackage}}v1.{{.Kind}}, *appsv1.Deployment]),
	}
}

// Read computes the current and expected Deployment operands for the diff.
func (r *deploymentReconciler) Read(ctx context.Context, o *{{.GroupPackage}}v1.{{.Kind}}, data map[string]any, logger *logrus.Entry) (read multiphase.MultiPhaseRead[*appsv1.Deployment], res reconcile.Result, err error) {
	deploymentList := &appsv1.DeploymentList{}
	read = multiphase.NewMultiPhaseRead[*appsv1.Deployment]()

	labelSelectors, err := labels.Parse(labelSelector(o))
	if err != nil {
		return read, res, errors.Wrap(err, "Error when generate label selector")
	}
	if err = r.Client().List(ctx, deploymentList, &client.ListOptions{Namespace: o.GetNamespace(), LabelSelector: labelSelectors}); err != nil {
		return read, res, errors.Wrap(err, "Error when read deployments")
	}

	for i := range deploymentList.Items {
		read.AddCurrentObject(&deploymentList.Items[i])
	}

	expected := newDeploymentBuilder(o)
	common.InjectTypeMeta(r.Client().Scheme(), expected)
	read.SetExpectedObjects([]*appsv1.Deployment{expected})

	return read, res, nil
}
