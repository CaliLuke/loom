package openapiv3_test

import (
	"bytes"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	httpgen "github.com/CaliLuke/loom/http/codegen"
	openapiv3 "github.com/CaliLuke/loom/http/codegen/openapi/v3"
	"github.com/CaliLuke/loom/http/codegen/testdata"
	"github.com/CaliLuke/loom/internal/testingx"
)

const (
	heyAPIOpenAPIVersion      = "0.99.0"
	heyAPIClientFetchVersion  = "0.13.1"
	typeScriptAPIVersion      = "6.0.2"
	typeScriptVersion         = "7.0.2"
	tanStackQueryVersion      = "5.108.7"
	zodVersion                = "4.6.7"
	reactVersion              = "19.3.1"
	oapiCodegenVersion        = "v2.9.0"
	oapiCodegenRuntimeVersion = "v1.10.0"
	openAPIAsyncExtension     = "x-loom-async"
)

type renderedOpenAPIArtifacts struct {
	JSON []byte
	YAML []byte
}

func TestRenderedSpecsPassContractLint(t *testing.T) {
	cases := []struct {
		name   string
		target string
		dsl    func()
		extra  func(*testing.T, map[string]any)
	}{
		{
			name: "customized-result-views",
			dsl:  testdata.ExplicitViewDSL,
			extra: func(t *testing.T, spec map[string]any) {
				for _, tc := range []struct {
					path     string
					required []any
				}{
					{"/", nil},
					{"/tiny", nil},
					{"/customized", []any{"string"}},
					{"/overridden", []any{"int"}},
				} {
					media := requireResponseMediaType(t, requireOperation(t, spec, tc.path, "get"), "application/json")
					schema := requireMap(t, media["schema"], "result schema")
					if ref, ok := schema["$ref"].(string); ok {
						schema = requireComponentSchema(t, spec, strings.TrimPrefix(ref, "#/components/schemas/"))
					}
					if len(tc.required) == 0 {
						require.Empty(t, schema["required"], tc.path)
					} else {
						require.Equal(t, tc.required, schema["required"], tc.path)
					}
				}
			},
		},
		{
			name: "discriminator-hints",
			dsl:  testdata.DiscriminatorHintDSL,
		},
		{
			name:   "discriminator-hints-31",
			target: "3.1",
			dsl:    testdata.DiscriminatorHintDSL,
		},
		{
			name: "parameter-styles",
			dsl:  testdata.ParameterStylesDSL,
		},
		{
			name:   "parameter-styles-31",
			target: "3.1",
			dsl:    testdata.ParameterStyles31DSL,
		},
		{
			name: "meal-planner",
			dsl:  testdata.MealPlannerDSL,
		},
		{
			name: "constrained-response-cookie",
			dsl:  synthesizedExampleStabilityDSL(false, false),
			extra: func(t *testing.T, spec map[string]any) {
				operation := requireOperation(t, spec, "/stable", "get")
				responses := requireMap(t, operation["responses"], "stable responses")
				response := requireMap(t, responses["200"], "stable response")
				headers := requireMap(t, response["headers"], "stable response headers")
				cookie := requireMap(t, headers["Set-Cookie"], "Set-Cookie header")
				example := requireString(t, cookie["example"], "Set-Cookie example")
				pair := strings.SplitN(example, ";", 2)[0]
				value, ok := strings.CutPrefix(pair, "csrftoken=")
				require.True(t, ok)
				require.Len(t, value, 32)
			},
		},
		{
			name: "file-response",
			dsl:  fileResponseOpenAPIDSL,
		},
		{
			name: "scalar-map-keys",
			dsl:  testdata.OpenAPIScalarMapKeysDSL,
		},
		{
			name: "mapped-names",
			dsl:  testdata.MappedNamesDSL,
			extra: func(t *testing.T, spec map[string]any) {
				envelope := requireComponentSchema(t, spec, "Envelope")
				properties := requireMap(t, envelope["properties"], "Envelope properties")
				for _, name := range []string{"m", "r", "d", "p", "o", "ls", "ix", "ch"} {
					require.Contains(t, properties, name)
				}
				require.Equal(t, []any{"r", "p", "o"}, envelope["required"])
				branch := requireComponentSchema(t, spec, "DataResult")
				require.Equal(t, []any{"dt"}, branch["required"])
				require.Contains(t, requireMap(t, branch["example"], "DataResult example"), "dt")
			},
		},
		{
			name: "explicit-body-result-object",
			dsl:  testdata.ExplicitBodyUserResultObjectDSL,
			extra: func(t *testing.T, spec map[string]any) {
				media := requireResponseMediaType(t, requireOperation(t, spec, "/", "post"), "application/json")
				schema := requireMap(t, media["schema"], "response schema")
				require.Equal(t, "#/components/schemas/Resulttype_e30f7140cbd99e86", schema["$ref"])
				body := requireComponentSchema(t, spec, "Resulttype_e30f7140cbd99e86")
				properties := requireMap(t, body["properties"], "response body properties")
				require.Len(t, properties, 1)
				require.Contains(t, properties, "a")
			},
		},
		{
			name: "explicit-body-result-type",
			dsl:  testdata.ExplicitBodyResultTypeDSL,
			extra: func(t *testing.T, spec map[string]any) {
				for _, method := range []string{"get", "post"} {
					media := requireResponseMediaType(t, requireOperation(t, spec, "/listings", method), "application/json")
					schema := requireMap(t, media["schema"], method+" response schema")
					require.Equal(t, "#/components/schemas/Listing", schema["$ref"])
				}
				operation := requireOperation(t, spec, "/listings", "post")
				responses := requireMap(t, operation["responses"], "post responses")
				unavailable := requireMap(t, responses["503"], "unavailable response")
				content := requireMap(t, unavailable["content"], "unavailable response content")
				media := requireMap(t, content["application/json"], "unavailable response media")
				schema := requireMap(t, media["schema"], "unavailable response schema")
				require.Equal(t, "#/components/schemas/Problem", schema["$ref"])
				components := requireMap(t, spec["components"], "components")
				schemas := requireMap(t, components["schemas"], "component schemas")
				names := make([]string, 0, len(schemas))
				for name := range schemas {
					names = append(names, name)
				}
				require.ElementsMatch(t, []string{"Item", "ItemCollection", "Listing", "Problem"}, names)
				listing := requireComponentSchema(t, spec, "Listing")
				properties := requireMap(t, listing["properties"], "Listing properties")
				require.Equal(t, "#/components/schemas/Item", requireMap(t, properties["first"], "first")["$ref"])
				require.Equal(t, "#/components/schemas/ItemCollection", requireMap(t, properties["items"], "items")["$ref"])
			},
		},
		{
			name: "raw-request-bodies",
			dsl:  testdata.RawRequestBodyOpenAPIDSL,
			extra: func(t *testing.T, spec map[string]any) {
				binary := requireOperation(t, spec, "/uploads/{id}", "post")
				binaryBody := requireMap(t, binary["requestBody"], "binary request body")
				require.Equal(t, true, binaryBody["required"])
				binaryContent := requireMap(t, binaryBody["content"], "binary request content")
				require.Contains(t, binaryContent, "application/octet-stream")

				text := requireOperation(t, spec, "/imports", "post")
				textBody := requireMap(t, text["requestBody"], "text request body")
				require.NotContains(t, textBody, "required")
				textContent := requireMap(t, textBody["content"], "text request content")
				require.Contains(t, textContent, "text/plain; charset=utf-8")
			},
		},
		{
			name: "request-response-split",
			dsl:  testdata.OpenAPIRequestResponseSplitDSL,
			extra: func(t *testing.T, spec map[string]any) {
				requestSchema := requireComponentSchema(t, spec, "CreateRequestBodyRequest")
				responseSchema := requireComponentSchema(t, spec, "CreateResponseBodyResponse")
				require.Contains(t, requestSchema["properties"].(map[string]any), "password")
				require.NotContains(t, responseSchema["properties"].(map[string]any), "password")
				require.Contains(t, responseSchema["properties"].(map[string]any), "id")
				require.NotContains(t, requestSchema["properties"].(map[string]any), "id")
			},
		},
		{
			name: "problem-links-async",
			dsl:  testdata.OpenAPIProblemLinksAsyncDSL,
			extra: func(t *testing.T, spec map[string]any) {
				requireComponentSchema(t, spec, "Problem")
				response := requireComponentResponse(t, spec, "OpenAPIThreadAcceptedStatus202Response")
				links := requireMap(t, response["links"], "response links")
				thread := requireMap(t, links["thread"], "thread link")
				watch := requireMap(t, links["watch"], "watch link")
				require.Equal(t, "thread_ops.get_thread", requireString(t, thread["operationId"], "thread link operationId"))
				require.Equal(t, "thread_ops.watch_thread", requireString(t, watch["operationId"], "watch link operationId"))
			},
		},
		{
			name: "vendor-extension-scopes",
			dsl:  testdata.OpenAPIVendorExtensionScopeDSL,
			extra: func(t *testing.T, spec map[string]any) {
				require.Equal(t, map[string]any{"status": "reviewed"}, spec["x-migration-review"])
				schema := requireComponentSchema(t, spec, "Item")
				require.Equal(t, map[string]any{"audience": "public"}, schema["x-schema-note"])
				body := requireMap(t, requireOperation(t, spec, "/items", "post")["requestBody"], "request body")
				require.Equal(t, "body-gated", body["x-request-note"])
			},
		},
		{
			name: "shared-error-responses",
			dsl:  testdata.OpenAPISharedErrorHeaderDSL,
			extra: func(t *testing.T, spec map[string]any) {
				components := requireMap(t, spec["components"], "components")
				schemas := requireMap(t, components["schemas"], "components.schemas")
				variantCount := 0
				for name := range schemas {
					if strings.HasPrefix(name, "ExceptionResponse_") {
						variantCount++
					}
				}
				require.Equal(t, 1, variantCount)
			},
		},
		{
			name: "async-session-security",
			dsl:  testdata.AsyncSessionSecurityDSL,
			extra: func(t *testing.T, spec map[string]any) {
				components := requireMap(t, spec["components"], "components")
				securitySchemes := requireMap(t, components["securitySchemes"], "components.securitySchemes")
				cookieScheme := requireMap(t, securitySchemes["browser_session_cookie"], "browser session security scheme")
				require.Equal(t, "apiKey", requireString(t, cookieScheme["type"], "cookie scheme type"))
				require.Equal(t, "cookie", requireString(t, cookieScheme["in"], "cookie scheme in"))
				require.Equal(t, "__Host-ak_session", requireString(t, cookieScheme["name"], "cookie scheme name"))

				socketOperation := requireOperation(t, spec, "/ws/projects/{project_id}", "get")
				require.Nil(t, socketOperation["requestBody"])
				requireOperationSecurity(t, socketOperation, "browser_session_cookie")
				requireOperationParameter(t, spec, socketOperation, "project_id", "path")
				socketAsync := requireMap(t, socketOperation[openAPIAsyncExtension], "websocket async contract")
				require.Equal(t, "websocket", requireString(t, socketAsync["transport"], "websocket async transport"))
				require.Equal(t, "bidirectional", requireString(t, socketAsync["direction"], "websocket async direction"))
				socketHandshake := requireMap(t, socketAsync["handshake"], "websocket handshake")
				socketRequest := requireMap(t, socketHandshake["request"], "websocket handshake request")
				require.Equal(t, "GET", requireString(t, socketRequest["method"], "websocket handshake method"))
				socketMessages := requireMap(t, socketAsync["messages"], "websocket messages")
				require.Contains(t, socketMessages, "inbound")
				require.Contains(t, socketMessages, "outbound")

				eventsOperation := requireOperation(t, spec, "/events/{project_id}", "get")
				require.Nil(t, eventsOperation["requestBody"])
				requireOperationSecurity(t, eventsOperation, "browser_session_cookie")
				requireOperationParameter(t, spec, eventsOperation, "project_id", "path")
				requireOperationParameter(t, spec, eventsOperation, "last_event_id", "query")
				eventsAsync := requireMap(t, eventsOperation[openAPIAsyncExtension], "sse async contract")
				require.Equal(t, "sse", requireString(t, eventsAsync["transport"], "sse async transport"))
				require.Equal(t, "server", requireString(t, eventsAsync["direction"], "sse async direction"))
				eventsHandshake := requireMap(t, eventsAsync["handshake"], "sse handshake")
				eventsResponse := requireMap(t, eventsHandshake["response"], "sse handshake response")
				require.Equal(t, []any{"200"}, requireSlice(t, eventsResponse["statuses"], "sse handshake statuses"))
				require.NotContains(t, eventsResponse, "status")
				require.Equal(t, "text/event-stream", requireString(t, eventsResponse["contentType"], "sse handshake content type"))
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := openapiv3.OpenAPIVersion
			if tc.target == "3.1" {
				want = openapiv3.OpenAPICompatibilityVersion
			}
			artifacts := renderOpenAPIArtifactsForVersion(t, tc.dsl, tc.target, want)
			spec := decodeOpenAPIJSON(t, artifacts.JSON)
			lintRenderedContract(t, spec)
			if tc.extra != nil {
				tc.extra(t, spec)
			}
		})
	}
}

