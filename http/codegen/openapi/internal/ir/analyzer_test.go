package ir

import (
	"encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/CaliLuke/loom/expr"
)

func TestAnalyzerEmitsURIReferenceFormat(t *testing.T) {
	t.Parallel()

	schema := NewAnalyzer(expr.NewRandom("uri-reference"), false).AnalyzeSchema(&expr.AttributeExpr{
		Type:       expr.String,
		Validation: &expr.ValidationExpr{Format: expr.FormatURIReference},
	})

	require.Equal(t, "string", schema.Type)
	require.Equal(t, "uri-reference", schema.Format)
}

func TestAnalyzerConjoinsExplicitStringClauses(t *testing.T) {
	t.Parallel()

	schema := NewAnalyzer(expr.NewRandom("clauses"), false).AnalyzeSchema(&expr.AttributeExpr{
		Type: expr.String,
		Validation: &expr.ValidationExpr{
			PatternClauses: []string{"b$", "^a", "b$"},
			FormatClauses:  []expr.ValidationFormat{expr.FormatIPv4, expr.FormatIP, expr.FormatIPv4},
		},
	})
	require.Equal(t, "b$", schema.Pattern)
	require.Equal(t, string(expr.FormatIPv4), schema.Format)
	require.Equal(t, []*Schema{{Pattern: "^a"}, {Format: string(expr.FormatIP)}}, schema.AllOf)
}

func TestAnalyzerConjoinsEnumClausesIncludingEmptyDomain(t *testing.T) {
	t.Parallel()

	schema := NewAnalyzer(expr.NewRandom("enum-clauses"), false).AnalyzeSchema(&expr.AttributeExpr{
		Type:       expr.Int,
		Validation: &expr.ValidationExpr{EnumClauses: [][]any{{1, 2}, {2, 3}}},
	})
	require.Equal(t, []any{openAPIJSONNumber("1"), openAPIJSONNumber("2")}, schema.Enum)
	require.Equal(t, []*Schema{{Enum: []any{openAPIJSONNumber("2"), openAPIJSONNumber("3")}}}, schema.AllOf)

	empty := NewAnalyzer(expr.NewRandom("empty-enum-clause"), false).AnalyzeSchema(&expr.AttributeExpr{
		Type:       expr.Int,
		Validation: &expr.ValidationExpr{EnumClauses: [][]any{{}}},
	})
	require.Equal(t, &Schema{}, empty.Not)
}

func TestAnalyzerKeepsExplicitTypenamesDistinct(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer(expr.NewRandom("ir"), false)
	first := &expr.AttributeExpr{
		Meta: expr.MetaExpr{"openapi:typename": []string{"FooPayload"}},
		Type: &expr.UserTypeExpr{
			AttributeExpr: &expr.AttributeExpr{
				Type: &expr.Object{{Name: "value", Attribute: &expr.AttributeExpr{Type: expr.String}}},
			},
			TypeName: "Payload",
		},
	}
	second := &expr.AttributeExpr{
		Meta: expr.MetaExpr{"openapi:typename": []string{"BarPayload"}},
		Type: &expr.UserTypeExpr{
			AttributeExpr: &expr.AttributeExpr{
				Type: &expr.Object{{Name: "value", Attribute: &expr.AttributeExpr{Type: expr.String}}},
			},
			TypeName: "Payload",
		},
	}

	firstSchema := analyzer.AnalyzeSchema(first)
	secondSchema := analyzer.AnalyzeSchema(second)

	require.Equal(t, "#/components/schemas/FooPayload", firstSchema.Ref)
	require.Equal(t, "#/components/schemas/BarPayload", secondSchema.Ref)
}

func TestAnalyzerPreservesCanonicalAnyAliasAsComponent(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer(expr.NewRandom("ir"), false)
	anything := &expr.UserTypeExpr{
		TypeName: "Anything",
		AttributeExpr: &expr.AttributeExpr{
			Type: expr.Any,
			Meta: expr.MetaExpr{
				"openapi:typename:canonical": []string{"true"},
			},
		},
	}

	schema := analyzer.AnalyzeSchema(&expr.AttributeExpr{Type: anything})

	require.Equal(t, "#/components/schemas/Anything", schema.Ref)
	component, ok := analyzer.Components()["Anything"]
	require.True(t, ok)
	require.NotNil(t, component)
	require.Empty(t, component.Type)
}

