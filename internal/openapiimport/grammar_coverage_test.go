package openapiimport

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/stretchr/testify/require"
)

type grammarDisposition string

const (
	grammarPreserved   grammarDisposition = "preserved"
	grammarConditional grammarDisposition = "conditional"
	grammarLossy       grammarDisposition = "lossy"
	grammarRejected    grammarDisposition = "rejected"
	grammarLibrary     grammarDisposition = "library-only"
)

type grammarFieldGroup struct {
	disposition grammarDisposition
	evidence    string
	fields      []string
}

type grammarObjectCoverage struct {
	name              string
	model             any
	groups            []grammarFieldGroup
	parserGapFields   []string
	parserGapEvidence string
}

func TestOpenAPIGrammarCoverageLedgerIsExhaustive(t *testing.T) {
	for _, object := range openAPIGrammarCoverage() {
		t.Run(object.name, func(t *testing.T) {
			covered := make(map[string]grammarFieldGroup)
			for _, group := range object.groups {
				require.NotEmpty(t, group.evidence)
				for _, field := range group.fields {
					_, duplicate := covered[field]
					require.False(t, duplicate, "field %s has multiple grammar classifications", field)
					covered[field] = group
				}
			}
			if len(object.parserGapFields) > 0 {
				require.NotEmpty(t, object.parserGapEvidence)
			}

			typeOf := reflect.TypeOf(object.model)
			var missing []string
			for index := 0; index < typeOf.NumField(); index++ {
				field := typeOf.Field(index)
				if !field.IsExported() {
					continue
				}
				if _, ok := covered[field.Name]; !ok {
					missing = append(missing, field.Name)
				}
				delete(covered, field.Name)
			}
			sort.Strings(missing)
			require.Empty(t, missing, "new parser fields need an explicit preserved, conditional, lossy, rejected, or library-only classification")

			unknown := make([]string, 0, len(covered))
			for field := range covered {
				unknown = append(unknown, field)
			}
			sort.Strings(unknown)
			require.Empty(t, unknown, "coverage ledger names fields no longer exposed by the parser")
		})
	}
}

func TestSchemaGrammarKeywordsAreNeverSilentlyIgnored(t *testing.T) {
	cases := map[string]string{
		"$anchor":               `$anchor: subject`,
		"$comment":              `$comment: retained nowhere`,
		"$defs":                 `$defs: {nested: {type: string}}`,
		"$dynamicAnchor":        `$dynamicAnchor: subject`,
		"$dynamicRef":           `$dynamicRef: '#subject'`,
		"$id":                   `$id: 'https://example.com/subject'`,
		"$schema":               `$schema: 'https://json-schema.org/draft/2020-12/schema'`,
		"$vocabulary":           `$vocabulary: {'https://json-schema.org/draft/2020-12/vocab/core': true}`,
		"contains":              `contains: {type: string}`,
		"contentEncoding":       `contentEncoding: base64`,
		"contentMediaType":      `contentMediaType: application/json`,
		"contentSchema":         `contentSchema: {type: object}`,
		"dependentRequired":     `dependentRequired: {credit_card: [billing_address]}`,
		"dependentSchemas":      `dependentSchemas: {credit_card: {type: object}}`,
		"discriminator":         `type: object\ndiscriminator: {propertyName: kind}`,
		"else":                  `else: {type: string}`,
		"externalDocs":          `externalDocs: {url: 'https://example.com/schema'}`,
		"if":                    `if: {type: string}`,
		"maxContains":           `maxContains: 2`,
		"maxProperties":         `type: object\nmaxProperties: 2`,
		"minContains":           `minContains: 1`,
		"minProperties":         `type: object\nminProperties: 1`,
		"multipleOf":            `type: number\nmultipleOf: 0.5`,
		"not":                   `not: {type: string}`,
		"patternProperties":     `type: object\npatternProperties: {'^x-': {type: string}}`,
		"prefixItems":           `type: array\nprefixItems: [{type: string}]`,
		"propertyNames":         `type: object\npropertyNames: {pattern: '^[a-z]+$'}`,
		"then":                  `then: {type: string}`,
		"unevaluatedItems":      `type: array\nunevaluatedItems: false`,
		"unevaluatedProperties": `type: object\nunevaluatedProperties: false`,
		"uniqueItems":           `type: array\nitems: {type: string}\nuniqueItems: true`,
		"xml":                   `type: string\nxml: {name: subject}`,
	}

	names := make([]string, 0, len(cases))
	for name := range cases {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			source := []byte(fmt.Sprintf(`openapi: 3.1.1
info: {title: Grammar, version: "1"}
paths:
  /subject:
    get:
      operationId: getSubject
      responses:
        "200":
          description: subject
          content:
            application/json:
              schema: {$ref: '#/components/schemas/Subject'}
components:
  schemas:
    Subject:
%s
`, indentYAML(cases[name], 6)))

			_, diagnostics, err := Analyze(source)
			require.NoError(t, err)
			require.NotEmpty(t, diagnostics, "%s must be preserved or rejected explicitly", name)
		})
	}
}