func TestRepresentativeSpecsPassVacuumLintAndConsumerSmoke(t *testing.T) {
	if os.Getenv("LOOM_OPENAPI_CONTRACT") == "" {
		t.Skip("consumer smoke needs node/npx and network access; run via 'make openapi-contract'")
	}
	vacuum := installContractVacuum(t)
	lintCases := []struct {
		name   string
		target string
		dsl    func()
	}{
		{name: "discriminator-hints", dsl: testdata.DiscriminatorHintDSL},
		{name: "discriminator-hints-31", target: "3.1", dsl: testdata.DiscriminatorHintDSL},
		{name: "untagged-roots", dsl: testdata.UntaggedRootsDSL},
		{name: "untagged-locations", dsl: testdata.UntaggedLocationsDSL},
		{name: "untagged-roots-31", target: "3.1", dsl: testdata.UntaggedRootsDSL},
		{name: "untagged-locations-31", target: "3.1", dsl: testdata.UntaggedLocations31DSL},
		{name: "parameter-styles", dsl: testdata.ParameterStylesDSL},
		{name: "parameter-property-names", dsl: testdata.ParameterPropertyNamesDSL},
		{name: "parameter-metadata", dsl: testdata.ParameterMetadataDSL},
		{name: "parameter-styles-31", target: "3.1", dsl: testdata.ParameterStyles31DSL},
		{name: "meal-planner", dsl: testdata.MealPlannerDSL},
		{name: "security-locations", dsl: testdata.SecurityDSL},
		{name: "streaming-example-surfaces", dsl: testdata.StreamingPartialExamplesDSL},
		{name: "constrained-response-cookie", dsl: synthesizedExampleStabilityDSL(false, false)},
		{name: "openapi-3.2-features", dsl: testdata.OpenAPI32FeaturesDSL},
		{name: "file-response", dsl: fileResponseOpenAPIDSL},
		{name: "raw-request-bodies", dsl: testdata.RawRequestBodyOpenAPIDSL},
		{name: "problem-links-async", dsl: testdata.OpenAPIProblemLinksAsyncDSL},
		{name: "shared-error-responses", dsl: testdata.OpenAPISharedErrorHeaderDSL},
		{name: "status-error-name", dsl: testdata.OpenAPIStatusErrorNameDSL},
		{name: "vendor-extension-scopes", dsl: testdata.OpenAPIVendorExtensionScopeDSL},
		{name: "nullable-presence", dsl: presenceOpenAPIDSL},
		{name: "scalar-map-keys", dsl: testdata.OpenAPIScalarMapKeysDSL},
		{name: "mapped-names", dsl: testdata.MappedNamesDSL},
		{name: "mapped-explicit-body", dsl: testdata.MappedExplicitBodyDSL},
		{name: "customized-result-views", dsl: testdata.ExplicitViewDSL},
		{name: "localized-result-fields", dsl: testdata.LocalizedResultFieldsDSL},
		{name: "result-view-openness", dsl: testdata.ResultViewOpennessDSL},
		{name: "closed-api-result-views", dsl: testdata.ClosedAPIResultViewOpennessDSL},
		{name: "declaration-result-views", dsl: testdata.ResultDeclarationViewOpennessDSL},
		{name: "named-object-examples", dsl: testdata.NamedObjectExamplesDSL},
		{name: "collection-examples", dsl: testdata.CollectionExamplesDSL},
		{name: "byte-enums", dsl: testdata.CollectionEnumDSL},
		{name: "large-nested-enum", dsl: testdata.LargeEnumResponseDSL},
		{name: "error-media-alternatives", dsl: testdata.ErrorMediaDSL},
		{name: "explicit-body-result-type", dsl: testdata.ExplicitBodyResultTypeDSL},
	}
	for _, tc := range lintCases {
		t.Run("vacuum-"+tc.name, func(t *testing.T) {
			want := openapiv3.OpenAPIVersion
			if tc.target == "3.1" {
				want = openapiv3.OpenAPICompatibilityVersion
			}
			artifacts := renderOpenAPIArtifactsForVersion(t, tc.dsl, tc.target, want)
			for ext, data := range map[string][]byte{"json": artifacts.JSON, "yaml": artifacts.YAML} {
				path := filepath.Join(t.TempDir(), "openapi."+ext)
				require.NoError(t, os.WriteFile(path, data, 0o600))
				require.NoError(t, vacuum.lint(path))
			}
		})
	}
	t.Run("vacuum-invalid-controls", func(t *testing.T) {
		checkVacuumInvalidContracts(t, vacuum)
	})
	t.Run("vacuum-enum-controls", func(t *testing.T) {
		checkVacuumEnumValues(t, vacuum)
	})

	// The downstream generators reject the 3.2 version string, so exercise
	// the renderer's 3.1 target with the existing non-trivial raw-body specimen.
	artifacts := renderOpenAPIArtifactsForVersion(
		t,
		testdata.RawRequestBodyOpenAPIDSL,
		"3.1",
		openapiv3.OpenAPICompatibilityVersion,
	)
	workDir := filepath.Join(t.TempDir(), "contract-smoke")
	require.NoError(t, os.MkdirAll(workDir, 0o750))

	yamlPath := filepath.Join(workDir, "openapi.yaml")
	jsonPath := filepath.Join(workDir, "openapi.json")
	require.NoError(t, os.WriteFile(yamlPath, artifacts.YAML, 0o600))
	require.NoError(t, os.WriteFile(jsonPath, artifacts.JSON, 0o600))

	smokeHeyAPITypeScriptClient(t, workDir, jsonPath)

	goDir := filepath.Join(workDir, "go-smoke")
	require.NoError(t, os.MkdirAll(goDir, 0o750))
	_, err := testingx.RunCmd(goDir, "go", "mod", "init", "example.com/openapi-smoke")
	require.NoError(t, err)
	_, err = testingx.RunCmd(goDir, "go", "run", "github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@"+oapiCodegenVersion, "-generate", "types,client", "-package", "smoke", "-o", "client.gen.go", yamlPath)
	require.NoError(t, err)
	_, err = testingx.RunCmd(goDir, "go", "mod", "edit", "-require=github.com/oapi-codegen/runtime@"+oapiCodegenRuntimeVersion)
	require.NoError(t, err)
	_, err = testingx.RunCmd(goDir, "go", "mod", "tidy")
	require.NoError(t, err)
	_, err = testingx.RunCmd(goDir, "go", "build", "./...")
	require.NoError(t, err)
}