func TestAnalyzerUsesJSONWireNamesForObjectContracts(t *testing.T) {
	t.Parallel()

	renamed := &expr.AttributeExpr{Type: expr.String, Meta: expr.MetaExpr{"struct:tag:json": {"wire_name", "omitempty"}}}
	ignored := &expr.AttributeExpr{Type: expr.String, Meta: expr.MetaExpr{"struct:tag:json": {"-"}}}
	suppressed := &expr.AttributeExpr{Type: expr.String, Meta: expr.MetaExpr{"openapi:generate": {"false"}}}
	attribute := &expr.AttributeExpr{
		Type: &expr.Object{
			{Name: "design_name", Attribute: renamed},
			{Name: "ignored", Attribute: ignored},
			{Name: "suppressed", Attribute: suppressed},
		},
		DefaultValue: map[string]any{"design_name": "default", "ignored": "secret", "suppressed": "secret"},
		UserExamples: []*expr.ExampleExpr{{Value: map[string]any{
			"design_name": "example", "ignored": "secret", "suppressed": "secret",
		}}},
		Validation: &expr.ValidationExpr{
			Required: []string{"design_name", "ignored", "suppressed"},
			Values: []any{
				map[string]any{"design_name": "enum", "ignored": "secret", "suppressed": "secret"},
				map[string]any{"design_name": "default", "ignored": "secret", "suppressed": "secret"},
			},
		},
	}
	analyzer := NewAnalyzer(expr.NewRandom("wire-names"), false, WithExampleValue(OpenAPIExampleValue))
	schema := analyzer.AnalyzeSchema(attribute)

	require.Contains(t, schema.Properties, "wire_name")
	require.NotContains(t, schema.Properties, "design_name")
	require.NotContains(t, schema.Properties, "ignored")
	require.NotContains(t, schema.Properties, "suppressed")
	require.Equal(t, []string{"wire_name"}, schema.Required)
	require.Equal(t, map[string]any{"wire_name": "default"}, schema.DefaultValue)
	require.Equal(t, map[string]any{"wire_name": "example"}, schema.Example)
	require.Equal(t, []any{
		map[string]any{"wire_name": "enum"},
		map[string]any{"wire_name": "default"},
	}, schema.Enum)
}

func TestAnalyzerNullableCanonicalAliasReferencesUnderlyingComponent(t *testing.T) {
	t.Parallel()

	widget := &expr.UserTypeExpr{
		TypeName: "Widget",
		AttributeExpr: &expr.AttributeExpr{
			Type: &expr.Object{{Name: "name", Attribute: &expr.AttributeExpr{Type: expr.String}}},
			Meta: expr.MetaExpr{"openapi:typename:canonical": []string{"true"}},
		},
	}
	nullableWidget := &expr.UserTypeExpr{
		TypeName: "NullableWidget",
		AttributeExpr: &expr.AttributeExpr{
			Type:     widget,
			Nullable: true,
			Meta:     expr.MetaExpr{"openapi:typename:canonical": []string{"true"}},
		},
	}
	analyzer := NewAnalyzer(expr.NewRandom("nullable-alias"), false)

	schema := analyzer.AnalyzeSchema(&expr.AttributeExpr{Type: nullableWidget})

	require.Equal(t, "#/components/schemas/NullableWidget", schema.Ref)
	component := analyzer.Components()["NullableWidget"]
	require.NotNil(t, component)
	require.Len(t, component.AnyOf, 2)
	require.Equal(t, "#/components/schemas/Widget", component.AnyOf[0].Ref)
	require.Equal(t, "null", component.AnyOf[1].Type)
}

func TestAnalyzerPreservesCanonicalNestedAliasConstraints(t *testing.T) {
	t.Parallel()

	inner := &expr.UserTypeExpr{
		TypeName:      "Inner",
		UID:           "inner",
		AttributeExpr: &expr.AttributeExpr{Type: expr.String},
	}
	maximum := 5
	outer := &expr.UserTypeExpr{
		TypeName: "Outer",
		UID:      "outer",
		AttributeExpr: &expr.AttributeExpr{
			Type:       inner,
			Meta:       expr.MetaExpr{"openapi:typename:canonical": {"true"}},
			Validation: &expr.ValidationExpr{MaxLength: &maximum},
		},
	}
	analyzer := NewAnalyzer(expr.NewRandom("canonical-nested-alias"), false)

	schema := analyzer.AnalyzeSchema(&expr.AttributeExpr{Type: outer})

	require.Equal(t, "#/components/schemas/Outer", schema.Ref)
	component := analyzer.Components()["Outer"]
	require.NotNil(t, component)
	require.Equal(t, &maximum, component.MaxLength)
	require.Len(t, component.AllOf, 1)
	require.Equal(t, "string", component.AllOf[0].Type)
}

func TestAnalyzerRejectsCanonicalNestedAliasConstraintCollision(t *testing.T) {
	t.Parallel()

	inner := &expr.UserTypeExpr{
		TypeName:      "Inner",
		UID:           "inner",
		AttributeExpr: &expr.AttributeExpr{Type: expr.String},
	}
	alias := func(uid string, maximum int) *expr.UserTypeExpr {
		return &expr.UserTypeExpr{
			TypeName: "Outer",
			UID:      uid,
			AttributeExpr: &expr.AttributeExpr{
				Type:       inner,
				Meta:       expr.MetaExpr{"openapi:typename:canonical": {"true"}},
				Validation: &expr.ValidationExpr{MaxLength: &maximum},
			},
		}
	}
	analyzer := NewAnalyzer(expr.NewRandom("canonical-nested-alias-collision"), false)
	analyzer.AnalyzeSchema(&expr.AttributeExpr{Type: alias("first", 5)})

	require.PanicsWithValue(t,
		"openapi: explicit component name \"Outer\" is claimed by multiple different schemas; use distinct Meta(\"openapi:typename\", ...) values",
		func() {
			analyzer.AnalyzeSchema(&expr.AttributeExpr{Type: alias("second", 6)})
		},
	)
}

