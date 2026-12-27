package codegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	servicedata "github.com/CaliLuke/loom/codegen/service/testdata"
	"github.com/CaliLuke/loom/internal/testingx"
)

func TestBasicCLISourcesGenerated(t *testing.T) {
	batch := testingx.NewModuleBatch(t, resolveJSONRPCTestLoomModulePath(t, t.TempDir()), "")
	for _, mapping := range []string{"basic", "query-header", "optional", "defaulted", "repeated", "ordinary-repeated", "scalar-body", "object-body"} {
		t.Run(mapping, func(t *testing.T) {
			c := batch.Case(t, mapping, "example.com/sources")
			root := RunJSONRPCDSL(t, servicedata.BasicCLISourcesDSL("jsonrpc", mapping))
			renderJSONRPCModuleFiles(t, c.Dir, c.ModulePath+"/gen", root)
			renderCodegenFiles(t, c.Dir, ClientCLIFiles(c.ModulePath+"/gen", CreateJSONRPCServices(root)))
			harness := strings.NewReplacer("TRANSPORT", "jsonrpc", "MAPPING", mapping).Replace(servicedata.BasicCLISourcesHarness)
			c.WriteFile(t, "sources_test.go", harness)
		})
	}
	batch.Check(t)
}

func TestBasicCLISourceArtifacts(t *testing.T) {
	output := os.Getenv("LOOM_BASIC_SOURCES_OUTPUT")
	if output == "" {
		t.Skip("set LOOM_BASIC_SOURCES_OUTPUT for isolated artifact comparison")
	}
	for _, mapping := range []string{"basic", "query-header", "optional", "defaulted", "repeated", "ordinary-repeated", "scalar-body", "object-body"} {
		t.Run(mapping, func(t *testing.T) {
			dir := filepath.Join(output, "jsonrpc", mapping)
			require.NoError(t, os.MkdirAll(dir, 0o700))
			renderBasicCLISources(t, dir, mapping)
		})
	}
}

func renderBasicCLISources(t *testing.T, dir, mapping string) {
	t.Helper()
	root := RunJSONRPCDSL(t, servicedata.BasicCLISourcesDSL("jsonrpc", mapping))
	renderJSONRPCModule(t, dir, "example.com/sources", root)
	renderCodegenFiles(t, dir, ClientCLIFiles("example.com/sources/gen", CreateJSONRPCServices(root)))
	path := filepath.Join(dir, "go.mod")
	module, err := os.ReadFile(path)
	require.NoError(t, err)
	module = []byte(strings.Replace(string(module), "github.com/CaliLuke/loom v1.0.0", "github.com/CaliLuke/loom v1.10.0-alpha.9.0.20261013020843-063198a2f427", 1))
	require.NoError(t, os.WriteFile(path, module, 0o600))
}
