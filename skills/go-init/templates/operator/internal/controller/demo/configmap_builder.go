package {{.GroupPackage}}

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	{{.GroupPackage}}v1 "{{.ModulePath}}/api/{{.Group}}/{{.APIVersion}}"
)

// newConfigMapBuilder builds the ConfigMap that exposes the {{.Kind}} message to
// the operand. The caller must inject TypeMeta before Server-Side Apply.
func newConfigMapBuilder(o *{{.GroupPackage}}v1.{{.Kind}}) *corev1.ConfigMap {
	return &corev1.ConfigMap{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "v1",
			Kind:       "ConfigMap",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      o.Name,
			Namespace: o.Namespace,
			Labels:    labelsFor(o),
		},
		Data: map[string]string{
			"message": o.Spec.Message,
		},
	}
}