func TestAnalyzerPreservesNamedAliasConstraintOverlay(t *testing.T) {
	minimum := float64(0)
	maximum := float64(1)
	status := &expr.UserTypeExpr{
		TypeName: "Status",
		AttributeExpr: &expr.AttributeExpr{
			Type: expr.Int,
			Meta: expr.MetaExpr{
				"openapi:typename:canonical": []string{"true"},
			},
			Validation: &expr.ValidationExpr{Values: []any{0, 1}},
		},
	}
	analyzer := NewAnalyzer(expr.NewRandom("ir"), false)

	schema := analyzer.AnalyzeSchema(&expr.AttributeExpr{
		Type:         status,
		DefaultValue: 1,
		Meta: expr.MetaExpr{
			"openapi:allOf:reference": []string{"true"},
		},
		Validation: &expr.ValidationExpr{
			Minimum: boundForTest(minimum),
			Maximum: boundForTest(maximum),
		},
	})

	require.Len(t, schema.AllOf, 1)
	require.Equal(t, "#/components/schemas/Status", schema.AllOf[0].Ref)
	require.Equal(t, boundForTest(minimum), schema.Minimum)
	require.Equal(t, boundForTest(maximum), schema.Maximum)
	require.Equal(t, openAPIJSONNumber("1"), schema.DefaultValue)
	require.Equal(t, []any{openAPIJSONNumber("0"), openAPIJSONNumber("1")}, analyzer.Components()["Status"].Enum)
}

func TestAnalyzerKeepsUserTypeOccurrenceMetadataOutsideSharedComponent(t *testing.T) {
	t.Parallel()

	userType := &expr.UserTypeExpr{
		TypeName: "Shared",
		AttributeExpr: &expr.AttributeExpr{Type: &expr.Object{
			{Name: "value", Attribute: &expr.AttributeExpr{Type: expr.String}},
		}},
	}
	first := &expr.AttributeExpr{Type: userType, Description: "first", DefaultValue: map[string]any{"value": "one"}}
	second := &expr.AttributeExpr{Type: userType, Description: "second", DefaultValue: map[string]any{"value": "two"}}
	analyzer := NewAnalyzer(expr.NewRandom("occurrence-overlays"), false)

	firstSchema := analyzer.AnalyzeSchema(first)
	secondSchema := analyzer.AnalyzeSchema(second)

	require.NotEmpty(t, firstSchema.Ref)
	require.Equal(t, firstSchema.Ref, secondSchema.Ref)
	require.Equal(t, "first", firstSchema.Description)
	require.Equal(t, "second", secondSchema.Description)
	require.Equal(t, map[string]any{"value": "one"}, firstSchema.DefaultValue)
	require.Equal(t, map[string]any{"value": "two"}, secondSchema.DefaultValue)
}

func TestAnalyzerKeepsNamedAnyNullExampleOnOccurrence(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer(expr.NewRandom("ir"), false, WithExampleValue(OpenAPIExampleValue))
	anything := &expr.UserTypeExpr{
		TypeName: "Anything",
		AttributeExpr: &expr.AttributeExpr{
			Type: expr.Any,
			Meta: expr.MetaExpr{
				"openapi:typename:canonical": []string{"true"},
			},
		},
	}
	analyzer.AnalyzeSchema(&expr.AttributeExpr{Type: anything})
	schema := analyzer.AnalyzeSchema(&expr.AttributeExpr{
		Type:         anything,
		UserExamples: []*expr.ExampleExpr{{ExplicitNull: true}},
	})

	require.Equal(t, "#/components/schemas/Anything", schema.Ref)
	require.IsType(t, NullExample{}, schema.Example)
	_, componentHasNullExample := analyzer.Components()["Anything"].Example.(NullExample)
	require.False(t, componentHasNullExample)
}

