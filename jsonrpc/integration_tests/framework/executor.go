package framework

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CaliLuke/loom/jsonrpc/integration_tests/harness"
)

// executor handles test scenario execution
type executor struct {
	serverURL string
	timeout   time.Duration
	debug     bool
	cli       *harness.CLIClient
}

// Execute runs a test scenario
func (e *executor) Execute(t *testing.T, scenario Scenario) {
	t.Helper()
	e.debugf(t, "execute scenario=%q transport=%s method=%s", scenario.Name, scenario.Transport, scenario.Request.GetMethod(scenario.Method))

	ctx, cancel := context.WithTimeout(t.Context(), e.timeout)
	defer cancel()
	switch {
	case len(scenario.Sequence) > 0:
		e.executeStreaming(ctx, t, scenario)
	case len(scenario.Batch) > 0:
		e.executeBatch(ctx, t, scenario)
	case scenario.RawRequest != "":
		e.executeRaw(ctx, t, scenario)
	case scenario.Transport == TransportCLI:
		e.executeCLI(ctx, t, scenario)
	case scenario.Transport == TransportHTTP:
		e.executeHTTP(ctx, t, scenario)
	case scenario.Transport == TransportWebSocket:
		e.executeWebSocket(ctx, t, scenario)
	case scenario.Transport == TransportSSE:
		e.executeSSE(ctx, t, scenario)
	default:
		require.Failf(t, "Unknown transport", "Unknown transport: %s", scenario.Transport)
	}
}

func (r Request) rpcRequest(fallback string) harness.JSONRPCRequest {
	req := harness.JSONRPCRequest{Method: r.GetMethod(fallback), Params: r.Params, ID: r.ID}
	// nil uses the harness default version. An empty value omits the field.
	if r.JSONRPC == "-" {
		req.JSONRPC = new(string)
	} else if r.JSONRPC != "" {
		req.JSONRPC = &r.JSONRPC
	}
	return req
}

// The generated CLI chooses its own request ID and only exposes the result.
func (e *executor) executeCLI(ctx context.Context, t *testing.T, scenario Scenario) {
	t.Helper()
	require.NotNil(t, e.cli, "Generated CLI unavailable")
	require.Nil(t, scenario.Request.ID, "Use HTTP to send a specific ID")
	require.Empty(t, scenario.Request.JSONRPC, "Use HTTP to send a specific version")
	require.Nil(t, scenario.Expect.ID, "Use HTTP to check a response ID")
	require.Nil(t, scenario.Expect.Error, "Use HTTP to check error envelopes")
	require.False(t, scenario.Expect.NoResponse, "Use HTTP for notifications")
	method := scenario.Request.GetMethod(scenario.Method)
	service, name, ok := strings.Cut(method, ".")
	if !ok {
		service, name = "test", method
	}
	result, err := e.cli.CallMethod(ctx, service, name, scenario.Request.Params)
	require.NoError(t, err, "CLI call failed")
	var value any
	require.NoError(t, json.Unmarshal(result, &value), "Invalid CLI result")
	e.compareValues(t, value, scenario.Expect.Result, "CLI result")
}

func (e *executor) executeHTTP(ctx context.Context, t *testing.T, scenario Scenario) {
	t.Helper()
	req := scenario.Request.rpcRequest(scenario.Method)
	client, err := harness.NewClient(e.serverURL, nil)
	require.NoError(t, err, "Failed to create client")
	var result jsontext.Value
	if scenario.Expect.Error == nil {
		result, err = client.CallHTTP(ctx, req)
	} else {
		// HTTP 400 can carry a JSON-RPC error. Validate its envelope below.
		body, marshalErr := req.HTTPBody()
		require.NoError(t, marshalErr, "Failed to marshal HTTP request")
		result, err = client.CallHTTPRaw(ctx, body)
	}
	require.NoError(t, err, "HTTP call failed")

	if scenario.Expect.NoResponse {
		assert.Nil(t, result, "Expected no response for notification")
		return
	}

	require.NotNil(t, result, "Expected response but got none")
	e.debugf(t, "http response bytes=%d", len(result))
	var resp any
	require.NoError(t, json.Unmarshal(result, &resp), "Failed to parse response")
	e.validateJSONRPCResponse(t, resp, scenario.Expect)
}

