package ir

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/CaliLuke/loom/expr"
)

func TestUntaggedBranchExampleMatchesStructuredContracts(t *testing.T) {
	t.Parallel()

	minLength, maxLength := 1, 2
	text := &expr.AttributeExpr{Type: expr.String}
	object := &expr.AttributeExpr{
		Type:       &expr.Object{{Name: "name", Attribute: text}},
		Validation: &expr.ValidationExpr{Required: []string{"name"}},
	}
	array := &expr.AttributeExpr{
		Type:       &expr.Array{ElemType: &expr.AttributeExpr{Type: expr.Int64}},
		Validation: &expr.ValidationExpr{MinLength: &minLength, MaxLength: &maxLength},
	}
	mapping := &expr.AttributeExpr{
		Type:       &expr.Map{KeyType: &expr.AttributeExpr{Type: expr.String}, ElemType: &expr.AttributeExpr{Type: expr.Boolean}},
		Validation: &expr.ValidationExpr{MinLength: &minLength, MaxLength: &maxLength},
	}
	tagged := &expr.AttributeExpr{Type: &expr.Union{
		TypeKey:  "kind",
		ValueKey: "data",
		Values: []*expr.NamedAttributeExpr{{
			Name:      "Text",
			Attribute: text,
		}},
	}}
	kind := func(value string) *expr.AttributeExpr {
		return &expr.AttributeExpr{
			Type: &expr.Object{{
				Name: "kind",
				Attribute: &expr.AttributeExpr{
					Type:       expr.String,
					Validation: &expr.ValidationExpr{Values: []any{value}},
				},
			}},
			Validation: &expr.ValidationExpr{Required: []string{"kind"}},
		}
	}
	untagged := &expr.AttributeExpr{Type: &expr.Union{
		Untagged: true,
		Values: []*expr.NamedAttributeExpr{
			{Name: "A", Attribute: kind("a")},
			{Name: "B", Attribute: kind("b")},
		},
	}}
	userType := &expr.UserTypeExpr{TypeName: "Text", AttributeExpr: text}

	tests := []struct {
		name  string
		attr  *expr.AttributeExpr
		value any
		want  bool
	}{
		{name: "nullable null", attr: &expr.AttributeExpr{Type: expr.String, Nullable: true}, value: nil, want: true},
		{name: "nonnullable null", attr: text, value: nil, want: false},
		{name: "user type", attr: &expr.AttributeExpr{Type: userType}, value: "value", want: true},
		{name: "object", attr: object, value: map[string]any{"name": "loom"}, want: true},
		{name: "object missing required", attr: object, value: map[string]any{}, want: false},
		{name: "array", attr: array, value: []any{int64(1), int64(2)}, want: true},
		{name: "array too short", attr: array, value: []any{}, want: false},
		{name: "array wrong container", attr: array, value: "value", want: false},
		{name: "array wrong element", attr: array, value: []any{"one"}, want: false},
		{name: "map", attr: mapping, value: map[string]any{"enabled": true}, want: true},
		{name: "map too long", attr: mapping, value: map[string]any{"a": true, "b": true, "c": true}, want: false},
		{name: "map wrong container", attr: mapping, value: []any{true}, want: false},
		{name: "map wrong element", attr: mapping, value: map[string]any{"enabled": "yes"}, want: false},
		{name: "tagged union", attr: tagged, value: map[string]any{"kind": "Text", "data": "loom"}, want: true},
		{name: "tagged union wrong container", attr: tagged, value: "loom", want: false},
		{name: "tagged union unknown branch", attr: tagged, value: map[string]any{"kind": "Missing", "data": "loom"}, want: false},
		{name: "untagged union", attr: untagged, value: map[string]any{"kind": "a"}, want: true},
		{name: "untagged union ambiguous", attr: &expr.AttributeExpr{Type: &expr.Union{Untagged: true, Values: []*expr.NamedAttributeExpr{{Name: "One", Attribute: object}, {Name: "Two", Attribute: object}}}}, value: map[string]any{"name": "loom"}, want: false},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, testCase.want, untaggedBranchExampleMatches(testCase.attr, testCase.value))
		})
	}
}

func TestValidationMatchesExactConstraints(t *testing.T) {
	t.Parallel()

	minLength, maxLength := 2, 4
	minimum, exclusiveMinimum := 1.0, 0.0
	maximum, exclusiveMaximum := 5.0, 6.0
	validation := &expr.ValidationExpr{
		Values:           []any{2, 3, 4, 5},
		Minimum:          boundForTest(minimum),
		ExclusiveMinimum: boundForTest(exclusiveMinimum),
		Maximum:          boundForTest(maximum),
		ExclusiveMaximum: boundForTest(exclusiveMaximum),
	}

	validationMatches := func(validation *expr.ValidationExpr, value any) bool {
		typ := expr.String
		if _, ok := value.(int64); ok {
			typ = expr.Int64
		}
		return untaggedBranchExampleMatches(&expr.AttributeExpr{Type: typ, Validation: validation}, value)
	}
	require.True(t, validationMatches(validation, int64(2)))
	require.False(t, validationMatches(validation, int64(1)))
	require.False(t, validationMatches(validation, int64(6)))
	require.True(t, validationMatches(&expr.ValidationExpr{Pattern: "^[a-z]+$", MinLength: &minLength, MaxLength: &maxLength}, "loom"))
	require.False(t, validationMatches(&expr.ValidationExpr{Pattern: "^[a-z]+$"}, "123"))
	require.True(t, validationMatches(&expr.ValidationExpr{PatternClauses: []string{"^a", "b$"}}, "ab"))
	require.False(t, validationMatches(&expr.ValidationExpr{PatternClauses: []string{"^a", "b$"}}, "xb"))
	require.True(t, validationMatches(&expr.ValidationExpr{FormatClauses: []expr.ValidationFormat{expr.FormatIP, expr.FormatIPv4}}, "192.0.2.1"))
	require.False(t, validationMatches(&expr.ValidationExpr{FormatClauses: []expr.ValidationFormat{expr.FormatEmail, expr.FormatHostname}}, "example.com"))
	require.False(t, validationMatches(&expr.ValidationExpr{MinLength: &minLength}, "x"))
	require.False(t, validationMatches(&expr.ValidationExpr{MaxLength: &maxLength}, "longer"))
}

func TestExactBinaryBoundArtifactProjection(t *testing.T) {
	for _, role := range []string{"example", "default", "enum"} {
		t.Run(role, func(t *testing.T) {
			attribute := &expr.AttributeExpr{Type: expr.Float64, Validation: &expr.ValidationExpr{Minimum: boundForTest(0.1)}}
			switch role {
			case "example":
				attribute.UserExamples = []*expr.ExampleExpr{{Value: 0.1}}
			case "default":
				attribute.DefaultValue = 0.1
			case "enum":
				attribute.Validation.Values = []any{0.1}
			}
			analyzer := NewAnalyzer(expr.NewRandom("binary-bound"), false)
			schema := analyzer.AnalyzeSchema(attribute)
			if role == "example" {
				require.NoError(t, analyzer.Err())
				require.Empty(t, schema.Example)
			} else {
				require.Error(t, analyzer.Err(), "required contract artifact must not be silently dropped")
			}
		})
	}
}