func TestAnalyzerRejectsCanonicalNameCollisionWithMatchingTypeID(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer(expr.NewRandom("ir"), false)
	first := &expr.UserTypeExpr{
		TypeName: "Bar",
		UID:      "Bar",
		AttributeExpr: &expr.AttributeExpr{Type: expr.String, Meta: expr.MetaExpr{
			"openapi:typename":           []string{"Foo"},
			"openapi:typename:canonical": []string{"true"},
		}},
	}
	second := &expr.UserTypeExpr{
		TypeName: "Foo",
		UID:      "Foo",
		AttributeExpr: &expr.AttributeExpr{Type: expr.Int, Meta: expr.MetaExpr{
			"openapi:typename:canonical": []string{"true"},
		}},
	}
	analyzer.AnalyzeSchema(&expr.AttributeExpr{Type: first})
	require.PanicsWithValue(t,
		`openapi: explicit component name "Foo" is claimed by multiple different schemas; use distinct Meta("openapi:typename", ...) values`,
		func() { analyzer.AnalyzeSchema(&expr.AttributeExpr{Type: second}) },
	)
}

func TestAnalyzerUsesArrayLengthKeywordsForNamedArrayOccurrence(t *testing.T) {
	t.Parallel()

	minimum := 2
	names := &expr.UserTypeExpr{
		TypeName: "Names",
		UID:      "Names",
		AttributeExpr: &expr.AttributeExpr{
			Type: &expr.Array{ElemType: &expr.AttributeExpr{Type: expr.String}},
		},
	}
	schema := NewAnalyzer(expr.NewRandom("ir"), false).AnalyzeSchema(&expr.AttributeExpr{
		Type: names,
		Validation: &expr.ValidationExpr{
			MinLength: &minimum,
		},
	})

	require.NotEmpty(t, schema.Ref)
	require.Equal(t, &minimum, schema.MinItems)
	require.Nil(t, schema.MinLength)
}

func TestAnalyzerProjectsMapLengthAsPropertyCardinality(t *testing.T) {
	t.Parallel()

	minimum, maximum := 2, 7
	mapType := func() *expr.Map {
		return &expr.Map{
			KeyType:  &expr.AttributeExpr{Type: expr.String},
			ElemType: &expr.AttributeExpr{Type: expr.String},
		}
	}
	for _, tc := range []struct {
		name string
		attr *expr.AttributeExpr
	}{
		{
			name: "inline map",
			attr: &expr.AttributeExpr{
				Type: mapType(),
				Validation: &expr.ValidationExpr{
					MinLength: &minimum,
					MaxLength: &maximum,
				},
			},
		},
		{
			name: "named map alias",
			attr: &expr.AttributeExpr{Type: &expr.UserTypeExpr{
				TypeName: "NamedMap",
				UID:      "NamedMap",
				AttributeExpr: &expr.AttributeExpr{
					Type: mapType(),
					Meta: expr.MetaExpr{"openapi:typename:canonical": {"true"}},
					Validation: &expr.ValidationExpr{
						MinLength: &minimum,
						MaxLength: &maximum,
					},
				},
			}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			analyzer := NewAnalyzer(expr.NewRandom("map-cardinality"), false)
			schema := analyzer.AnalyzeSchema(tc.attr)
			if schema.Ref != "" {
				schema = analyzer.Components()["NamedMap"]
			}
			require.Equal(t, &minimum, schema.MinProperties)
			require.Equal(t, &maximum, schema.MaxProperties)
			require.Nil(t, schema.MinLength)
			require.Nil(t, schema.MaxLength)

			rendered := RenderSchema(schema)
			require.Equal(t, &minimum, rendered.MinProperties)
			require.Equal(t, &maximum, rendered.MaxProperties)
			raw, err := json.Marshal(rendered)
			require.NoError(t, err)
			var document map[string]any
			require.NoError(t, json.Unmarshal(raw, &document))
			require.Equal(t, float64(2), document["minProperties"])
			require.Equal(t, float64(7), document["maxProperties"])
			require.NotContains(t, document, "minLength")
			require.NotContains(t, document, "maxLength")
		})
	}
}

func TestAnalyzerOccurrenceOverlayPreservesCanonicalName(t *testing.T) {
	t.Parallel()

	base := &expr.UserTypeExpr{
		TypeName: "Base",
		UID:      "Base",
		AttributeExpr: &expr.AttributeExpr{
			Type: &expr.Object{{Name: "value", Attribute: &expr.AttributeExpr{Type: expr.String}}},
		},
	}
	schema := NewAnalyzer(expr.NewRandom("ir"), false).AnalyzeSchema(&expr.AttributeExpr{
		Type:        base,
		Description: "Occurrence",
		Meta: expr.MetaExpr{
			"openapi:typename":           []string{"Renamed"},
			"openapi:typename:canonical": []string{"true"},
		},
	})

	require.Equal(t, "#/components/schemas/Renamed", schema.Ref)
	require.Equal(t, "Occurrence", schema.Description)
}

func TestAnalyzerOccurrenceOverlayRetainsInlineAliasSchema(t *testing.T) {
	t.Parallel()

	maximum := 4
	label := &expr.UserTypeExpr{
		TypeName:      "Label",
		UID:           "Label",
		AttributeExpr: &expr.AttributeExpr{Type: expr.String},
	}
	schema := NewAnalyzer(expr.NewRandom("ir"), false).AnalyzeSchema(&expr.AttributeExpr{
		Type:       label,
		Validation: &expr.ValidationExpr{MaxLength: &maximum},
	})
	require.Len(t, schema.AllOf, 1)
	require.Equal(t, "string", schema.AllOf[0].Type)
	require.Equal(t, &maximum, schema.MaxLength)
}