func smokeHeyAPITypeScriptClient(t *testing.T, workDir, jsonPath string) {
	t.Helper()
	heyDir := filepath.Join(workDir, "hey-api-smoke")
	require.NoError(t, os.MkdirAll(heyDir, 0o750))
	generatorDir := filepath.Join(heyDir, ".hey-api")
	require.NoError(t, os.MkdirAll(generatorDir, 0o750))
	// Own both package roots so npm cannot merge their different TypeScript
	// versions into an enclosing project discovered above the temporary directory.
	for _, dir := range []string{heyDir, generatorDir} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "package.json"), []byte("{\"private\":true}\n"), 0o600))
	}
	_, err := testingx.RunCmd(
		generatorDir,
		"npm",
		"install",
		"--prefix", generatorDir,
		"--ignore-scripts",
		"--save-exact",
		"typescript@npm:@typescript/typescript6@"+typeScriptAPIVersion,
		"@hey-api/openapi-ts@"+heyAPIOpenAPIVersion,
	)
	require.NoError(t, err)
	_, err = testingx.RunCmd(
		heyDir,
		"npm",
		"install",
		"--prefix", heyDir,
		"--ignore-scripts",
		"--save-exact",
		"typescript@"+typeScriptVersion,
		"@hey-api/client-fetch@"+heyAPIClientFetchVersion,
		"@tanstack/react-query@"+tanStackQueryVersion,
		"zod@"+zodVersion,
		"react@"+reactVersion,
	)
	require.NoError(t, err)

	config := `export default {
  input: ` + strconv.Quote(jsonPath) + `,
  output: "src/client",
  plugins: [
    { name: "@hey-api/client-fetch", baseUrl: false, throwOnError: true },
    { name: "@hey-api/typescript" },
    { name: "@hey-api/sdk", validator: { response: "zod" } },
    { name: "zod" },
    {
      name: "@tanstack/react-query",
      queryOptions: true,
      mutationOptions: true,
      queryKeys: { tags: true },
    },
  ],
};
`
	require.NoError(t, os.WriteFile(filepath.Join(heyDir, "openapi-ts.config.mjs"), []byte(config), 0o600))
	_, err = testingx.RunCmd(heyDir, filepath.Join(generatorDir, "node_modules", ".bin", "openapi-ts"))
	require.NoError(t, err)

	tsconfig := `{
  "compilerOptions": {
    "target": "ES2022",
    "module": "ESNext",
    "moduleResolution": "Bundler",
    "strict": true,
    "skipLibCheck": true,
    "lib": ["ES2022", "DOM", "DOM.Iterable"]
  },
  "include": ["src/**/*.ts"]
}
`
	require.NoError(t, os.WriteFile(filepath.Join(heyDir, "tsconfig.json"), []byte(tsconfig), 0o600))
	_, err = testingx.RunCmd(heyDir, filepath.Join(heyDir, "node_modules", ".bin", "tsc"), "--noEmit", "--project", "tsconfig.json")
	require.NoError(t, err)
}

