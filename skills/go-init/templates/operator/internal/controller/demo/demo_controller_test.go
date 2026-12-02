package {{.GroupPackage}}

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/disaster37/operator-sdk-extra/v3/pkg/controller"
	"github.com/disaster37/operator-sdk-extra/v3/pkg/helper"
	"github.com/disaster37/operator-sdk-extra/v3/pkg/test"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	condition "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	{{.GroupPackage}}v1 "{{.ModulePath}}/api/{{.Group}}/{{.APIVersion}}"
)

func (s *ControllerSuite) Test{{.Kind}}Controller() {
	key := types.NamespacedName{
		Name:      "t-cb-" + helper.RandomString(10),
		Namespace: "default",
	}
	data := map[string]any{}

	testCase := test.NewTestCase[*{{.GroupPackage}}v1.{{.Kind}}](s.T(), s.K8sClient, key, 5*time.Second, data)
	testCase.Steps = []test.TestStep[*{{.GroupPackage}}v1.{{.Kind}}]{
		doCreate{{.Kind}}Step(),
		doUpdate{{.Kind}}Step(),
		doDelete{{.Kind}}Step(),
	}

	testCase.Run()
}

func doCreate{{.Kind}}Step() test.TestStep[*{{.GroupPackage}}v1.{{.Kind}}] {
	return test.TestStep[*{{.GroupPackage}}v1.{{.Kind}}]{
		Name: "create",
		Do: func(c client.Client, key types.NamespacedName, o *{{.GroupPackage}}v1.{{.Kind}}, data map[string]any) (err error) {
			logrus.Infof("=== Add new {{.Kind}} %s/%s ===", key.Namespace, key.Name)

			cr := &{{.GroupPackage}}v1.{{.Kind}}{
				ObjectMeta: metav1.ObjectMeta{
					Name:      key.Name,
					Namespace: key.Namespace,
				},
				Spec: {{.GroupPackage}}v1.{{.Kind}}Spec{
					Size:    1,
					Image:   "nginx:alpine",
					Message: "hello",
				},
			}

			return c.Create(context.Background(), cr)
		},
		Check: func(t *testing.T, c client.Client, key types.NamespacedName, o *{{.GroupPackage}}v1.{{.Kind}}, data map[string]any) (err error) {
			cr := &{{.GroupPackage}}v1.{{.Kind}}{}

			isTimeout, err := test.RunWithTimeout(func() error {
				if err := c.Get(context.Background(), key, cr); err != nil {
					t.Fatal("{{.Kind}} not found")
				}

				// In envtest there is no kubelet, so the Ready condition never
				// becomes True; wait until the reconciler leaves Initialize.
				if cond := condition.FindStatusCondition(cr.Status.Conditions, controller.ReadyCondition.String()); cond != nil && cond.Reason != "Initialize" {
					return nil
				}

				return errors.New("Not yet created")
			}, time.Second*30, time.Second*1)
			if err != nil || isTimeout {
				t.Fatalf("All {{.Kind}} step provisionning not finished: %s", err.Error())
			}

			// ConfigMap must exist
			cm := &corev1.ConfigMap{}
			if err = c.Get(context.Background(), types.NamespacedName{Namespace: key.Namespace, Name: cr.Name}, cm); err != nil {
				t.Fatal(err)
			}
			assert.NotEmpty(t, cm.OwnerReferences)
			assert.NotEmpty(t, cm.ManagedFields)

			// Deployment must exist
			dpl := &appsv1.Deployment{}
			if err = c.Get(context.Background(), types.NamespacedName{Namespace: key.Namespace, Name: cr.Name}, dpl); err != nil {
				t.Fatal(err)
			}
			assert.NotEmpty(t, dpl.OwnerReferences)
			assert.NotEmpty(t, dpl.ManagedFields)

			// Status must be updated by the multiphase reconciler
			assert.NotEmpty(t, cr.Status.PhaseName)
			if assert.NotNil(t, cr.Status.IsOnError) {
				assert.False(t, *cr.Status.IsOnError)
			}

			return nil
		},
	}
}

func doUpdate{{.Kind}}Step() test.TestStep[*{{.GroupPackage}}v1.{{.Kind}}] {
	return test.TestStep[*{{.GroupPackage}}v1.{{.Kind}}]{
		Name: "update",
		Do: func(c client.Client, key types.NamespacedName, o *{{.GroupPackage}}v1.{{.Kind}}, data map[string]any) (err error) {
			logrus.Infof("=== Update {{.Kind}} %s/%s ===", key.Namespace, key.Name)

			if o == nil {
				return errors.New("{{.Kind}} is null")
			}
			cr := o

			// Update the message to force the ConfigMap to be rewritten.
			cr.Spec.Message = "hello updated"

			// Keep the actual version to know when is updating on Etcd
			data["lastVersion"] = cr.ResourceVersion

			return c.Update(context.Background(), cr)
		},
		Check: func(t *testing.T, c client.Client, key types.NamespacedName, o *{{.GroupPackage}}v1.{{.Kind}}, data map[string]any) (err error) {
			cr := &{{.GroupPackage}}v1.{{.Kind}}{}
			cm := &corev1.ConfigMap{}
			lastVersion := data["lastVersion"].(string)

			isTimeout, err := test.RunWithTimeout(func() error {
				if err := c.Get(context.Background(), key, cr); err != nil {
					t.Fatal("{{.Kind}} not found")
				}

				if lastVersion == cr.ResourceVersion {
					return errors.New("Not yet updated")
				}

				// The CR changed; wait for the ConfigMap to reflect the new message.
				if err := c.Get(context.Background(), types.NamespacedName{Namespace: key.Namespace, Name: cr.Name}, cm); err != nil {
					t.Fatal(err)
				}
				if cm.Data["message"] != "hello updated" {
					return errors.New("ConfigMap not yet updated")
				}

				return nil
			}, time.Second*30, time.Second*1)
			if err != nil || isTimeout {
				t.Fatalf("All {{.Kind}} step upgrading not finished: %s", err.Error())
			}

			assert.NotEmpty(t, cm.OwnerReferences)
			assert.NotEmpty(t, cm.ManagedFields)

			assert.NotEmpty(t, cr.Status.PhaseName)
			if assert.NotNil(t, cr.Status.IsOnError) {
				assert.False(t, *cr.Status.IsOnError)
			}

			return nil
		},
	}
}

func doDelete{{.Kind}}Step() test.TestStep[*{{.GroupPackage}}v1.{{.Kind}}] {
	return test.TestStep[*{{.GroupPackage}}v1.{{.Kind}}]{
		Name: "delete",
		Do: func(c client.Client, key types.NamespacedName, o *{{.GroupPackage}}v1.{{.Kind}}, data map[string]any) (err error) {
			logrus.Infof("=== Delete {{.Kind}} %s/%s ===", key.Namespace, key.Name)

			if o == nil {
				return errors.New("{{.Kind}} is null")
			}
			cr := o

			wait := int64(0)
			return c.Delete(context.Background(), cr, &client.DeleteOptions{GracePeriodSeconds: &wait})
		},
		Check: func(t *testing.T, c client.Client, key types.NamespacedName, o *{{.GroupPackage}}v1.{{.Kind}}, data map[string]any) (err error) {
			return nil
		},
	}
}