func TestAnalyzerOccurrenceOverlayComposesInlineAliasConstraints(t *testing.T) {
	t.Parallel()

	baseMinimum := float64(10)
	occurrenceMinimum := float64(5)
	bounded := &expr.UserTypeExpr{
		TypeName: "Bounded",
		UID:      "Bounded",
		AttributeExpr: &expr.AttributeExpr{
			Type:       expr.Int,
			Validation: &expr.ValidationExpr{Minimum: boundForTest(baseMinimum)},
		},
	}
	schema := NewAnalyzer(expr.NewRandom("ir"), false).AnalyzeSchema(&expr.AttributeExpr{
		Type:       bounded,
		Validation: &expr.ValidationExpr{Minimum: boundForTest(occurrenceMinimum)},
	})

	require.Len(t, schema.AllOf, 1)
	require.Equal(t, boundForTest(baseMinimum), schema.AllOf[0].Minimum)
	require.Equal(t, boundForTest(occurrenceMinimum), schema.Minimum)
}

func TestAnalyzerPreservesCanonicalNamesThatShareAGoIdentifier(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer(expr.NewRandom("ir"), false)
	canonical := func(typeName, componentName string, primitive expr.Primitive) *expr.AttributeExpr {
		return &expr.AttributeExpr{
			Type: &expr.UserTypeExpr{
				TypeName: typeName,
				AttributeExpr: &expr.AttributeExpr{
					Type: primitive,
					Meta: expr.MetaExpr{
						"openapi:typename":           []string{componentName},
						"openapi:typename:canonical": []string{"true"},
					},
				},
			},
		}
	}

	dash := analyzer.AnalyzeSchema(canonical("FooBarDash", "foo-bar", expr.String))
	underscore := analyzer.AnalyzeSchema(canonical("FooBarUnderscore", "foo_bar", expr.Int))

	require.Equal(t, "#/components/schemas/foo-bar", dash.Ref)
	require.Equal(t, "#/components/schemas/foo_bar", underscore.Ref)
	require.Contains(t, analyzer.Components(), "foo-bar")
	require.Contains(t, analyzer.Components(), "foo_bar")
}

func TestAnalyzerDeduplicatesRenamedSchemasWithTheSameExplicitTypename(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer(expr.NewRandom("ir"), false)
	full := &expr.AttributeExpr{
		Meta: expr.MetaExpr{"openapi:typename": []string{"ExceptionResponse"}},
		Type: &expr.UserTypeExpr{
			AttributeExpr: &expr.AttributeExpr{
				Type: &expr.Object{
					{Name: "loomError", Attribute: &expr.AttributeExpr{Type: expr.String}},
					{Name: "message", Attribute: &expr.AttributeExpr{Type: expr.String}},
				},
			},
			TypeName: "ExceptionResponse",
		},
	}
	projected := func() *expr.AttributeExpr {
		return &expr.AttributeExpr{
			Meta: expr.MetaExpr{"openapi:typename": []string{"ExceptionResponse"}},
			Type: &expr.UserTypeExpr{
				AttributeExpr: &expr.AttributeExpr{
					Type: &expr.Object{
						{Name: "message", Attribute: &expr.AttributeExpr{Type: expr.String}},
					},
				},
				TypeName: "ExceptionResponseBody",
			},
		}
	}

	fullSchema := analyzer.AnalyzeSchema(full)
	firstProjected := analyzer.AnalyzeSchema(projected())
	secondProjected := analyzer.AnalyzeSchema(projected())

	require.Equal(t, "#/components/schemas/ExceptionResponse", fullSchema.Ref)
	require.NotEqual(t, fullSchema.Ref, firstProjected.Ref)
	require.Equal(t, firstProjected.Ref, secondProjected.Ref)
	require.Len(t, analyzer.Components(), 2)
}

func TestAnalyzerDeduplicatesUnionEnvelopeSchemas(t *testing.T) {
	t.Parallel()

	alpha := &expr.NamedAttributeExpr{
		Name: "Alpha",
		Attribute: &expr.AttributeExpr{
			Type: &expr.Object{{Name: "alpha", Attribute: &expr.AttributeExpr{Type: expr.String}}},
		},
	}
	beta := &expr.NamedAttributeExpr{
		Name: "Beta",
		Attribute: &expr.AttributeExpr{
			Type: &expr.Object{{Name: "beta", Attribute: &expr.AttributeExpr{Type: expr.String}}},
		},
	}
	union := &expr.Union{TypeName: "Selection", Values: []*expr.NamedAttributeExpr{alpha, beta}}
	analyzer := NewAnalyzer(expr.NewRandom("ir"), false)

	first := analyzer.AnalyzeSchema(&expr.AttributeExpr{Type: union})
	second := analyzer.AnalyzeSchema(&expr.AttributeExpr{Type: union})

	require.Equal(t, first.Discriminator.Mapping, second.Discriminator.Mapping)
	require.Len(t, analyzer.Components(), 2)
}

