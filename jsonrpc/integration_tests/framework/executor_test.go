package framework

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"
)

func TestHTTPPreservesNullID(t *testing.T) {
	var scenario Scenario
	require.NoError(t, yaml.Unmarshal([]byte(`
transport: http
request: {method: echo_string, id: null, params: value}
expect: {id: null, error: {code: -32600, message: "Invalid request"}}
`), &scenario))
	require.NotNil(t, scenario.Expect.ID)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		assert.JSONEq(t, `{"jsonrpc":"2.0","id":null,"method":"echo_string","params":"value"}`, string(body))
		w.WriteHeader(http.StatusBadRequest)
		_, _ = fmt.Fprint(w, `{"jsonrpc":"2.0","id":null,"error":{"code":-32600,"message":"Invalid request"}}`)
	}))
	defer srv.Close()
	e := executor{serverURL: srv.URL, timeout: 2 * time.Second}
	e.Execute(t, scenario)
	require.Equal(t, int32(1), calls.Load())
}

func TestSimpleWebSocket(t *testing.T) {
	for _, params := range []any{nil, "hello"} {
		t.Run(fmt.Sprint(params), func(t *testing.T) {
			sent := make(chan map[string]any, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var upgrader websocket.Upgrader
				conn, err := upgrader.Upgrade(w, r, nil)
				if !assert.NoError(t, err) {
					return
				}
				defer conn.Close() //nolint:errcheck
				var request map[string]any
				if !assert.NoError(t, conn.ReadJSON(&request)) {
					return
				}
				sent <- request
				assert.NoError(t, conn.WriteJSON(map[string]any{"jsonrpc": "2.0", "id": 42, "result": "reply"}))
			}))
			defer server.Close()
			executor := executor{serverURL: server.URL, timeout: 2 * time.Second}
			executor.Execute(t, Scenario{
				Transport: TransportWebSocket, Method: "fallback",
				Request: Request{Method: "echo_string_ws", ID: 42, Params: params},
				Expect:  Expect{ID: 42, Result: "reply"},
			})
			require.Len(t, sent, 1)
			req := <-sent
			require.Equal(t, "echo_string_ws", req["method"])
			require.Equal(t, "2.0", req["jsonrpc"])
			require.Equal(t, float64(42), req["id"])
			require.Equal(t, params, req["params"])
		})
	}
}

func TestWebSocketNotification(t *testing.T) {
	checkNotification(t, false)
}

func checkNotification(t *testing.T, reply bool) {
	t.Helper()
	received := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var upgrader websocket.Upgrader
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close() //nolint:errcheck
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
		close(received)
		if reply {
			_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"jsonrpc":"2.0","id":null,"result":true}`))
		}
		_, _, _ = conn.ReadMessage()
	}))
	defer srv.Close()
	e := executor{serverURL: srv.URL, timeout: 500 * time.Millisecond}
	e.Execute(t, Scenario{Transport: TransportWebSocket, Method: "echo_string_notify_ws", Expect: Expect{NoResponse: true}})
	select {
	case <-received:
	default:
		t.Fatal("Notification was never received")
	}
}

// The executor reports failures through testing.T. Run bad peers in a child test
// process so the parent can verify that every scenario failed for the right reason.
func TestRejectInvalidResponses(t *testing.T) {
	const child = "LOOM_JSONRPC_NEGATIVE_TEST"
	if os.Getenv(child) == "" {
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestRejectInvalidResponses$", "-test.timeout=10s")
		cmd.Env = append(os.Environ(), child+"=1")
		out, err := cmd.CombinedOutput()
		require.Error(t, err)
		for caseName, want := range map[string]string{
			"bad_result_id":      "ID mismatch",
			"bad_success_status": "unexpected status 400",
			"bad_error_id":       "ID mismatch",
			"bad_error_version":  "JSON-RPC version mismatch",
			"no_error_version":   "JSON-RPC version mismatch",
			"notification_reply": "Unexpected WebSocket reply to notification",
		} {
			_, report, found := strings.Cut(string(out), "--- FAIL: TestRejectInvalidResponses/"+caseName+" ")
			require.True(t, found, "%s did not fail: %s", caseName, out)
			report, _, _ = strings.Cut(report, "--- FAIL:")
			assert.Contains(t, report, want)
		}
		for _, msg := range []string{
			"Raw call failed",
			"Error response also contains a result",
			"ID mismatch", "Error code mismatch", "Error message mismatch",
			"Expected jsonrpc in response", "jsonrpc mismatch",
			"Step 1: failed to receive", "i/o timeout",
		} {
			assert.Contains(t, string(out), msg)
		}
		return
	}
	t.Run("notification_reply", func(t *testing.T) { checkNotification(t, true) })
	for name, body := range map[string]string{
		"bad_success_status": `{"jsonrpc":"2.0","id":"a","result":"ok"}`,
		"bad_result_id":      `{"jsonrpc":"2.0","id":"b","result":"ok"}`,
		"bad_error_id":       `{"jsonrpc":"2.0","id":"b","error":{"code":-32600,"message":"Invalid request"}}`,
		"bad_error_version":  `{"jsonrpc":"1.0","id":"a","error":{"code":-32600,"message":"Invalid request"}}`,
		"no_error_version":   `{"id":"a","error":{"code":-32600,"message":"Invalid request"}}`,
	} {
		t.Run(name, func(t *testing.T) {
			sc := Scenario{Transport: TransportHTTP, Request: Request{Method: "echo_string", ID: "a"}, Expect: Expect{ID: "a", Result: "ok"}}
			status := http.StatusOK
			if name == "bad_success_status" {
				status = http.StatusBadRequest
			} else if name != "bad_result_id" {
				status = http.StatusBadRequest
				sc.Expect = Expect{ID: "a", Error: &ExpectError{Code: -32600, Message: "Invalid request"}}
			}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				_, _ = fmt.Fprint(w, body)
			}))
			defer srv.Close()
			e := executor{serverURL: srv.URL, timeout: 2 * time.Second}
			e.Execute(t, sc)
		})
	}
	scenario := Scenario{Transport: TransportHTTP, RawRequest: "{", Expect: Expect{ID: "a", Error: &ExpectError{Code: -32700, Message: "Parse error"}}}
	for name, body := range map[string]string{
		"transport":   "",
		"success":     `{"jsonrpc":"2.0","id":"a","result":"success"}`,
		"wrong error": `{"jsonrpc":"2.0","id":"b","error":{"code":-32700.5,"message":"oops"}}`,
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if body == "" {
					w.WriteHeader(http.StatusBadGateway)
					return
				}
				_, _ = fmt.Fprint(w, body)
			}))
			defer srv.Close()
			e := executor{serverURL: srv.URL, timeout: 2 * time.Second}
			e.Execute(t, scenario)
		})
	}
	for name, actual := range map[string]map[string]any{"absent": {}, "numeric": {"jsonrpc": 2}} {
		t.Run(name, func(t *testing.T) {
			new(executor).compareJSONRPCMessages(t, actual, map[string]any{"jsonrpc": "2.0"})
		})
	}
	t.Run("silent websocket", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var upgrader websocket.Upgrader
			conn, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				return
			}
			defer conn.Close() //nolint:errcheck
			_, _, _ = conn.ReadMessage()
		}))
		defer srv.Close()
		runner := Runner{runnerConfig: RunnerConfig{DefaultTimeout: 250 * time.Millisecond}}
		runner.runScenario(t, srv.URL, Scenario{Transport: TransportWebSocket, Sequence: []Action{{Type: "connect"}, {Type: "receive"}}})
	})
}