func TestSuccessResponseClassificationMatrix(t *testing.T) {
	tests := []struct {
		name      string
		statuses  []string
		wantClass byte
		wantCount int
	}{
		{name: "one 2xx", statuses: []string{"200", "400"}, wantClass: '2', wantCount: 1},
		{name: "redirect only", statuses: []string{"302", "400"}, wantClass: '3', wantCount: 1},
		{name: "2xx preferred over redirect", statuses: []string{"200", "302"}, wantClass: '2', wantCount: 1},
		{name: "multiple 2xx", statuses: []string{"200", "204", "302"}, wantClass: '2', wantCount: 2},
		{name: "multiple redirect", statuses: []string{"301", "302", "400"}, wantClass: '3', wantCount: 2},
		{name: "no success", statuses: []string{"400", "500"}, wantClass: '3', wantCount: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			responses := make([]StatusResponse, len(test.statuses))
			for index, status := range test.statuses {
				responses[index].Status = status
			}
			plan, diagnostics := classifyOperationResponses(&Operation{Responses: responses}, "#/test", Components{})
			require.Empty(t, diagnostics)
			require.Len(t, plan.successes, test.wantCount)
			for _, response := range plan.successes {
				require.Equal(t, test.wantClass, response.source.Status[0])
			}
		})
	}
}

func TestSingleReferenceAllOfCoversEveryRenderableSchemaKind(t *testing.T) {
	tests := map[string]string{
		"array":        "type: array\n      items: {type: string}",
		"boolean":      "type: boolean",
		"integer enum": "type: integer\n      enum: [1, 2]",
		"number":       "type: number",
		"object":       "type: object\n      properties: {id: {type: string}}",
		"string":       "type: string",
	}

	names := make([]string, 0, len(tests))
	for name := range tests {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			source := []byte(fmt.Sprintf(`openapi: 3.1.1
info: {title: Wrapper, version: "1"}
paths:
  /value:
    get:
      operationId: getValue
      responses:
        "200":
          description: value
          content:
            application/json:
              schema: {$ref: '#/components/schemas/Wrapped'}
components:
  schemas:
    Value:
      %s
    Wrapped:
      allOf:
        - $ref: '#/components/schemas/Value'
`, strings.ReplaceAll(tests[name], `\n`, "\n      ")))

			document, diagnostics, err := Analyze(source)
			require.NoError(t, err)
			require.Empty(t, diagnostics)
			var wrapped *Schema
			for _, schema := range document.Components.Schemas {
				if schema.Name == "Wrapped" {
					wrapped = schema.Schema
				}
			}
			require.NotNil(t, wrapped)
			require.Equal(t, "#/components/schemas/Value", wrapped.Ref)
			_, err = Render(document, Options{PackageName: "design"})
			require.NoError(t, err)
		})
	}
}

func TestPathParameterIdentityMatrix(t *testing.T) {
	for _, name := range []string{"asset_id", "accountID", "v2_id", "_tenant"} {
		t.Run(name, func(t *testing.T) {
			source := []byte(fmt.Sprintf(`openapi: 3.1.1
info: {title: Paths, version: "1"}
paths:
  /values/{%[1]s}:
    get:
      operationId: getValue
      parameters:
        - {name: %[1]s, in: path, required: true, schema: {type: string}}
      responses: {"204": {description: found}}
`, name))

			document, diagnostics, err := Analyze(source)
			require.NoError(t, err)
			require.Empty(t, diagnostics)
			rendered, err := Render(document, Options{PackageName: "design"})
			require.NoError(t, err)
			design := string(rendered)
			require.Contains(t, design, fmt.Sprintf(`Attribute(%q, String, func() {
				Description("")
				Meta("openapi:description:schema", "")
			})`, name))
			require.Contains(t, design, fmt.Sprintf(`GET("/values/{%s}")`, name))
			require.Contains(t, design, fmt.Sprintf(`Param(%q)`, name))
		})
	}
}

