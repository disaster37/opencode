package {{.GroupPackage}}

import (
	"testing"

	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	{{.GroupPackage}}v1 "{{.ModulePath}}/api/{{.Group}}/{{.APIVersion}}"
)

func TestBuildConfigMap(t *testing.T) {
	o := &{{.GroupPackage}}v1.{{.Kind}}{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "default",
			Name:      "test",
		},
		Spec: {{.GroupPackage}}v1.{{.Kind}}Spec{
			Size:    1,
			Image:   "nginx:alpine",
			Message: "hello",
		},
	}

	cm := newConfigMapBuilder(o)

	assert.Equal(t, "default", cm.Namespace)
	assert.Equal(t, "test", cm.Name)
	assert.Equal(t, "ConfigMap", cm.Kind)
	assert.Equal(t, "v1", cm.APIVersion)
	assert.Equal(t, "hello", cm.Data["message"])
	assert.Equal(t, map[string]string{
		"app.kubernetes.io/name":       "{{.KindLower}}",
		"app.kubernetes.io/instance":   "test",
		"app.kubernetes.io/managed-by": "{{.ProjectName}}",
	}, cm.Labels)
}

func TestBuildDeployment(t *testing.T) {
	o := &{{.GroupPackage}}v1.{{.Kind}}{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "default",
			Name:      "test",
		},
		Spec: {{.GroupPackage}}v1.{{.Kind}}Spec{
			Size:    2,
			Image:   "nginx:alpine",
			Message: "hello",
		},
	}

	dpl := newDeploymentBuilder(o)

	assert.Equal(t, "default", dpl.Namespace)
	assert.Equal(t, "test", dpl.Name)
	assert.Equal(t, "Deployment", dpl.Kind)
	assert.Equal(t, "apps/v1", dpl.APIVersion)
	assert.Equal(t, int32(2), *dpl.Spec.Replicas)
	assert.Equal(t, "{{.KindLower}}", dpl.Spec.Selector.MatchLabels["app.kubernetes.io/name"])
	assert.Equal(t, "test", dpl.Spec.Selector.MatchLabels["app.kubernetes.io/instance"])
	assert.Len(t, dpl.Spec.Template.Spec.Containers, 1)
	assert.Equal(t, "{{.KindLower}}", dpl.Spec.Template.Spec.Containers[0].Name)
	assert.Equal(t, "nginx:alpine", dpl.Spec.Template.Spec.Containers[0].Image)
	assert.Equal(t, int32(80), dpl.Spec.Template.Spec.Containers[0].Ports[0].ContainerPort)
	assert.Equal(t, "http", dpl.Spec.Template.Spec.Containers[0].Ports[0].Name)
}

func TestBuildDeploymentDefaultImage(t *testing.T) {
	o := &{{.GroupPackage}}v1.{{.Kind}}{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "default",
			Name:      "test",
		},
	}

	dpl := newDeploymentBuilder(o)

	assert.Equal(t, defaultImage, dpl.Spec.Template.Spec.Containers[0].Image)
	assert.Equal(t, int32(0), *dpl.Spec.Replicas)
}
