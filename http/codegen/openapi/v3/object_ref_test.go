package openapiv3

import (
	"encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"
)

func TestReusableObjectReferenceAnnotations(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value any
		fresh func() any
	}{
		{"body", &RequestBodyRef{Ref: "#/components/requestBodies/Input", Description: new(""), Summary: new("hint")}, func() any {
			return &RequestBodyRef{}
		}},
		{"header", &HeaderRef{Ref: "#/components/headers/Trace", Description: new("local"), Summary: new("")}, func() any {
			return &HeaderRef{}
		}},
		{"response", &ResponseRef{Ref: "#/components/responses/Result", Description: new(""), Summary: new("")}, func() any {
			return &ResponseRef{}
		}},
		{"inherited-body", &RequestBodyRef{Ref: "#/components/requestBodies/Input"}, func() any {
			return &RequestBodyRef{}
		}},
		{"inherited-header", &HeaderRef{Ref: "#/components/headers/Trace"}, func() any {
			return &HeaderRef{}
		}},
		{"inline-body", &RequestBodyRef{Value: &RequestBody{Description: "body"}}, func() any {
			return &RequestBodyRef{Ref: "stale", Description: new("stale"), Summary: new("stale")}
		}},
		{"inline-header", &HeaderRef{Value: &Header{Description: "header"}}, func() any {
			return &HeaderRef{Ref: "stale", Description: new("stale"), Summary: new("stale")}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, format := range []string{"json", "yaml"} {
				t.Run(format, func(t *testing.T) {
					checkReferenceRoundTrip(t, format, tc.value, tc.fresh())
				})
			}
		})
	}
}

func TestReferenceReceiverReuse(t *testing.T) {
	checkReferenceReuse(t, "parameter", ParameterRef{Ref: "#/components/parameters/Page"}, ParameterRef{Value: &Parameter{Name: "page", In: "query"}})
	checkReferenceReuse(t, "callback", CallbackRef{Ref: "#/components/callbacks/Complete"}, CallbackRef{Value: map[string]*PathItem{"{$request.body#/url}": {Summary: "completed"}}})
	checkReferenceReuse(t, "example", ExampleRef{Ref: "#/components/examples/Input"}, ExampleRef{Value: &Example{Value: "demo"}})
	checkReferenceReuse(t, "link", LinkRef{Ref: "#/components/links/Next"}, LinkRef{Value: &Link{OperationID: "next"}})
	checkReferenceReuse(t, "security", SecuritySchemeRef{Ref: "#/components/securitySchemes/Auth"}, SecuritySchemeRef{Value: &SecurityScheme{Type: "http", Scheme: "basic"}})
	checkReferenceReuse(t, "media", MediaTypeRef{Ref: "#/components/mediaTypes/Input"}, MediaTypeRef{Value: &MediaType{Example: "text"}})
}

func checkReferenceReuse[T any](t *testing.T, name string, ref, inline T) {
	t.Helper()
	for _, format := range []string{"json", "yaml"} {
		t.Run(name+"/"+format, func(t *testing.T) {
			var got T
			for _, want := range []T{ref, inline, ref} {
				checkReferenceRoundTrip(t, format, &want, &got)
			}
		})
	}
}

func checkReferenceRoundTrip(t *testing.T, format string, want, got any) {
	t.Helper()
	if format == "json" {
		wire, err := json.Marshal(want, json.Deterministic(true))
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(wire, got))
	} else {
		wire, err := yaml.Marshal(want)
		require.NoError(t, err)
		require.NoError(t, yaml.Unmarshal(wire, got))
	}
	require.Equal(t, want, got)
}

func TestReferenceReceiverOnDecodeError(t *testing.T) {
	for _, wire := range []string{`{"$ref":{}}`, `{"name":"partial","required":"invalid"}`} {
		for _, format := range []string{"json", "yaml"} {
			t.Run(format+"/"+wire, func(t *testing.T) {
				got := ParameterRef{Value: &Parameter{Name: "original", In: "query"}}
				var err error
				if format == "json" {
					err = json.Unmarshal([]byte(wire), &got)
				} else {
					err = yaml.Unmarshal([]byte(wire), &got)
				}
				require.Error(t, err)
				require.Equal(t, ParameterRef{Value: &Parameter{Name: "original", In: "query"}}, got)
			})
		}
	}
}
