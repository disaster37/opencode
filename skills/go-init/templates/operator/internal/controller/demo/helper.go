package {{.GroupPackage}}

import (
	"fmt"

	{{.GroupPackage}}v1 "{{.ModulePath}}/api/{{.Group}}/{{.APIVersion}}"
)

const (
	// instanceLabel identifies every operand owned by a given {{.Kind}} instance.
	instanceLabel = "app.kubernetes.io/instance"

	// nameLabel carries the {{.KindLower}} resource name shared by the operand resources.
	nameLabel = "app.kubernetes.io/name"

	// managedByLabel marks the resources this operator owns.
	managedByLabel = "app.kubernetes.io/managed-by"
)

// labelsFor returns the deterministic labels shared by every operand of the
// given {{.Kind}} instance. They are stable across reconciles so Server-Side
// Apply does not churn.
func labelsFor(o *{{.GroupPackage}}v1.{{.Kind}}) map[string]string {
	return map[string]string{
		nameLabel:      "{{.KindLower}}",
		instanceLabel:  o.Name,
		managedByLabel: "{{.ProjectName}}",
	}
}

// labelSelector selects every operand owned by the given {{.Kind}} instance.
func labelSelector(o *{{.GroupPackage}}v1.{{.Kind}}) string {
	return fmt.Sprintf("%s=%s,%s=%s", nameLabel, "{{.KindLower}}", instanceLabel, o.Name)
}
