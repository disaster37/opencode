package {{.GroupPackage}}

import (
	"testing"

	"github.com/disaster37/operator-sdk-extra/v3/pkg/test"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/suite"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	{{.GroupPackage}}v1 "{{.ModulePath}}/api/{{.Group}}/{{.APIVersion}}"
)

// ControllerSuite runs the {{.Kind}} controller against envtest.
type ControllerSuite struct {
	test.EnvTestSuite
}

func TestControllers(t *testing.T) {
	suite.Run(t, new(ControllerSuite))
}

func (s *ControllerSuite) SetupSuite() {
	s.Config = test.EnvTestSuiteConfig{
		CRDDirectoryPaths: []string{"../../../config/crd/bases"},
		SchemeRegistrations: []test.SchemeRegistration{
			func(sc *runtime.Scheme) { utilruntime.Must({{.GroupPackage}}v1.AddToScheme(sc)) },
		},
		ControllerSetupFuncs: []test.ControllerSetupFunc{
			func(mgr ctrl.Manager, c client.Client, cfg *rest.Config) {
				r := New{{.Kind}}Reconciler(c, logrus.NewEntry(logrus.StandardLogger()), mgr.GetEventRecorderFor("{{.AppName}}"))
				if err := r.SetupWithManager(mgr); err != nil {
					panic(err)
				}
			},
		},
		ErrorIfCRDPathMissing: true,
	}
	s.EnvTestSuite.SetupSuite()
}
