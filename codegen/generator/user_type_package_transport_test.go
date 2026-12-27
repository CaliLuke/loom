package generator

import (
	"testing"

	"github.com/stretchr/testify/require"

	codegentestdata "github.com/CaliLuke/loom/codegen/testdata"
	"github.com/CaliLuke/loom/internal/testingx"
)

// TestUserTypePackageGeneratedCodeCompiles compiles the service and transport
// packages generated for user types placed in a custom package with
// struct:pkg:path metadata and exposed on HTTP, gRPC, and JSON-RPC. The
// transport generators must import the custom package themselves.
func TestUserTypePackageGeneratedCodeCompiles(t *testing.T) {
	dir := buildGeneratedModule(t, "example.com/usertypepkg", codegentestdata.UserTypePackageTransportsDSL)
	output, err := testingx.RunCmd(dir, "go", "vet", "./...")
	require.NoError(t, err, output)
}
