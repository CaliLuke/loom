package framework

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/CaliLuke/loom/jsonrpc/integration_tests/harness"
)

// executeBatch handles batch request scenarios
func (e *executor) executeBatch(ctx context.Context, t *testing.T, scenario Scenario) {
	t.Helper()
	e.debugf(t, "batch request size=%d", len(scenario.Batch))

	require.Equal(t, TransportHTTP, scenario.Transport, "Batch requests only supported on HTTP transport")

	client, err := harness.NewClient(e.serverURL, nil)
	require.NoError(t, err, "Failed to create client")

	batch := make([]any, 0, len(scenario.Batch))
	for _, req := range scenario.Batch {
		method := req.GetMethod(scenario.Method)
		jsonReq := map[string]any{
			"jsonrpc": "2.0",
			"method":  method,
			"params":  req.Params,
		}
		if req.ID != nil {
			jsonReq["id"] = req.ID
		}
		batch = append(batch, jsonReq)
	}

	batchJSON, err := json.Marshal(batch)
	require.NoError(t, err, "Failed to marshal batch")

	responseJSON, err := client.CallHTTPRaw(ctx, batchJSON)
	require.NoError(t, err, "Batch call failed")

	var responses []jsontext.Value
	err = json.Unmarshal(responseJSON, &responses)
	require.NoError(t, err, "Failed to parse batch response")

	require.Len(t, responses, len(scenario.ExpectBatch), "Response count mismatch")

	for i, respJSON := range responses {
		var resp map[string]any
		err := json.Unmarshal(respJSON, &resp)
		require.NoErrorf(t, err, "Failed to parse response %d", i)

		e.validateJSONRPCResponse(t, resp, scenario.ExpectBatch[i])
	}
}

// executeRaw handles raw request scenarios
func (e *executor) executeRaw(ctx context.Context, t *testing.T, scenario Scenario) {
	t.Helper()
	e.debugf(t, "raw request bytes=%d", len(scenario.RawRequest))

	require.Equal(t, TransportHTTP, scenario.Transport, "Raw requests only supported on HTTP transport")

	client, err := harness.NewClient(e.serverURL, nil)
	require.NoError(t, err, "Failed to create client")

	responseJSON, err := client.CallHTTPRaw(ctx, []byte(scenario.RawRequest))
	require.NoError(t, err, "Raw call failed")

	var resp any
	err = json.Unmarshal(responseJSON, &resp)
	require.NoError(t, err, "Failed to parse response")

	// Non-envelope raw responses may be compared directly for successful requests.
	if _, ok := resp.(map[string]any); !ok && scenario.Expect.Error == nil {
		e.compareValues(t, resp, scenario.Expect.Result, "Raw response")
		return
	}
	e.validateJSONRPCResponse(t, resp, scenario.Expect)
}

func (e *executor) validateJSONRPCResponse(t *testing.T, response any, expect Expect) {
	t.Helper()

	respMap, ok := response.(map[string]any)
	require.True(t, ok, "Expected map response, got %T", response)

	require.Equal(t, "2.0", respMap["jsonrpc"], "JSON-RPC version mismatch")
	if expect.ID != nil {
		require.Contains(t, respMap, "id", "Missing response ID")
		e.compareValues(t, respMap["id"], expect.ID, "ID")
	}

	if expect.Error != nil {
		require.NotContains(t, respMap, "result", "Error response also contains a result")
		errObj, ok := respMap["error"].(map[string]any)
		require.True(t, ok, "Expected error response, got result: %v", respMap["result"])

		e.validateErrorObject(t, errObj, expect.Error)
		return
	}
	require.NotContains(t, respMap, "error", "Expected result, got error: %v", respMap["error"])
	require.Contains(t, respMap, "result", "Missing result")
	e.compareValues(t, respMap["result"], expect.Result, "Result")
}

// compareJSONRPCMessages compares two JSON-RPC messages (used for SSE/WebSocket validation)
func (e *executor) compareJSONRPCMessages(t *testing.T, actual, expected map[string]any) {
	t.Helper()

	for _, key := range []string{"jsonrpc", "method", "params", "result", "id"} {
		if want, ok := expected[key]; ok {
			got, found := actual[key]
			require.Truef(t, found, "Expected %s in response", key)
			e.compareValues(t, got, want, key)
		}
	}

	if expectedError, ok := expected["error"]; ok {
		actualError, ok := actual["error"]
		require.True(t, ok, "Expected error in response")
		expectedErrObj, ok := expectedError.(map[string]any)
		if !ok {
			e.compareValues(t, actualError, expectedError, "error")
			return
		}
		actualErrObj, ok := actualError.(map[string]any)
		require.True(t, ok, "Expected object error in response")
		for key, expectedValue := range expectedErrObj {
			actualValue, ok := actualErrObj[key]
			require.Truef(t, ok, "Expected error.%s in response", key)
			e.compareValues(t, actualValue, expectedValue, "error."+key)
		}
	}
}

func (e *executor) debugf(t *testing.T, format string, args ...any) {
	t.Helper()
	if !e.debug {
		return
	}
	t.Logf(format, args...)
}

func (e *executor) validateErrorObject(t *testing.T, errObj map[string]any, expect *ExpectError) {
	t.Helper()

	code, ok := errObj["code"].(float64)
	require.True(t, ok, "Missing or invalid error code")
	assert.Equal(t, float64(expect.Code), code, "Error code mismatch")

	msg, ok := errObj["message"].(string)
	require.True(t, ok, "Missing or invalid error message")
	assert.Equal(t, expect.Message, msg, "Error message mismatch")

	if expect.Data != nil {
		e.compareValues(t, errObj["data"], expect.Data, "Error data")
	}
}

// compareValues compares two values, handling both simple and complex types
func (e *executor) compareValues(t *testing.T, actual, expected any, path string) {
	t.Helper()

	expectedJSON, errExp := json.Marshal(expected)
	actualJSON, errAct := json.Marshal(actual)
	if errExp == nil && errAct == nil {
		assert.JSONEq(t, string(expectedJSON), string(actualJSON), "%s mismatch", path)
	} else {
		assert.EqualValues(t, expected, actual, "%s mismatch", path)
	}
}