func renderOpenAPIArtifacts(t *testing.T, dsl func()) renderedOpenAPIArtifacts {
	t.Helper()
	return renderOpenAPIArtifactsForVersion(t, dsl, "", openapiv3.OpenAPIVersion)
}

func renderOpenAPIArtifactsForVersion(t *testing.T, dsl func(), target, want string) renderedOpenAPIArtifacts {
	t.Helper()

	root := httpgen.RunHTTPDSL(t, dsl)
	if target != "" {
		if root.API.Meta == nil {
			root.API.Meta = make(map[string][]string)
		}
		root.API.Meta["openapi:version"] = []string{target}
	}
	oFiles, err := openapiv3.Files(root)
	require.NoError(t, err)

	var artifacts renderedOpenAPIArtifacts
	for _, file := range oFiles {
		sections := file.AllSections()
		require.Len(t, sections, 1)
		section := sections[0]
		var buf bytes.Buffer
		require.NoError(t, section.Write(&buf))
		validateOpenAPIVersion(t, buf.Bytes(), want)
		switch filepath.Ext(file.Path) {
		case ".json":
			artifacts.JSON = append([]byte(nil), buf.Bytes()...)
		case ".yaml":
			artifacts.YAML = append([]byte(nil), buf.Bytes()...)
		default:
			t.Fatalf("unexpected OpenAPI artifact %q", file.Path)
		}
	}

	require.NotEmpty(t, artifacts.JSON)
	require.NotEmpty(t, artifacts.YAML)
	return artifacts
}

