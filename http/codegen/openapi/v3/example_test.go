package openapiv3

import (
	"testing"

	openapiir "github.com/CaliLuke/loom/http/codegen/openapi/internal/ir"

	"github.com/stretchr/testify/require"

	"github.com/CaliLuke/loom/expr"
)

func TestShouldSuppressOpenAPIExamplesHandlesRecursiveUserTypes(t *testing.T) {
	node := &expr.UserTypeExpr{
		TypeName:      "Node",
		AttributeExpr: &expr.AttributeExpr{Type: &expr.Object{}},
	}
	obj := node.AttributeExpr.Type.(*expr.Object)
	*obj = append(*obj, &expr.NamedAttributeExpr{
		Name:      "child",
		Attribute: &expr.AttributeExpr{Type: node},
	})

	attr := &expr.AttributeExpr{Type: node}
	require.False(t, openapiir.ShouldSuppressExamples(attr, false))
}

func TestSuppressedNestedExampleDoesNotReachParent(t *testing.T) {
	leaf := &expr.AttributeExpr{Type: expr.String}
	child := &expr.AttributeExpr{Type: &expr.Object{
		{Name: "hidden", Attribute: leaf},
		{Name: "other", Attribute: &expr.AttributeExpr{Type: expr.String}},
	}}
	root := &expr.AttributeExpr{
		Type:         &expr.Object{{Name: "child", Attribute: child}},
		UserExamples: []*expr.ExampleExpr{{Value: map[string]any{"child": map[string]any{"hidden": "private", "other": "public"}}}},
	}
	render := func() any { return newSchemafier(expr.NewRandom("nested")).schemafy(root).Example }
	require.NotNil(t, render())
	leaf.Meta = expr.MetaExpr{"openapi:example": {"false"}}
	require.Nil(t, render())
}