func TestObjectConstructorPreparationCoversEverySchemaLocation(t *testing.T) {
	closed := false
	for _, tc := range []struct {
		name        string
		schema      func() *Schema
		occurrence  func(*Schema) *Schema
		diagnostics int
	}{
		{"array", func() *Schema {
			return &Schema{
				Type: "array",
				Items: &Schema{
					Type:       "object",
					Properties: []NamedProperty{{Name: "id", Schema: &Schema{Type: "string"}}},
				},
			}
		}, func(schema *Schema) *Schema {
			return schema.Items
		}, 9},
		{"closed field", func() *Schema {
			return &Schema{
				Type: "object",
				Properties: []NamedProperty{{
					Name:   "value",
					Schema: &Schema{Type: "object", AdditionalProperties: &AdditionalProperties{Allowed: &closed}},
				}},
			}
		}, func(schema *Schema) *Schema {
			return schema.Properties[0].Schema
		}, 0},
		{"record map", func() *Schema {
			return &Schema{
				Type: "object",
				AdditionalProperties: &AdditionalProperties{Schema: &Schema{
					Type:       "object",
					Properties: []NamedProperty{{Name: "id", Schema: &Schema{Type: "string"}}},
				}},
			}
		}, func(schema *Schema) *Schema {
			return schema.AdditionalProperties.Schema
		}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			document := &Document{
				Components: Components{
					Schemas:       []NamedSchema{{Name: "Values", Schema: tc.schema()}},
					Parameters:    []NamedParameter{{Name: "Values", Parameter: Parameter{Schema: tc.schema()}}},
					RequestBodies: []NamedRequestBody{{Name: "Values", RequestBody: RequestBody{Schema: tc.schema()}}},
					Responses:     []NamedResponse{{Name: "Values", Response: Response{Schema: tc.schema()}}},
					Headers:       []NamedHeader{{Name: "Values", Header: Header{Schema: tc.schema()}}},
				},
				Operations: []Operation{{
					Method:      "POST",
					Path:        "/values",
					GoName:      "CreateValues",
					Parameters:  []Parameter{{In: "query", Name: "values", Schema: tc.schema()}},
					RequestBody: &RequestBody{Schema: tc.schema()},
					Responses: []StatusResponse{{
						Status: "200",
						Response: Response{
							Schema:  tc.schema(),
							Headers: []NamedHeader{{Name: "Value", Header: Header{Schema: tc.schema()}}},
						},
					}},
				}},
			}

			analyzer := analyzer{}
			analyzer.prepareObjectConstructors(document)
			require.Len(t, analyzer.diagnostics, tc.diagnostics)
			for _, diagnostic := range analyzer.diagnostics {
				require.Equal(t, "schema-inline-array-item-promoted", diagnostic.Code)
			}

			roots := []*Schema{
				document.Components.Schemas[0].Schema,
				document.Components.Parameters[0].Parameter.Schema,
				document.Components.RequestBodies[0].RequestBody.Schema,
				document.Components.Responses[0].Response.Schema,
				document.Components.Headers[0].Header.Schema,
				document.Operations[0].Parameters[0].Schema,
				document.Operations[0].RequestBody.Schema,
				document.Operations[0].Responses[0].Response.Schema,
				document.Operations[0].Responses[0].Response.Headers[0].Header.Schema,
			}
			for _, schema := range roots {
				occurrence := tc.occurrence(schema)
				require.NotNil(t, occurrence)
				require.True(t, strings.HasPrefix(occurrence.Ref, "#/components/schemas/"))
			}
		})
	}
}

func TestUnsupportedMediaTypeFieldsAreDiagnosed(t *testing.T) {
	tests := []struct {
		name      string
		field     string
		wantCode  string
		wantLossy bool
	}{
		{
			name:      "description",
			field:     "description: A JSON representation.",
			wantCode:  "media-type-description",
			wantLossy: true,
		},
		{
			name:     "prefix encoding",
			field:    "prefixEncoding: []",
			wantCode: "media-prefix-encoding",
		},
		{
			name:     "item encoding",
			field:    "itemEncoding: {contentType: application/json}",
			wantCode: "media-encoding",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := []byte(fmt.Sprintf(`openapi: 3.2.0
info: {title: Media, version: "1"}
paths:
  /value:
    get:
      operationId: getValue
      responses:
        "200":
          description: value
          content:
            application/json:
              %s
              schema: {type: string}
`, test.field))

			_, diagnostics, err := Analyze(source)
			require.NoError(t, err)
			requireDiagnosticCode(t, diagnostics, test.wantCode)
			fatal, warnings := diagnostics.Classify(true)
			if test.wantLossy {
				require.Empty(t, fatal)
				require.NotEmpty(t, warnings)
				return
			}
			require.NotEmpty(t, fatal)
		})
	}
}

