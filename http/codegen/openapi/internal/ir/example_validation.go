package ir

import (
	"encoding/json/v2"

	"github.com/CaliLuke/loom/codegen/unionjson"
	"github.com/CaliLuke/loom/expr"
	loom "github.com/CaliLuke/loom/pkg"
)

func untaggedUnionExampleMatches(union *expr.Union, value any) bool {
	matches := 0
	for _, branch := range union.Values {
		if branch != nil && branch.Attribute != nil && untaggedBranchExampleMatches(branch.Attribute, value) {
			matches++
		}
	}
	return matches == 1
}

func untaggedBranchExampleMatches(branch *expr.AttributeExpr, value any) bool {
	plan, err := unionjson.Plan(branch, func(name string, attribute *expr.AttributeExpr) string {
		return expr.JSONFieldName(expr.ElementName(name), attribute)
	}, true, false)
	if err != nil {
		return false
	}
	wire, err := json.Marshal(normalizeOpenAPIExample(value), loom.JSONOptions(), json.Deterministic(true))
	if err != nil {
		return false
	}
	matched, err := plan.MatchJSONSchema(wire)
	return err == nil && matched
}
