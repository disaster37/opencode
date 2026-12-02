package {{.APIVersion}}

import (
	multiphase "github.com/disaster37/operator-sdk-extra/v3/pkg/apis/multiphase"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// {{.Kind}}Spec defines the desired state of {{.Kind}}.
type {{.Kind}}Spec struct {
	// Size is the number of operand replicas to run.
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=1
	// +operator-sdk:csv:customresourcedefinitions:type=spec
	Size int32 `json:"size,omitempty"`

	// Image is the operand container image.
	// +kubebuilder:default="nginx:alpine"
	// +operator-sdk:csv:customresourcedefinitions:type=spec
	Image string `json:"image,omitempty"`

	// Message is exposed to the operand through a ConfigMap.
	// +kubebuilder:default="hello"
	// +operator-sdk:csv:customresourcedefinitions:type=spec
	Message string `json:"message,omitempty"`
}

// {{.Kind}}Status defines the observed state of {{.Kind}}.
//
// It embeds the operator-sdk-extra multiphase status so the reconciler can
// track the current phase, conditions and error state on the CRD.
type {{.Kind}}Status struct {
	multiphase.DefaultMultiPhaseObjectStatus `json:",inline"`
}

//+kubebuilder:object:root=true
//+kubebuilder:subresource:status
//+kubebuilder:resource:path={{.KindLower}}s,scope=Namespaced
//+kubebuilder:printcolumn:name="Phase",type="string",JSONPath=".status.phase",description="Current reconcile phase"
//+kubebuilder:printcolumn:name="Error",type="boolean",JSONPath=".status.isOnError",description="Is the reconciler on error"
//+kubebuilder:printcolumn:name="Ready",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status",description="Is the resource ready"
//+kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"

// {{.Kind}} is the Schema for the {{.KindLower}}s API.
type {{.Kind}} struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   {{.Kind}}Spec   `json:"spec,omitempty"`
	Status {{.Kind}}Status `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// {{.Kind}}List contains a list of {{.Kind}}.
type {{.Kind}}List struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []{{.Kind}} `json:"items"`
}

func init() {
	SchemeBuilder.Register(&{{.Kind}}{}, &{{.Kind}}List{})
}