func TestSchemaReferenceSiblingsArePreserved(t *testing.T) {
	source := []byte(`openapi: 3.1.1
info: {title: References, version: "1"}
paths:
  /value:
    get:
      operationId: getValue
      responses:
        "200":
          description: value
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Value'
                maxLength: 8
components:
  schemas:
    Value: {type: string}
`)

	_, diagnostics, err := Analyze(source)
	require.NoError(t, err)
	require.Empty(t, diagnostics)
}

func TestUnknownSchemaVocabularyIsExplicitlyRejected(t *testing.T) {
	source := []byte(`openapi: 3.1.1
info: {title: Vocabulary, version: "1"}
paths:
  /value:
    get:
      operationId: getValue
      responses:
        "200":
          description: value
          content:
            application/json:
              schema:
                type: string
                customAssertion: true
                x-documentation-hint: retained
`)

	_, diagnostics, err := Analyze(source)
	require.NoError(t, err)
	requireDiagnosticCode(t, diagnostics, "schema-keyword-unknown")
	require.Len(t, diagnostics, 1, "x-* schema extensions remain supported")
}

func indentYAML(source string, spaces int) string {
	source = strings.ReplaceAll(source, `\n`, "\n")
	prefix := strings.Repeat(" ", spaces)
	return prefix + strings.ReplaceAll(source, "\n", "\n"+prefix)
}