func (e *executor) webSocketClient(t *testing.T) *harness.Client {
	t.Helper()
	client, err := harness.NewClient(e.serverURL, nil)
	require.NoError(t, err, "Failed to create client")
	t.Cleanup(func() { assert.NoError(t, client.CloseWebSocket()) })
	return client
}

func (e *executor) executeWebSocket(ctx context.Context, t *testing.T, scenario Scenario) {
	t.Helper()
	client := e.webSocketClient(t)
	require.NoError(t, client.ConnectWebSocket(ctx))
	require.NoError(t, client.SendWebSocket(ctx, scenario.Request.rpcRequest(scenario.Method)))
	msg, err := client.ReceiveWebSocket(ctx)
	if scenario.Expect.NoResponse {
		// Observe the connection until the scenario deadline. Any frame is a failure.
		require.Error(t, err, "Unexpected WebSocket reply to notification: %s", msg)
		var netErr net.Error
		require.True(t, errors.As(err, &netErr) && netErr.Timeout(), "WebSocket notification read failed: %v", err)
		return
	}
	require.NoError(t, err, "Failed to receive WebSocket response")
	var response map[string]any
	require.NoError(t, json.Unmarshal(msg, &response), "Failed to unmarshal WebSocket response")
	e.validateJSONRPCResponse(t, response, scenario.Expect)
}

// executeSSE handles Server-Sent Events scenarios
func (e *executor) executeSSE(ctx context.Context, t *testing.T, scenario Scenario) {
	t.Helper()

	client, err := harness.NewClient(e.serverURL, nil)
	require.NoError(t, err, "Failed to create client")

	req := scenario.Request.rpcRequest(scenario.Method)
	e.debugf(t, "sse request method=%s", req.Method)

	events, err := client.CallSSE(ctx, req)
	require.NoError(t, err, "SSE request failed")
	e.debugf(t, "sse event count=%d", len(events))

	if scenario.Expect.NoResponse {
		require.Len(t, events, 0, "Expected no SSE events for notification")
		return
	}

	require.Len(t, events, 1, "Expected exactly one SSE event")
	var response map[string]any
	err = json.Unmarshal(events[0].Data, &response)
	require.NoError(t, err, "Failed to unmarshal SSE response")

	require.Equal(t, "message", events[0].Type, "Unexpected SSE event type")
	e.validateJSONRPCResponse(t, response, scenario.Expect)
}

// executeStreaming handles streaming scenarios with sequences
func (e *executor) executeStreaming(ctx context.Context, t *testing.T, scenario Scenario) {
	t.Helper()

	switch scenario.Transport {
	case TransportWebSocket:
		e.executeWebSocketSequence(ctx, t, scenario)
	case TransportSSE:
		e.executeSSESequence(ctx, t, scenario)
	default:
		require.Failf(t, "Unsupported transport", "Transport %s does not support streaming", scenario.Transport)
	}
}