func TestAnalyzerUsesReadableSyntheticUnionEnvelopeNamesAndDescriptions(t *testing.T) {
	t.Parallel()

	created := &expr.NamedAttributeExpr{
		Name: "edge.created",
		Attribute: &expr.AttributeExpr{
			Type: &expr.Object{{Name: "payload", Attribute: &expr.AttributeExpr{Type: expr.String}}},
		},
	}
	updated := &expr.NamedAttributeExpr{
		Name: "persona_story.links.updated",
		Attribute: &expr.AttributeExpr{
			Type: &expr.Object{{Name: "payload", Attribute: &expr.AttributeExpr{Type: expr.String}}},
		},
	}
	union := &expr.Union{
		TypeName: "Event",
		TypeKey:  "type",
		ValueKey: "payload",
		Values:   []*expr.NamedAttributeExpr{created, updated},
	}
	analyzer := NewAnalyzer(expr.NewRandom("ir"), false)

	schema := analyzer.AnalyzeSchema(&expr.AttributeExpr{Type: union})

	require.Equal(t, "#/components/schemas/EventEdgeCreatedEnvelope", schema.Discriminator.Mapping["edge.created"])
	require.Equal(t, "#/components/schemas/EventPersonaStoryLinksUpdatedEnvelope", schema.Discriminator.Mapping["persona_story.links.updated"])

	components := analyzer.Components()
	require.Contains(t, components, "EventEdgeCreatedEnvelope")
	require.Contains(t, components, "EventPersonaStoryLinksUpdatedEnvelope")
	require.Equal(t, `Synthetic wrapper for union variant "edge.created".`, components["EventEdgeCreatedEnvelope"].Description)
	require.Equal(t, `Synthetic wrapper for union variant "persona_story.links.updated".`, components["EventPersonaStoryLinksUpdatedEnvelope"].Description)
}

func TestAnalyzerUsesExplicitSyntheticUnionEnvelopeOverrides(t *testing.T) {
	t.Parallel()

	created := &expr.NamedAttributeExpr{
		Name: "edge.created",
		Attribute: &expr.AttributeExpr{
			Meta: expr.MetaExpr{
				"openapi:component:unionEnvelope":   []string{"RealtimeEdgeCreated"},
				"openapi:description:unionEnvelope": []string{"Realtime event envelope for edge creation."},
			},
			Type: &expr.Object{{Name: "payload", Attribute: &expr.AttributeExpr{Type: expr.String}}},
		},
	}
	union := &expr.Union{
		TypeName: "Event",
		TypeKey:  "type",
		ValueKey: "payload",
		Values:   []*expr.NamedAttributeExpr{created},
	}
	analyzer := NewAnalyzer(expr.NewRandom("ir"), false)

	schema := analyzer.AnalyzeSchema(&expr.AttributeExpr{Type: union})

	require.Equal(t, "#/components/schemas/RealtimeEdgeCreated", schema.Discriminator.Mapping["edge.created"])
	components := analyzer.Components()
	require.Contains(t, components, "RealtimeEdgeCreated")
	require.Equal(t, "Realtime event envelope for edge creation.", components["RealtimeEdgeCreated"].Description)
}

func TestAnalyzerClaimExplicitNamePanicsOnConflict(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer(expr.NewRandom("ir"), false)
	analyzer.schemaFingerprints["AuthSessionResponseBody"] = "first"

	require.PanicsWithValue(t,
		"openapi: explicit component name \"AuthSessionResponseBody\" is claimed by multiple different schemas; use distinct Meta(\"openapi:typename\", ...) values",
		func() {
			analyzer.ClaimExplicitName("AuthSessionResponseBody", "second")
		},
	)
}

func TestAnalyzerSeparatesNullableNamedSchemas(t *testing.T) {
	t.Parallel()

	shape := func() *expr.Object {
		return &expr.Object{
			{Name: "value", Attribute: &expr.AttributeExpr{Type: expr.String}},
		}
	}
	plain := &expr.UserTypeExpr{
		TypeName:      "Plain",
		UID:           "plain",
		AttributeExpr: &expr.AttributeExpr{Type: shape()},
	}
	nullable := &expr.UserTypeExpr{
		TypeName:      "Nullable",
		UID:           "nullable",
		AttributeExpr: &expr.AttributeExpr{Type: shape(), Nullable: true},
	}
	analyzer := NewAnalyzer(expr.NewRandom("ir"), false)

	plainSchema := analyzer.AnalyzeSchema(&expr.AttributeExpr{Type: plain})
	nullableSchema := analyzer.AnalyzeSchema(&expr.AttributeExpr{Type: nullable})

	require.NotEqual(t, plainSchema.Ref, nullableSchema.Ref)
	require.Len(t, analyzer.Components(), 2)
}

