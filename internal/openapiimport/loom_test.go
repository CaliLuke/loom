package openapiimport

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

// Each design still runs the CLI in a fresh process and module. Only the
// immutable executable is shared across calls, including regeneration checks.
var importerCLI struct {
	once sync.Once
	dir  string
	path string
	err  error
}

func TestMain(m *testing.M) {
	code := m.Run()
	if importerCLI.dir != "" {
		if err := os.RemoveAll(importerCLI.dir); err != nil {
			fmt.Fprintf(os.Stderr, "remove importer CLI: %v\n", err)
			code = 1
		}
	}
	os.Exit(code)
}

func loomBinary(t *testing.T) string {
	t.Helper()
	root := repositoryRoot(t)
	importerCLI.once.Do(func() {
		importerCLI.dir, importerCLI.err = os.MkdirTemp("", "loom-import-cli-")
		if importerCLI.err != nil {
			return
		}
		importerCLI.path = filepath.Join(importerCLI.dir, "loom")
		build := exec.Command("go", "build", "-o", importerCLI.path, "./cmd/loom")
		build.Dir = root
		if output, err := build.CombinedOutput(); err != nil {
			importerCLI.err = fmt.Errorf("build loom: %w\n%s", err, output)
		}
	})
	require.NoError(t, importerCLI.err)
	return importerCLI.path
}