func decodeOpenAPIJSON(t *testing.T, raw []byte) map[string]any {
	t.Helper()

	var spec map[string]any
	require.NoError(t, json.Unmarshal(raw, &spec))
	return spec
}

func lintRenderedContract(t *testing.T, spec map[string]any) {
	t.Helper()

	operationIDRE := regexp.MustCompile(`^[a-z0-9_.]+$`)
	topLevelTags := make(map[string]struct{})
	if tagsRaw, ok := spec["tags"]; ok {
		for _, tagRaw := range requireSlice(t, tagsRaw, "top-level tags") {
			tag := requireMap(t, tagRaw, "tag")
			topLevelTags[requireString(t, tag["name"], "tag name")] = struct{}{}
		}
	}

	paths := requireMap(t, spec["paths"], "paths")
	for path, pathRaw := range paths {
		pathItem := requireMap(t, pathRaw, "path item")
		for method, operationRaw := range pathItem {
			if !isHTTPOperation(method) {
				continue
			}
			operation := requireMap(t, operationRaw, "operation")
			operationID := requireString(t, operation["operationId"], "operationId")
			if !operationIDRE.MatchString(operationID) {
				t.Fatalf("operation %s %s has unsafe operationId %q", strings.ToUpper(method), path, operationID)
			}
			if tagsRaw, ok := operation["tags"]; ok {
				for _, tagRaw := range requireSlice(t, tagsRaw, "operation tags") {
					tag := requireString(t, tagRaw, "operation tag")
					if _, ok := topLevelTags[tag]; !ok {
						t.Fatalf("operation %s %s uses undeclared tag %q", strings.ToUpper(method), path, tag)
					}
				}
			}
			if asyncRaw, ok := operation[openAPIAsyncExtension]; ok {
				lintAsyncContract(t, spec, path, strings.ToUpper(method), operation, requireMap(t, asyncRaw, "async contract"))
			}
		}
	}

	walkRefs(spec, func(ref string) {
		if !strings.HasPrefix(ref, "#/") {
			return
		}
		if !refExists(spec, ref) {
			t.Fatalf("spec contains unresolved ref %q", ref)
		}
	})
}