// executeWebSocketSequence handles WebSocket streaming sequences
func (e *executor) executeWebSocketSequence(ctx context.Context, t *testing.T, scenario Scenario) {
	t.Helper()

	client := e.webSocketClient(t)
	for i, step := range scenario.Sequence {
		e.debugf(t, "websocket step=%d type=%s", i, step.Type)
		switch step.Type {
		case "connect":
			err := client.ConnectWebSocket(ctx)
			require.NoErrorf(t, err, "Step %d: failed to connect WebSocket", i)

		case "send":
			if !client.IsConnected() {
				err := client.ConnectWebSocket(ctx)
				require.NoErrorf(t, err, "Step %d: failed to auto-connect WebSocket", i)
			}

			require.NotNilf(t, step.Data, "Step %d: send step requires data", i)

			reqData, ok := step.Data.(map[string]any)
			require.Truef(t, ok, "Step %d: invalid request data format", i)

			method, ok := reqData["method"].(string)
			require.Truef(t, ok, "Step %d: send requires a string method", i)
			req := harness.JSONRPCRequest{
				Method: method,
				Params: reqData["params"],
				ID:     reqData["id"],
			}

			// Mark HasID when id key present (even if it's null)
			if _, hasID := reqData["id"]; hasID {
				req.HasID = true
			}

			// Handle custom jsonrpc field if specified
			if jsonrpcVal, ok := reqData["jsonrpc"]; ok {
				if jsonrpcStr, ok := jsonrpcVal.(string); ok {
					if jsonrpcStr == "-" {
						// Special value to omit the field
						emptyStr := ""
						req.JSONRPC = &emptyStr
					} else {
						req.JSONRPC = &jsonrpcStr
					}
				}
			}
			// If not specified, JSONRPC remains nil and defaults to "2.0"

			err := client.SendWebSocket(ctx, req)
			require.NoErrorf(t, err, "Step %d: failed to send", i)

		case "receive":
			msg, err := client.ReceiveWebSocket(ctx)
			require.NoErrorf(t, err, "Step %d: failed to receive", i)

			var response map[string]any
			err = json.Unmarshal(msg, &response)
			require.NoErrorf(t, err, "Step %d: failed to unmarshal response", i)

			if expected, ok := step.Expect.(map[string]any); ok {
				e.compareJSONRPCMessages(t, response, expected)
			} else {
				require.Failf(t, "Invalid expected value", "Step %d: expected value must be a map", i)
			}

		case "close":
			err := client.CloseWebSocket()
			require.NoErrorf(t, err, "Step %d: failed to close WebSocket", i)

		default:
			require.Failf(t, "Unknown step type", "Step %d: unknown step type: %s", i, step.Type)
		}

		if step.Delay > 0 {
			select {
			case <-time.After(step.Delay):
			case <-ctx.Done():
				t.Fatalf("Step %d: %v", i, ctx.Err())
			}
		}
	}
}

// executeSSESequence handles SSE streaming sequences
func (e *executor) executeSSESequence(ctx context.Context, t *testing.T, scenario Scenario) {
	t.Helper()

	// SSE only supports server-to-client streaming
	require.True(t, scenario.Request.Params != nil || scenario.Request.ID != nil, "SSE requires an initial request")

	client, err := harness.NewClient(e.serverURL, nil)
	require.NoError(t, err, "Failed to create client")

	req := scenario.Request.rpcRequest(scenario.Method)
	e.debugf(t, "sse sequence request method=%s steps=%d", req.Method, len(scenario.Sequence))
	events, err := client.CallSSE(ctx, req)
	require.NoError(t, err, "SSE request failed")
	e.debugf(t, "sse sequence event count=%d", len(events))

	require.Len(t, events, len(scenario.Sequence), "Event count mismatch")

	for i, step := range scenario.Sequence {
		require.Equalf(t, "receive", step.Type, "SSE only supports 'receive' steps, got %s", step.Type)

		// For SSE streaming, step.Expect contains the full expected JSON-RPC message.
		expectedMsg, ok := step.Expect.(map[string]any)
		require.True(t, ok, "Step %d: invalid expect format", i)

		e.validateSSEEvent(t, events[i], expectedMsg, i)
	}
}

func (e *executor) validateSSEEvent(t *testing.T, event harness.SSEEvent, expectedMsg map[string]any, step int) {
	t.Helper()

	require.Equalf(t, "message", event.Type, "Step %d: unexpected SSE event type", step)

	var response map[string]any
	err := json.Unmarshal(event.Data, &response)
	require.NoErrorf(t, err, "Failed to unmarshal event %d", step)
	e.compareJSONRPCMessages(t, response, expectedMsg)
}