func TestAnalyzerReusesNamedComponentAcrossNullableOccurrences(t *testing.T) {
	t.Parallel()

	for _, nullableFirst := range []bool{false, true} {
		analyzer := NewAnalyzer(expr.NewRandom("ir"), false)
		shared := &expr.UserTypeExpr{
			TypeName: "Shared",
			UID:      "shared",
			AttributeExpr: &expr.AttributeExpr{Type: &expr.Object{
				{Name: "value", Attribute: &expr.AttributeExpr{Type: expr.String}},
			}},
		}
		plainAttribute := &expr.AttributeExpr{Type: shared}
		nullableAttribute := &expr.AttributeExpr{Type: shared, Nullable: true}
		var plainSchema, nullableSchema *Schema
		if nullableFirst {
			nullableSchema = analyzer.AnalyzeSchema(nullableAttribute)
			plainSchema = analyzer.AnalyzeSchema(plainAttribute)
		} else {
			plainSchema = analyzer.AnalyzeSchema(plainAttribute)
			nullableSchema = analyzer.AnalyzeSchema(nullableAttribute)
		}

		require.Len(t, analyzer.Components(), 1)
		require.Len(t, nullableSchema.AnyOf, 2)
		require.Equal(t, plainSchema.Ref, nullableSchema.AnyOf[0].Ref)
	}
}
func TestAnalyzerRejectsProjectedCanonicalNameCollision(t *testing.T) {
	t.Parallel()

	field := func(name string) *expr.NamedAttributeExpr {
		return &expr.NamedAttributeExpr{Name: name, Attribute: &expr.AttributeExpr{Type: expr.String}}
	}
	result := &expr.ResultTypeExpr{
		Identifier: "application/vnd.record",
		UserTypeExpr: &expr.UserTypeExpr{
			TypeName:      "Record",
			UID:           "record",
			AttributeExpr: &expr.AttributeExpr{Type: &expr.Object{field("a"), field("b")}},
		},
		Views: []*expr.ViewExpr{
			{Name: "only-a", AttributeExpr: &expr.AttributeExpr{Type: &expr.Object{field("a")}}},
			{Name: "only-b", AttributeExpr: &expr.AttributeExpr{Type: &expr.Object{field("b")}}},
		},
	}
	for _, view := range result.Views {
		view.Parent = result
	}
	analyzer := NewAnalyzer(expr.NewRandom("ir"), false)
	viewAttribute := func(view string) *expr.AttributeExpr {
		return &expr.AttributeExpr{
			Type: result,
			Meta: expr.MetaExpr{
				expr.ViewMetaKey:             []string{view},
				"openapi:typename":           []string{"SharedView"},
				"openapi:typename:canonical": []string{"true"},
			},
		}
	}

	first := analyzer.AnalyzeSchema(viewAttribute("only-a"))
	require.Equal(t, "#/components/schemas/SharedView", first.Ref)
	require.PanicsWithValue(t,
		"openapi: explicit component name \"SharedView\" is claimed by multiple different schemas; use distinct Meta(\"openapi:typename\", ...) values",
		func() { analyzer.AnalyzeSchema(viewAttribute("only-b")) },
	)
}
func TestAnalyzerAppliesSchemaOpenAPIMetadata(t *testing.T) {
	t.Parallel()

	schema := NewAnalyzer(expr.NewRandom("ir"), false).AnalyzeSchema(&expr.AttributeExpr{
		Type: expr.String,
		Meta: expr.MetaExpr{
			"openapi:readOnly":        []string{"true"},
			"openapi:writeOnly":       []string{"true"},
			"openapi:deprecated":      []string{"true"},
			"openapi:contentEncoding": []string{"base64"},
			"openapi:contentMediaType": []string{
				"application/json",
			},
		},
	})

	require.True(t, schema.ReadOnly)
	require.True(t, schema.WriteOnly)
	require.True(t, schema.Deprecated)
	require.Equal(t, "base64", schema.ContentEncoding)
	require.Equal(t, "application/json", schema.ContentMediaType)
}

func TestAnalyzerPreservesSchemaTitleAcrossNullability(t *testing.T) {
	t.Parallel()

	schema := NewAnalyzer(expr.NewRandom("ir"), false).AnalyzeSchema(&expr.AttributeExpr{
		Type:     expr.String,
		Title:    "Display Name",
		Nullable: true,
	})

	require.Equal(t, "Display Name", schema.Title)
	require.Len(t, schema.AnyOf, 2)
	require.Empty(t, schema.AnyOf[0].Title)
	require.Equal(t, "Display Name", RenderSchema(schema).Title)
}