// lintAsyncContract checks the derived handshake selector list: sorted,
// duplicate-free canonical keys, each an SSE success response of the operation.
func lintAsyncContract(t *testing.T, spec map[string]any, path string, method string, operation map[string]any, async map[string]any) {
	t.Helper()

	transport := requireString(t, async["transport"], "async transport")
	handshake := requireMap(t, async["handshake"], "async handshake")
	response := requireMap(t, handshake["response"], "async handshake response")
	require.NotContains(t, response, "status", "%s %s must not publish a scalar handshake status", method, path)
	listed := requireSlice(t, response["statuses"], "async handshake statuses")
	statuses := make([]string, 0, len(listed))
	for _, status := range listed {
		statuses = append(statuses, requireString(t, status, "async handshake status"))
	}
	require.NotEmpty(t, statuses)
	require.True(t, slices.IsSorted(statuses) && len(slices.Compact(slices.Clone(statuses))) == len(statuses),
		"%s %s handshake statuses must be sorted and unique: %v", method, path, statuses)
	contentType := requireString(t, response["contentType"], "async handshake content type")

	switch transport {
	case "sse":
		responses := requireMap(t, operation["responses"], "async operation responses")
		for _, status := range statuses {
			success := requireMap(t, responses[status], "SSE handshake response "+status)
			if ref, ok := success["$ref"].(string); ok {
				require.True(t, refExists(spec, ref), "SSE %s %s response %s ref %q", method, path, status, ref)
				continue
			}
			content := requireMap(t, success["content"], "SSE handshake content "+status)
			require.Contains(t, content, "text/event-stream", "SSE %s %s response %s must document the event stream", method, path, status)
		}
		require.Equal(t, "text/event-stream", contentType, "SSE %s %s must publish text/event-stream", method, path)
	case "websocket":
		require.Equal(t, []string{"101"}, statuses, "WebSocket %s %s must publish a 101 handshake", method, path)
		require.Equal(t, "", contentType, "WebSocket %s %s must not publish a handshake content type", method, path)
	default:
		t.Fatalf("operation %s %s has unknown async transport %q", method, path, transport)
	}
}

