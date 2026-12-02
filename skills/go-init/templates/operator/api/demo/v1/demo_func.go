package {{.APIVersion}}

import "github.com/disaster37/operator-sdk-extra/v3/pkg/object"

// GetStatus exposes the embedded multiphase status so the operator-sdk-extra
// reconciler can drive the {{.Kind}} lifecycle.
func (h *{{.Kind}}) GetStatus() object.MultiPhaseObjectStatus {
	return &h.Status
}