func TestAnalyzerHonorsExplicitEmptySchemaFormat(t *testing.T) {
	t.Parallel()

	schema := NewAnalyzer(expr.NewRandom("ir"), false).AnalyzeSchema(&expr.AttributeExpr{
		Type: expr.Int,
		Meta: expr.MetaExpr{"openapi:format": []string{""}},
	})

	require.Empty(t, schema.Format)
}

func TestAttributeForSchemaUsagePrunesRequestAndResponseFields(t *testing.T) {
	t.Parallel()

	attr := &expr.AttributeExpr{
		Type: &expr.UserTypeExpr{
			TypeName: "SessionBody",
			UID:      "session-body",
			AttributeExpr: &expr.AttributeExpr{
				Type: &expr.Object{
					{Name: "id", Attribute: &expr.AttributeExpr{Type: expr.String}},
					{Name: "server_only", Attribute: &expr.AttributeExpr{
						Type: expr.String,
						Meta: expr.MetaExpr{"openapi:readOnly": []string{"true"}},
					}},
					{Name: "secret", Attribute: &expr.AttributeExpr{
						Type: expr.String,
						Meta: expr.MetaExpr{"openapi:writeOnly": []string{"true"}},
					}},
				},
				Validation: &expr.ValidationExpr{Required: []string{"id", "server_only", "secret"}},
			},
		},
	}

	requestAttr := attributeForSchemaUsage(attr, schemaUsageRequest)
	responseAttr := attributeForSchemaUsage(attr, schemaUsageResponse)

	requestType, ok := requestAttr.Type.(*expr.UserTypeExpr)
	require.True(t, ok)
	responseType, ok := responseAttr.Type.(*expr.UserTypeExpr)
	require.True(t, ok)

	requestObject := expr.AsObject(requestType.Attribute().Type)
	responseObject := expr.AsObject(responseType.Attribute().Type)
	require.NotNil(t, requestObject)
	require.NotNil(t, responseObject)

	require.Nil(t, requestObject.Attribute("server_only"))
	require.NotNil(t, requestObject.Attribute("secret"))
	require.Equal(t, []string{"id", "secret"}, requestType.Attribute().Validation.Required)
	require.Equal(t, "SessionBodyRequest", requestType.TypeName)
	require.Equal(t, "session-body#Request", requestType.UID)

	require.NotNil(t, responseObject.Attribute("server_only"))
	require.Nil(t, responseObject.Attribute("secret"))
	require.Equal(t, []string{"id", "server_only"}, responseType.Attribute().Validation.Required)
	require.Equal(t, "SessionBodyResponse", responseType.TypeName)
	require.Equal(t, "session-body#Response", responseType.UID)
}

func TestAttributeForSchemaUsagePreservesCanonicalSchema(t *testing.T) {
	t.Parallel()

	attr := &expr.AttributeExpr{
		Type: &expr.UserTypeExpr{
			TypeName: "Pet",
			AttributeExpr: &expr.AttributeExpr{
				Type: &expr.Object{
					{Name: "id", Attribute: &expr.AttributeExpr{
						Type: expr.String,
						Meta: expr.MetaExpr{"openapi:readOnly": []string{"true"}},
					}},
					{Name: "secret", Attribute: &expr.AttributeExpr{
						Type: expr.String,
						Meta: expr.MetaExpr{"openapi:writeOnly": []string{"true"}},
					}},
				},
				Meta: expr.MetaExpr{
					"openapi:typename":           []string{"Pet"},
					"openapi:typename:canonical": []string{"true"},
				},
			},
		},
	}

	responseAttr := attributeForSchemaUsage(attr, schemaUsageResponse)
	responseType, ok := responseAttr.Type.(*expr.UserTypeExpr)
	require.True(t, ok)
	require.Equal(t, "Pet", responseType.TypeName)
	require.NotNil(t, expr.AsObject(responseType.Attribute().Type).Attribute("id"))
	require.NotNil(t, expr.AsObject(responseType.Attribute().Type).Attribute("secret"))
}

func TestAnalyzerUniquifyUsesStableHashSuffix(t *testing.T) {
	sf := NewAnalyzer(expr.NewRandom("test"), false)
	sf.schemas["CreateThreadRequest"] = &Schema{}
	sf.schemas["CreateThreadRequest2"] = &Schema{}

	name := sf.Uniquify("CreateThreadRequest", "000000001234abcd000000000000000000000000000000000000000000000000")
	if name != "CreateThreadRequest_000000001234abcd" {
		t.Fatalf("got %q, expected deterministic hash suffix", name)
	}

	name = sf.Uniquify("CreateThreadRequest2", "0000000000000099000000000000000000000000000000000000000000000000")
	if name != "CreateThreadRequest2_0000000000000099" {
		t.Fatalf("got %q, expected original trailing digits to be preserved", name)
	}

	name = sf.Uniquify("FreshName", "000000000000beef000000000000000000000000000000000000000000000000")
	if name != "FreshName" {
		t.Fatalf("got %q, expected unsuffixed fresh name", name)
	}
}
