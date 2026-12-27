package framework

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCollectMethodsPreservesGRPC(t *testing.T) {
	plain := Scenario{Method: "echo_string"}
	mixed := Scenario{Method: "grpc_echo_string"}
	batch := Scenario{Batch: []Request{{Method: "grpc_echo_string"}, {Method: "echo_string"}, {Method: "echo_string_notify_typo"}}}
	for _, scenarios := range [][]Scenario{{plain, mixed}, {mixed, plain}, {batch}} {
		r := Runner{config: Config{Scenarios: scenarios}}
		methods := r.collectMethods()
		require.Len(t, methods, 1)
		require.True(t, methods["echo_string"].GRPC)
		design := renderDesignSource(NewGenerator(t.TempDir(), methods).buildDesignData())
		require.Equal(t, 1, strings.Count(design, `Method("echo_string"`))
		require.Equal(t, 1, strings.Count(design, "GRPC(func() {})"))
	}
}

func TestExternalRunner(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = fmt.Fprint(w, `{"jsonrpc":"2.0","id":"a","error":{"code":-32600,"message":"Missing method field"}}`)
	}))
	defer srv.Close()
	const scenario = `
settings: {base_url: %q, timeout: 5s}
scenarios:
  - name: invalid
    transport: http
    raw_request: '{"jsonrpc":"2.0","id":"a"}'
    expect:
      id: a
      error: {code: -32600, message: "Missing method field"}
`
	for _, tc := range []struct {
		name, base, url, timeout string
		opts                     []RunnerOption
		want                     time.Duration
	}{
		{"yaml", srv.URL, "", "", nil, 5 * time.Second},
		{"env", "", srv.URL, "4s", nil, 4 * time.Second},
		{"options only", "", "", "", []RunnerOption{WithServerURL(srv.URL)}, 5 * time.Second},
		{"override env", "", "http://127.0.0.1:1", "4s", []RunnerOption{WithServerURL(srv.URL), WithTimeout(3 * time.Second)}, 3 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "scenarios.yaml")
			require.NoError(t, os.WriteFile(path, fmt.Appendf(nil, scenario, tc.base), 0o600))
			t.Setenv("JSONRPC_TEST_SERVER_URL", tc.url)
			t.Setenv("JSONRPC_TEST_TIMEOUT", tc.timeout)
			runner, err := NewRunner(path, append(tc.opts, WithFilter(""), WithParallel(false))...)
			require.NoError(t, err)
			require.Equal(t, tc.want, runner.runnerConfig.DefaultTimeout)
			before := calls.Load()
			runner.Run(t)
			require.Equal(t, before+1, calls.Load())
			require.Empty(t, runner.TestDir())
		})
	}
}
