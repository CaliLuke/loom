package codegen

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/CaliLuke/loom/internal/testingx"
)

func TestTransportImportAliasReservationsCoverGeneratedImports(t *testing.T) {
	for _, c := range localNameDesigns {
		t.Run(c.Name, func(t *testing.T) {
			const modulePath = "example.com/importnames"
			dir := renderLocalNameModule(t, modulePath, c.Design, localNameMarker+"svc")
			// These controlled designs contain no authored external custom types.
			// Their external imports therefore describe framework alias ownership.
			names := testingx.ServicePackageImportNames(t, dir, modulePath+"/gen")
			require.NotEmpty(t, names)
			require.Subset(t, transportGeneratedImportNames, names)
		})
	}
}

func TestTransportServiceImportAliasForMIME(t *testing.T) {
	root := RunHTTPDSL(t, func() {
		localNameDSL("mime", "ordinary")
	})
	services := CreateHTTPServices(root)
	require.NotEqual(t, "mime", services.Get("mime").Service.PkgName)
	require.Equal(t, "ordinary", services.Get("ordinary").Service.PkgName)
}

func TestTransportMIMEServiceGeneratedModule(t *testing.T) {
	for _, name := range []string{"mime", "ordinary"} {
		t.Run(name, func(t *testing.T) {
			dir := renderLocalNameModule(t, "example.com/mimenames", localNameDSL, name)
			runGoCommand(t, dir, "mod", "tidy")
			runGoCommand(t, dir, "vet", "./...")
		})
	}
}
