package ir

import (
	"encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/CaliLuke/loom/expr"
	"github.com/CaliLuke/loom/http/codegen/internal/representation"
	"github.com/CaliLuke/loom/http/codegen/internal/transportir"
)

func TestInitExamplesRequiresPreparedTarget(t *testing.T) {
	attribute := &expr.AttributeExpr{
		Type:         expr.String,
		UserExamples: []*expr.ExampleExpr{{Value: "must-not-fallback"}},
	}

	require.Panics(t, func() {
		initExamples(&MediaType{}, attribute, false, nil)
	})
	require.Panics(t, func() {
		initExamples(&MediaType{}, attribute, false,
			&transportir.ValueTarget{})
	})
}

func TestInitExamplesUsesOnlyPreparedTarget(t *testing.T) {
	attribute := &expr.AttributeExpr{
		Type:         expr.String,
		UserExamples: []*expr.ExampleExpr{{Value: "prepared"}},
	}
	prepared, err := representation.PrepareStandaloneValues(attribute, expr.NewRandom("prepared"), true)
	require.NoError(t, err)
	target := &MediaType{}

	initExamples(target, attribute, false, prepared)

	require.Equal(t, "prepared", target.Example)
}

func TestInitExamplesPreservesPreparedOmission(t *testing.T) {
	attribute := &expr.AttributeExpr{Type: expr.String}
	target := &MediaType{}

	initExamples(target, attribute, false,
		&transportir.ValueTarget{ExamplesPrepared: true})

	require.Nil(t, target.Example)
	require.Empty(t, target.Examples)
}

func TestInitExamplesPreservesSingletonComponentMetadata(t *testing.T) {
	tests := []struct {
		name           string
		componentName  string
		wantStructured bool
	}{
		{name: "unnamed"},
		{name: "whitespace-only name", componentName: " \t "},
		{name: "explicit name", componentName: "  SingletonSearchExample  ", wantStructured: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			meta := expr.MetaExpr{
				"openapi:example:summary": []string{"Authored singleton summary"},
			}
			if test.componentName != "" {
				meta["openapi:component:example"] = []string{test.componentName}
			}
			attribute := &expr.AttributeExpr{
				Type: expr.String,
				UserExamples: []*expr.ExampleExpr{{
					Summary:     "primary",
					Description: "Retained singleton description.",
					Meta:        meta,
					Value:       "retained singleton value",
				}},
			}
			prepared, err := representation.PrepareStandaloneValues(attribute, expr.NewRandom("singleton-component"), true)
			require.NoError(t, err)
			target := &MediaType{}

			initExamples(target, attribute, false, prepared)

			if !test.wantStructured {
				require.Equal(t, "retained singleton value", target.Example)
				require.Empty(t, target.Examples)
				return
			}
			require.Nil(t, target.Example)
			require.Contains(t, target.Examples, "primary")
			example := target.Examples["primary"].Value
			require.NotNil(t, example)
			require.Equal(t, "Authored singleton summary", example.Summary)
			require.Equal(t, "Retained singleton description.", example.Description)
			require.Equal(t, test.componentName, example.ComponentName)
			require.Equal(t, "retained singleton value", example.Value)
		})
	}
}

func TestExplicitNullExampleMarshalsAsPresentNull(t *testing.T) {
	attribute := &expr.AttributeExpr{
		Type:         expr.String,
		Nullable:     true,
		UserExamples: []*expr.ExampleExpr{{ExplicitNull: true}},
	}
	prepared, err := representation.PrepareStandaloneValues(attribute, expr.NewRandom("null"), true)
	require.NoError(t, err)
	target := &MediaType{}
	initExamples(target, attribute, false, prepared)

	encoded, err := json.Marshal(struct {
		Example any `json:"example,omitzero"`
	}{Example: target.Example})
	require.NoError(t, err)
	require.JSONEq(t, `{"example":null}`, string(encoded))
}

func TestInitExamplesCanonicalizesMultipleUnionExamples(t *testing.T) {
	union := &expr.Union{
		TypeKey:  "kind",
		ValueKey: "data",
		Values: []*expr.NamedAttributeExpr{
			{
				Name: "Single",
				Attribute: &expr.AttributeExpr{
					Type: &expr.Object{
						{Name: "name", Attribute: &expr.AttributeExpr{Type: expr.String}},
					},
					Meta: expr.MetaExpr{"oneof:type:tag": []string{"single"}},
				},
			},
			{
				Name: "Batch",
				Attribute: &expr.AttributeExpr{
					Type: &expr.Object{
						{Name: "items", Attribute: &expr.AttributeExpr{Type: &expr.Array{ElemType: &expr.AttributeExpr{Type: expr.String}}}},
					},
					Meta: expr.MetaExpr{"oneof:type:tag": []string{"batch"}},
				},
			},
		},
	}
	attr := &expr.AttributeExpr{
		Type: union,
		UserExamples: []*expr.ExampleExpr{
			{Summary: "single", Value: map[string]any{"name": "alice"}},
			{Summary: "batch", Value: map[string]any{"items": []any{"a", "b"}}},
		},
	}

	mt := &MediaType{}
	prepared, err := representation.PrepareStandaloneValues(attr, expr.NewRandom("union"), true)
	require.NoError(t, err)
	initExamples(mt, attr, false, prepared)

	if len(mt.Examples) != 2 {
		t.Fatalf("got %d examples, expected 2", len(mt.Examples))
	}
	single := mt.Examples["single"].Value.Value.(map[string]any)
	if single["kind"] != "single" {
		t.Errorf("got single example kind %#v, expected %q", single["kind"], "single")
	}
	batch := mt.Examples["batch"].Value.Value.(map[string]any)
	if batch["kind"] != "batch" {
		t.Errorf("got batch example kind %#v, expected %q", batch["kind"], "batch")
	}
	union.Values[0].Attribute.Meta["openapi:example"] = []string{"false"}
	hidden := &MediaType{}
	initExamples(hidden, attr, false, prepared)
	require.Nil(t, hidden.Examples)
	require.Nil(t, hidden.Example)
}

func TestSuppressExamplesOnAdditionalProperties(t *testing.T) {
	obj := &expr.Object{}
	attr := &expr.AttributeExpr{Type: obj, AdditionalAttributes: &expr.AttributeExpr{Type: expr.String}}
	require.False(t, ShouldSuppressExamples(attr, false))
	attr.AdditionalAttributes.Meta = expr.MetaExpr{"openapi:example": {"false"}}
	require.True(t, ShouldSuppressExamples(attr, false))
}
