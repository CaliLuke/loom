package scripts_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCompareRegen(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("these checks exercise Unix shell scripts")
	}
	const mcp = "github.com/CaliLuke/loom-mcp"
	for _, tc := range []struct {
		name, module, version, scenario, want string
		fail                                  bool
	}{
		{"v2", mcp + "/v2", "v2.0.1", "module", "changed_entries=0", false},
		{"unversioned", mcp, "v1.0.0", "module", "changed_entries=0", false},
		{"same size and time", mcp, "v1.0.0", "bytes", "differing_files=1", false},
		{"file and directory", mcp, "v1.0.0", "conflict", "entry", true},
		{"diff error", mcp, "v1.0.0", "error", "diff", true},
		{"patch write", mcp, "v1.0.0", "write", "diff.patch", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write := func(path, body string) {
				t.Helper()
				name := filepath.Join(dir, path)
				require.NoError(t, os.MkdirAll(filepath.Dir(name), 0o700))
				require.NoError(t, os.WriteFile(name, []byte(body), 0o700))
			}
			write("loom/go.mod", "module github.com/CaliLuke/loom\n")
			write("mcp/go.mod", "module "+tc.module+"\n")
			write("app/go.mod", "module example.org/app\n\ngo 1.24\n\nrequire "+tc.module+" "+tc.version+"\n")
			// Delegate module selection to Go, replacing only the generator.
			write("go", `#!/bin/bash
set -eu
if [[ "$1" != run ]]; then
  exec "$REAL_GO" "$@"
fi
mkdir -p "$6/gen"
touch "$6/gen/entry"
if [[ "$6" == */candidate ]]; then
  case "$SCENARIO" in
    module) [[ "$("$REAL_GO" list -m -f '{{with .Replace}}{{.Dir}}{{end}}' "$MCP_MODULE")" -ef "$PWD/../mcp" ]] || exit 1 ;;
    conflict) rm "$6/gen/entry"; mkdir "$6/gen/entry" ;;
    write) mkdir "$6/../diff.patch" ;;
  esac
fi
if [[ "$SCENARIO" == bytes ]]; then
  printf '%.1s' "$(basename "$6")" >"$6/gen/entry"
  touch -t 202001010000 "$6/gen/entry"
fi
`)
			if tc.scenario == "error" {
				write("diff", "#!/bin/bash\nexit 2\n")
			}
			goBin, err := exec.LookPath("go")
			require.NoError(t, err)
			cmd := exec.CommandContext(t.Context(), "bash", "compare_regen.sh",
				"--target-repo", dir+"/app", "--loom-root", dir+"/loom",
				"--loom-mcp-root", dir+"/mcp", "--output-dir", dir+"/out")
			cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"),
				"REAL_GO="+goBin, "MCP_MODULE="+tc.module, "SCENARIO="+tc.scenario,
				"GOWORK=off", "GOPROXY=off")
			out, err := cmd.CombinedOutput()
			if tc.fail {
				require.Error(t, err, "%s", out)
				require.NotContains(t, string(out), "Artifacts:")
			} else {
				require.NoError(t, err, "%s", out)
			}
			require.Contains(t, string(out), tc.want)
		})
	}
}