func walkRefs(node any, visit func(string)) {
	switch actual := node.(type) {
	case map[string]any:
		for key, value := range actual {
			if key == "$ref" {
				ref, ok := value.(string)
				if !ok {
					continue
				}
				visit(ref)
				continue
			}
			walkRefs(value, visit)
		}
	case []any:
		for _, value := range actual {
			walkRefs(value, visit)
		}
	}
}

func refExists(spec map[string]any, ref string) bool {
	if !strings.HasPrefix(ref, "#/") {
		return false
	}
	current := any(spec)
	for _, rawToken := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
		token := strings.ReplaceAll(strings.ReplaceAll(rawToken, "~1", "/"), "~0", "~")
		next, ok := current.(map[string]any)
		if !ok {
			return false
		}
		current, ok = next[token]
		if !ok {
			return false
		}
	}
	return true
}

func requireComponentSchema(t *testing.T, spec map[string]any, name string) map[string]any {
	t.Helper()
	components := requireMap(t, spec["components"], "components")
	schemas := requireMap(t, components["schemas"], "components.schemas")
	schema, ok := schemas[name]
	require.Truef(t, ok, "missing schema component %q", name)
	return requireMap(t, schema, "schema component")
}

func requireComponentResponse(t *testing.T, spec map[string]any, name string) map[string]any {
	t.Helper()
	components := requireMap(t, spec["components"], "components")
	responses := requireMap(t, components["responses"], "components.responses")
	response, ok := responses[name]
	require.Truef(t, ok, "missing response component %q", name)
	return requireMap(t, response, "response component")
}

