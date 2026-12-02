package {{.GroupPackage}}

import (
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"

	{{.GroupPackage}}v1 "{{.ModulePath}}/api/{{.Group}}/{{.APIVersion}}"
)

const defaultImage = "nginx:alpine"

// newDeploymentBuilder builds the Deployment that runs the operand. The caller
// must inject TypeMeta before Server-Side Apply.
func newDeploymentBuilder(o *{{.GroupPackage}}v1.{{.Kind}}) *appsv1.Deployment {
	labels := labelsFor(o)

	image := o.Spec.Image
	if image == "" {
		image = defaultImage
	}

	return &appsv1.Deployment{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "apps/v1",
			Kind:       "Deployment",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      o.Name,
			Namespace: o.Namespace,
			Labels:    labels,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: ptr.To(o.Spec.Size),
			Selector: &metav1.LabelSelector{
				MatchLabels: labels,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: labels,
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{
							Name:  "{{.KindLower}}",
							Image: image,
							Ports: []corev1.ContainerPort{
								{
									Name:          "http",
									ContainerPort: 80,
									Protocol:      corev1.ProtocolTCP,
								},
							},
						},
					},
				},
			},
		},
	}
}
