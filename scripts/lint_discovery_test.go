package scripts_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLintDiscovery(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("these checks exercise Unix shell scripts")
	}
	for _, tc := range []struct {
		gate, failure string
	}{
		{"filesize", "find"},
		{"name_scope", "find"},
		{"name_scope", "grep"},
		{"object_openness", "grep"},
		{"json_v2", "git"},
		{"test_sources", "find"},
		{"test_sources", "nested"},
		{"test_sources", "testdata"},
	} {
		t.Run(tc.gate+"/"+tc.failure, func(t *testing.T) {
			root := t.TempDir()
			write := func(name, content string) {
				t.Helper()
				path := filepath.Join(root, name)
				require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
				require.NoError(t, os.WriteFile(path, []byte(content), 0o700))
			}
			script := "lint_" + tc.gate + ".sh"
			for _, name := range []string{script, "lint_grep.sh"} {
				src, err := os.ReadFile(name)
				require.NoError(t, err)
				write("scripts/"+name, string(src))
			}
			write("go.mod", "")
			write("nested/go.mod", "")
			write("codegen/check.go", "package codegen\n")
			write("testdata/example/check.go", "package example\n")
			write("bin/go", "#!/bin/sh\nexit 0\n")
			write("bin/git", "#!/bin/sh\nif [ \"$FAIL\" = git ]; then exit 2; fi\nexit 1\n")
			write("bin/grep", "#!/bin/sh\nif [ \"$FAIL\" = grep ]; then exit 2; fi\nexec /usr/bin/grep \"$@\"\n")
			// Even a complete-looking list is unsafe when find reports an error.
			write("bin/find", `#!/bin/sh
/usr/bin/find "$@" || exit $?
case "$*" in
  *"! -path ./go.mod"*) scan=nested ;;
  *"-name *.go -path */testdata/*"*) scan=testdata ;;
  *) scan=find ;;
esac
if [ "$scan" = "$FAIL" ]; then exit 2; fi
`)
			for _, failure := range []string{"", tc.failure} {
				cmd := exec.CommandContext(t.Context(), "bash", "scripts/"+script)
				cmd.Dir = root
				cmd.Env = append(os.Environ(), "PATH="+root+"/bin:"+os.Getenv("PATH"),
					"GOLANGCI_LINT=/usr/bin/true", "FAIL="+failure)
				out, err := cmd.CombinedOutput()
				if failure == "" {
					require.NoError(t, err, "%s", out)
				} else {
					require.Error(t, err, "%s", out)
					require.Equal(t, 2, cmd.ProcessState.ExitCode(), "%s", out)
				}
			}
		})
	}
}