func openAPIGrammarCoverage() []grammarObjectCoverage {
	group := func(disposition grammarDisposition, evidence string, fields ...string) grammarFieldGroup {
		return grammarFieldGroup{disposition: disposition, evidence: evidence, fields: fields}
	}
	return []grammarObjectCoverage{
		{
			name:  "OpenAPI Object",
			model: v3.Document{},
			groups: []grammarFieldGroup{
				group(grammarPreserved, "analyzer.document and TestAnalyzeJSONYAMLParity", "Version", "Info", "Paths", "Components", "Security", "Tags", "Extensions"),
				group(grammarRejected, "analyzer.document diagnostics", "Webhooks"),
				group(grammarConditional, "partitionServers and TestImportProducerServers", "Servers"),
				group(grammarConditional, "supportedSchemaDialect and TestImportProducerDefaultDialect", "JsonSchemaDialect"),
				group(grammarPreserved, "TestSelfProjection", "Self"),
				group(grammarLossy, "external-docs diagnostic", "ExternalDocs"),
				group(grammarLibrary, "libopenapi parser state", "Index", "Rolodex"),
			},
		},
		{
			name:  "Server Object",
			model: v3.Server{},
			groups: []grammarFieldGroup{
				group(grammarConditional, "partitionServers and TestImportProducerServers", "Name", "URL"),
				group(grammarPreserved, "analyzer.servers and renderer.servers", "Description"),
				group(grammarRejected, "root server source admission", "Variables", "Extensions"),
			},
		},
		{
			name:  "Info Object",
			model: base.Info{},
			groups: []grammarFieldGroup{
				group(grammarPreserved, "analyzer.document", "Title", "Description", "Version", "Extensions"),
				group(grammarLossy, "info-metadata diagnostic", "Summary", "TermsOfService", "Contact", "License"),
			},
		},
		{
			name:  "Tag Object",
			model: base.Tag{},
			groups: []grammarFieldGroup{
				group(grammarPreserved, "analyzer.tags and TestImportPreservesExporterMetadataSymmetry", "Name", "Summary", "Description", "Parent", "Kind", "Extensions"),
				group(grammarConditional, "analyzer.tags rejects nested external-doc extensions", "ExternalDocs"),
			},
		},
		{
			name:  "External Documentation Object",
			model: base.ExternalDoc{},
			groups: []grammarFieldGroup{
				group(grammarConditional, "analyzer.tags preserves fields and rejects nested extensions", "Description", "URL", "Extensions"),
			},
		},
		{
			name:  "Paths Object",
			model: v3.Paths{},
			groups: []grammarFieldGroup{
				group(grammarPreserved, "analyzer.operations", "PathItems"),
				group(grammarRejected, "paths extension diagnostic", "Extensions"),
			},
		},
		{
			name:  "Path Item Object",
			model: v3.PathItem{},
			groups: []grammarFieldGroup{
				group(grammarPreserved, "analyzer.operations", "Get", "Put", "Post", "Delete", "Options", "Head", "Patch", "Trace", "Query", "AdditionalOperations", "Parameters"),
				group(grammarLossy, "path-metadata diagnostic", "Description", "Summary"),
				group(grammarConditional, "TestResolvePathItems", "Reference"),
				group(grammarRejected, "servers and extension diagnostics", "Servers", "Extensions"),
			},
		},
		{
			name:  "Operation Object",
			model: v3.Operation{},
			groups: []grammarFieldGroup{
				group(grammarPreserved, "analyzer.operation", "Tags", "Summary", "Description", "OperationId", "Parameters", "RequestBody", "Responses", "Deprecated", "Security", "Extensions"),
				group(grammarLossy, "external-docs diagnostic", "ExternalDocs"),
				group(grammarRejected, "callbacks and servers diagnostics", "Callbacks", "Servers"),
			},
		},
		{
			name:  "Components Object",
			model: v3.Components{},
			groups: []grammarFieldGroup{
				group(grammarConditional, "analyzer.components and render planner", "Schemas", "Responses", "Parameters", "RequestBodies", "Headers", "SecuritySchemes", "Examples"),
				group(grammarRejected, "component-kind and extension diagnostics", "Links", "Callbacks", "PathItems", "MediaTypes", "Extensions"),
			},
		},
		{
			name:  "Parameter Object",
			model: v3.Parameter{},
			groups: []grammarFieldGroup{
				group(grammarConditional, "analyzer.parameter and render planner", "Reference", "Name", "In", "Required", "AllowEmptyValue", "Style", "AllowReserved", "Schema", "Extensions"),
				group(grammarPreserved, "analyzer.parameterReference and TestParameterReferenceDescriptions", "Description"),
				group(grammarLossy, "parameter-deprecated and examples diagnostics", "Deprecated", "Example", "Examples"),
				group(grammarRejected, "parameter serialization and content diagnostics", "Explode", "Content"),
			},
		},
		{
			name:  "Request Body Object",
			model: v3.RequestBody{},
			groups: []grammarFieldGroup{
				group(grammarPreserved, "analyzer.requestBody", "Description", "Content", "Required", "Extensions"),
				group(grammarConditional, "resolveReusableDocument and TestReusableTransportComponentRoundTrip", "Reference"),
			},
		},
		{
			name:              "Media Type Object",
			model:             v3.MediaType{},
			parserGapFields:   []string{"description"},
			parserGapEvidence: "unsupportedMediaTypeFields reads the description from the source node",
			groups: []grammarFieldGroup{
				group(grammarConditional, "analyzer.content and requestContent", "Schema", "Example", "Examples"),
				group(grammarConditional, "TestImportSSEInverseRequired and TestImportSSEEnvelopeRejections: dedicated 3.2 response envelope", "ItemSchema"),
				group(grammarRejected, "media encoding and extension diagnostics", "Encoding", "ItemEncoding", "PrefixEncoding", "Extensions"),
			},
		},
		{
			name:  "Responses Object",
			model: v3.Responses{},
			groups: []grammarFieldGroup{
				group(grammarConditional, "classifyOperationResponses and TestImportStatusSelectorAnalyze", "Codes", "Default"),
				group(grammarRejected, "Responses Object extensions diagnostics", "Extensions"),
			},
		},
		{
			name:  "Response Object",
			model: v3.Response{},
			groups: []grammarFieldGroup{
				group(grammarPreserved, "analyzer.response and TestImportPreservesExporterMetadataSymmetry", "Description", "Summary", "Headers", "Content", "Extensions"),
				group(grammarConditional, "resolveReusableDocument", "Reference"),
				group(grammarRejected, "response links diagnostic", "Links"),
			},
		},
		{
			name:  "Header Object",
			model: v3.Header{},
			groups: []grammarFieldGroup{
				group(grammarPreserved, "analyzer.header", "Description", "Required", "Schema"),
				group(grammarConditional, "analyzer.header and TestImportPreservesExporterMetadataSymmetry", "Style", "AllowReserved"),
				group(grammarLossy, "header-deprecated diagnostic", "Deprecated"),
				group(grammarConditional, "analyzer.wireExamples and TestImportProducerHeaderExamples", "Example", "Examples"),
				group(grammarConditional, "resolveReusableDocument", "Reference"),
				group(grammarRejected, "header serialization, content, and extension diagnostics", "AllowEmptyValue", "Explode", "Content", "Extensions"),
			},
		},
		{
			name:  "Security Scheme Object",
			model: v3.SecurityScheme{},
			groups: []grammarFieldGroup{
				group(grammarConditional, "analyzer.securityScheme and TestImportPreservesRepresentableSecuritySchemes", "Reference", "Type", "Description", "Name", "In", "Scheme", "BearerFormat", "Flows", "OpenIdConnectUrl", "OAuth2MetadataUrl", "Deprecated", "Extensions"),
			},
		},
		{
			name:              "OAuth Flows Object",
			model:             v3.OAuthFlows{},
			parserGapFields:   []string{"deviceAuthorization"},
			parserGapEvidence: "oauthDeviceAuthorizationPresent rejects the official OpenAPI 3.2 field that libopenapi v0.38.7 does not expose correctly",
			groups: []grammarFieldGroup{
				group(grammarConditional, "analyzer.oauthFlows", "Implicit", "Password", "ClientCredentials", "AuthorizationCode"),
				group(grammarRejected, "device authorization and extension diagnostics", "Device", "Extensions"),
			},
		},
		{
			name:              "OAuth Flow Object",
			model:             v3.OAuthFlow{},
			parserGapFields:   []string{"deviceAuthorizationUrl"},
			parserGapEvidence: "device authorization is rejected from the raw OAuth Flows Object before URL fields can be discarded",
			groups: []grammarFieldGroup{
				group(grammarConditional, "analyzer.validOAuthFlow and analyzer.oauthFlows", "AuthorizationUrl", "TokenUrl", "RefreshUrl", "Scopes"),
				group(grammarRejected, "OAuth flow extension diagnostic", "Extensions"),
			},
		},
		{
			name:  "Example Object",
			model: base.Example{},
			groups: []grammarFieldGroup{
				group(grammarConditional, "analyzer.wireExamples and TestImportPreservesStructuredAndReusableExamples", "Reference", "Summary", "Description", "Value", "ExternalValue", "DataValue", "SerializedValue", "Extensions"),
			},
		},
		{
			name:  "Schema Object",
			model: base.Schema{},
			groups: []grammarFieldGroup{
				group(grammarPreserved, "analyzer.schema normalization", "ExclusiveMaximum", "ExclusiveMinimum", "Properties", "Title", "Maximum", "Minimum", "MaxLength", "MinLength", "Pattern", "MaxItems", "MinItems", "Required", "Description", "Nullable", "ReadOnly", "WriteOnly", "Deprecated", "Extensions"),
				group(grammarConditional, "schema normalization and render planning", "Type", "AllOf", "AnyOf", "OneOf", "UnevaluatedProperties", "Examples", "Items", "Format", "Enum", "Const", "AdditionalProperties", "Default", "Example"),
				group(grammarConditional, "normalizeDiscriminators and discriminator source/codec matrix", "Discriminator"),
				group(grammarRejected, "schemaUnsupportedKeywords", "SchemaTypeRef", "PrefixItems", "Contains", "MinContains", "MaxContains", "If", "Else", "Then", "DependentSchemas", "DependentRequired", "PatternProperties", "Defs", "PropertyNames", "UnevaluatedItems", "Id", "Anchor", "DynamicAnchor", "DynamicRef", "Comment", "Vocabulary", "Not", "MultipleOf", "UniqueItems", "MaxProperties", "MinProperties", "ContentEncoding", "XML", "ExternalDocs"),
				group(grammarConditional, "TestImportSSEStrictBoundaries: fixed envelope data only; generic schemaAdmission rejects", "ContentSchema", "ContentMediaType"),
				group(grammarConditional, "analyzer.schema preserves boolean scalars; planner.schema admits modern true schemas; TestSchemaAdmissionBooleanRoundTrip", "BooleanSchema"),
				group(grammarLibrary, "libopenapi schema proxy state", "ParentProxy"),
			},
		},
	}
}