func requireOperation(t *testing.T, spec map[string]any, path string, method string) map[string]any {
	t.Helper()

	paths := requireMap(t, spec["paths"], "paths")
	pathItem := requireMap(t, paths[path], "path item")
	return requireMap(t, pathItem[method], "operation")
}

func requireOperationSecurity(t *testing.T, operation map[string]any, schemeName string) {
	t.Helper()

	security := requireSlice(t, operation["security"], "operation security")
	require.NotEmpty(t, security)
	found := false
	for _, raw := range security {
		requirement := requireMap(t, raw, "security requirement")
		if _, ok := requirement[schemeName]; ok {
			found = true
			break
		}
	}
	require.Truef(t, found, "operation security missing scheme %q", schemeName)
}

func requireOperationParameter(t *testing.T, spec map[string]any, operation map[string]any, name string, in string) {
	t.Helper()

	parameters := requireSlice(t, operation["parameters"], "operation parameters")
	for _, raw := range parameters {
		parameter := requireMap(t, raw, "parameter")
		if ref, ok := parameter["$ref"].(string); ok {
			parameter = resolveRefMap(t, spec, ref)
		}
		if requireString(t, parameter["name"], "parameter name") != name {
			continue
		}
		require.Equal(t, in, requireString(t, parameter["in"], "parameter in"))
		return
	}
	t.Fatalf("operation missing %s parameter %q", in, name)
}

func resolveRefMap(t *testing.T, spec map[string]any, ref string) map[string]any {
	t.Helper()

	if !strings.HasPrefix(ref, "#/") {
		t.Fatalf("unsupported external ref %q", ref)
	}
	current := any(spec)
	for _, rawToken := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
		token := strings.ReplaceAll(strings.ReplaceAll(rawToken, "~1", "/"), "~0", "~")
		current = requireMap(t, current, "ref segment")[token]
	}
	return requireMap(t, current, "resolved ref")
}

func requireMap(t *testing.T, value any, label string) map[string]any {
	t.Helper()
	mapped, ok := value.(map[string]any)
	require.Truef(t, ok, "%s should be a map, got %T", label, value)
	return mapped
}

func requireSlice(t *testing.T, value any, label string) []any {
	t.Helper()
	items, ok := value.([]any)
	require.Truef(t, ok, "%s should be a slice, got %T", label, value)
	return items
}

func requireString(t *testing.T, value any, label string) string {
	t.Helper()
	str, ok := value.(string)
	require.Truef(t, ok, "%s should be a string, got %T", label, value)
	return str
}

func isHTTPOperation(method string) bool {
	switch strings.ToLower(method) {
	case "get", "put", "post", "delete", "options", "head", "patch", "trace":
		return true
	default:
		return false
	}
}
