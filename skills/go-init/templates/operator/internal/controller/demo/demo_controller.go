package {{.GroupPackage}}

import (
	"context"

	"github.com/disaster37/operator-sdk-extra/v3/pkg/apis/shared"
	"github.com/disaster37/operator-sdk-extra/v3/pkg/controller"
	"github.com/disaster37/operator-sdk-extra/v3/pkg/controller/multiphase"
	"github.com/sirupsen/logrus"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	k8scontroller "sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	{{.GroupPackage}}v1 "{{.ModulePath}}/api/{{.Group}}/{{.APIVersion}}"
)

const (
	mainFinalizer shared.FinalizerName = "{{.Group}}.{{.Domain}}/finalizer"
)

// {{.Kind}}Reconciler reconciles a {{.Kind}} object.
type {{.Kind}}Reconciler struct {
	controller.Controller
	multiphase.MultiPhaseReconciler[*{{.GroupPackage}}v1.{{.Kind}}]
	multiphase.MultiPhaseReconcilerAction[*{{.GroupPackage}}v1.{{.Kind}}]
	name            string
	stepReconcilers []multiphase.MultiPhaseStepReconcilerAction[*{{.GroupPackage}}v1.{{.Kind}}, client.Object]
}

// New{{.Kind}}Reconciler builds the {{.Kind}} controller from the operator-sdk-extra
// multiphase primitives. The step reconcilers run in order and each owns one
// operand resource.
func New{{.Kind}}Reconciler(c client.Client, logger *logrus.Entry, recorder record.EventRecorder) controller.Controller {
	configMapStep := newConfigMapReconciler(c, recorder)
	deploymentStep := newDeploymentReconciler(c, recorder)

	return &{{.Kind}}Reconciler{
		Controller: controller.NewController(),
		MultiPhaseReconciler: multiphase.NewMultiPhaseReconciler[*{{.GroupPackage}}v1.{{.Kind}}](
			c,
			"{{.KindLower}}",
			mainFinalizer,
			logger,
			recorder,
		),
		MultiPhaseReconcilerAction: multiphase.NewMultiPhaseReconcilerAction[*{{.GroupPackage}}v1.{{.Kind}}](
			c,
			controller.ReadyCondition,
			recorder,
		),
		name: "{{.KindLower}}",
		stepReconcilers: []multiphase.MultiPhaseStepReconcilerAction[*{{.GroupPackage}}v1.{{.Kind}}, client.Object]{
			multiphase.As[*{{.GroupPackage}}v1.{{.Kind}}, *corev1.ConfigMap, client.Object](configMapStep),
			multiphase.AsWithDiff[*{{.GroupPackage}}v1.{{.Kind}}, *appsv1.Deployment, client.Object](deploymentStep),
		},
	}
}

//+kubebuilder:rbac:groups={{.Group}}.{{.Domain}},resources={{.KindLower}}s,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups={{.Group}}.{{.Domain}},resources={{.KindLower}}s/status,verbs=get;update;patch
//+kubebuilder:rbac:groups={{.Group}}.{{.Domain}},resources={{.KindLower}}s/finalizers,verbs=update
//+kubebuilder:rbac:groups="core",resources=events,verbs=patch;get;create
//+kubebuilder:rbac:groups="core",resources=configmaps,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups="apps",resources=deployments,verbs=get;list;watch;create;update;patch;delete

// Client resolves the embedded Client ambiguity between the two multiphase mixins.
func (r *{{.Kind}}Reconciler) Client() client.Client {
	return r.MultiPhaseReconcilerAction.Client()
}

// Recorder resolves the embedded Recorder ambiguity between the two multiphase mixins.
func (r *{{.Kind}}Reconciler) Recorder() record.EventRecorder {
	return r.MultiPhaseReconcilerAction.Recorder()
}

// Reconcile delegates to the operator-sdk-extra multiphase reconciler, which
// drives the step reconcilers and the finalizer lifecycle.
func (r *{{.Kind}}Reconciler) Reconcile(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
	o := &{{.GroupPackage}}v1.{{.Kind}}{}
	data := map[string]any{}

	return r.MultiPhaseReconciler.Reconcile(ctx, req, o, data, r, r.stepReconcilers...)
}

// SetupWithManager wires the CRD and its owned operands into the manager.
func (r *{{.Kind}}Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&{{.GroupPackage}}v1.{{.Kind}}{}).
		Owns(&corev1.ConfigMap{}).
		Owns(&appsv1.Deployment{}).
		WithOptions(k8scontroller.Options{
			RateLimiter: controller.DefaultControllerRateLimiter[reconcile.Request](),
		}).
		Complete(r)
}
