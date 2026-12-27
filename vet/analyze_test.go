package vet

import (
	"bytes"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"testing"

	externalsarif "github.com/owenrumney/go-sarif/v3/pkg/report/v210/sarif"
	"github.com/stretchr/testify/require"

	"github.com/CaliLuke/loom/codegen"
	"github.com/CaliLuke/loom/eval"
	"github.com/CaliLuke/loom/expr"
	"github.com/CaliLuke/loom/internal/designfingerprint"
)

func TestAnalyzeHTTPErrorSemantics(t *testing.T) {
	service := &expr.ServiceExpr{Name: "widgets"}
	method := &expr.MethodExpr{Name: "show", Service: service}
	endpoint := &expr.HTTPEndpointExpr{MethodExpr: method}
	httpService := &expr.HTTPServiceExpr{ServiceExpr: service, HTTPEndpoints: []*expr.HTTPEndpointExpr{endpoint}}
	endpoint.Service = httpService
	internal := httpError("internal", 500, nil, nil)
	unavailable := httpError("unavailable", 503, expr.MetaExpr{"loom:error:fault": nil}, nil)
	limited := httpError("limited", 429, expr.MetaExpr{"loom:error:temporary": nil}, nil)
	suppressed := httpError("suppressed", 502, expr.MetaExpr{SuppressionMeta: []string{"all"}}, nil)
	hinted := httpError(
		"hinted",
		503,
		expr.MetaExpr{"loom:error:fault": nil},
		&expr.ErrorRemedyExpr{RetryHint: "Retry after the dependency recovers."},
	)
	endpoint.HTTPErrors = []*expr.HTTPErrorExpr{internal, unavailable, limited, suppressed, hinted}
	duplicateEndpoint := &expr.HTTPEndpointExpr{
		MethodExpr: &expr.MethodExpr{Name: "list", Service: service},
		Service:    httpService,
		HTTPErrors: []*expr.HTTPErrorExpr{internal, unavailable},
	}
	httpService.HTTPEndpoints = append(httpService.HTTPEndpoints, duplicateEndpoint)
	root := &expr.RootExpr{
		API:      &expr.APIExpr{HTTP: &expr.HTTPExpr{Services: []*expr.HTTPServiceExpr{httpService}}},
		Services: []*expr.ServiceExpr{service},
		Errors:   []*expr.ErrorExpr{internal.ErrorExpr, unavailable.ErrorExpr, limited.ErrorExpr, suppressed.ErrorExpr, hinted.ErrorExpr},
	}

	var report Report
	analyzeHTTPErrorSemantics(root, &report)

	require.Equal(t, []Diagnostic{
		{
			Rule:     RuleRetryableError,
			Severity: SeverityError,
			Message:  "HTTP 503 error \"unavailable\" must declare Temporary(), a Retry-After response header, or Remedy(func() {\n    RetryHint(\"...\")\n})",
			Location: Location{Path: "api.error.unavailable"},
		},
	}, report.Diagnostics)
}

func TestAnalyzeAttributeSemantics(t *testing.T) {
	emailType := &expr.UserTypeExpr{
		TypeName: "Email",
		AttributeExpr: &expr.AttributeExpr{
			Type:       expr.String,
			Validation: &expr.ValidationExpr{Format: expr.FormatEmail},
		},
	}
	object := expr.Object{
		&expr.NamedAttributeExpr{Name: "track", Attribute: &expr.AttributeExpr{Type: expr.Int, Description: "1-based track index."}},
		&expr.NamedAttributeExpr{Name: "offset", Attribute: &expr.AttributeExpr{Type: expr.Int, Description: "Zero-based offset."}},
		&expr.NamedAttributeExpr{Name: "confidence", Attribute: &expr.AttributeExpr{Type: expr.Float64, Description: "Normalized confidence."}},
		&expr.NamedAttributeExpr{Name: "callback_url", Attribute: &expr.AttributeExpr{Type: expr.String, Description: "Callback URL."}},
		&expr.NamedAttributeExpr{Name: "validated_email", Attribute: &expr.AttributeExpr{Type: emailType, Description: "Email address."}},
		&expr.NamedAttributeExpr{Name: "denormalized_count", Attribute: &expr.AttributeExpr{Type: expr.Int, Description: "Denormalized count."}},
		&expr.NamedAttributeExpr{Name: "bounded", Attribute: &expr.AttributeExpr{
			Type:        expr.Int,
			Description: "Value from 2 to 4.",
			Validation:  &expr.ValidationExpr{Minimum: boundForTest(2.0), Maximum: boundForTest(4.0)},
		}},
		&expr.NamedAttributeExpr{Name: "ignored_url", Attribute: &expr.AttributeExpr{
			Type:        expr.String,
			Description: "Optional URL sentinel.",
			Meta:        expr.MetaExpr{SuppressionMeta: []string{RuleStringFormat}},
		}},
	}
	errorObject := expr.Object{
		&expr.NamedAttributeExpr{Name: "callback_url", Attribute: &expr.AttributeExpr{Type: expr.String, Description: "Callback URL."}},
	}
	inlineError := &expr.ErrorExpr{
		Name:          "callback_failed",
		AttributeExpr: &expr.AttributeExpr{Type: &errorObject},
	}
	root := &expr.RootExpr{
		Types: []expr.UserType{
			emailType,
			&expr.UserTypeExpr{
				TypeName:      "Metrics",
				AttributeExpr: &expr.AttributeExpr{Type: &object},
			},
		},
		Errors: []*expr.ErrorExpr{inlineError},
	}

	var report Report
	analyzeAttributeSemantics(root, &report)

	require.ElementsMatch(t, []string{
		RuleDescriptionMinimum + ":type.Metrics.track",
		RuleDescriptionMinimum + ":type.Metrics.offset",
		RuleNormalizedRange + ":type.Metrics.confidence",
		RuleStringFormat + ":type.Metrics.callback_url",
		RuleStringFormat + ":api.error.callback_failed.callback_url",
	}, diagnosticKeys(report.Diagnostics))
}

func TestAnalyzeDescriptionBounds(t *testing.T) {
	const large = "ID from 9007199254740993 to 9007199254740995"
	for _, tc := range []struct {
		name, description string
		kind              expr.DataType
		validation        expr.ValidationExpr
		wantRule          string
	}{
		{"exact", large, expr.UInt64, expr.ValidationExpr{Minimum: boundForTest("9007199254740993"), Maximum: boundForTest("9007199254740995")}, ""},
		{"weak minimum", large, expr.UInt64, expr.ValidationExpr{Minimum: boundForTest("9007199254740992"), Maximum: boundForTest("9007199254740995")}, RuleDescriptionRange},
		{"weak maximum", large, expr.UInt64, expr.ValidationExpr{Minimum: boundForTest("9007199254740993"), Maximum: boundForTest("9007199254740996")}, RuleDescriptionRange},
		{"decimal", "Ratio from 0.1 to 0.3", expr.Float64, expr.ValidationExpr{ExclusiveMinimum: boundForTest("0.1"), ExclusiveMaximum: boundForTest("0.3")}, ""},
		{"one warning", "Normalized from 0.0 to 1.00", expr.Float64, expr.ValidationExpr{}, RuleNormalizedRange},
		{"integer successor", "1-based", expr.Int, expr.ValidationExpr{ExclusiveMinimum: boundForTest(0)}, ""},
		{"fractional gap", "1-based", expr.Float64, expr.ValidationExpr{ExclusiveMinimum: boundForTest(0)}, RuleDescriptionMinimum},
	} {
		t.Run(tc.name, func(t *testing.T) {
			attr := &expr.AttributeExpr{Type: tc.kind, Description: tc.description, Validation: &tc.validation}
			var report Report
			analyzeAttributeDescription("field", "field", attr, &report)
			if tc.wantRule == "" {
				require.Empty(t, report.Diagnostics)
				return
			}
			require.Equal(t, []string{tc.wantRule + ":field"}, diagnosticKeys(report.Diagnostics))
		})
	}
}

func TestAnalyzeRecommendsURIReferenceForRelativeURL(t *testing.T) {
	uriType := &expr.UserTypeExpr{
		TypeName: "URI",
		AttributeExpr: &expr.AttributeExpr{
			Type:       expr.String,
			Validation: &expr.ValidationExpr{Format: expr.FormatURI},
		},
	}
	object := expr.Object{
		&expr.NamedAttributeExpr{Name: "download_url", Attribute: &expr.AttributeExpr{
			Type:        expr.String,
			Description: "Relative local download URL.",
		}},
		&expr.NamedAttributeExpr{Name: "preview_uri", Attribute: &expr.AttributeExpr{
			Type:        expr.String,
			Description: "Relative URI.",
			Validation:  &expr.ValidationExpr{Format: expr.FormatURI},
		}},
		&expr.NamedAttributeExpr{Name: "asset_url", Attribute: &expr.AttributeExpr{
			Type:        uriType,
			Description: "Relative asset URL.",
			Validation:  &expr.ValidationExpr{Pattern: "^/"},
		}},
		&expr.NamedAttributeExpr{Name: "pattern_url", Attribute: &expr.AttributeExpr{
			Type:        expr.String,
			Description: "Relative URL.",
			Validation:  &expr.ValidationExpr{Pattern: "^/"},
		}},
		&expr.NamedAttributeExpr{Name: "reference_url", Attribute: &expr.AttributeExpr{
			Type:        expr.String,
			Description: "Relative URL.",
			Validation:  &expr.ValidationExpr{Format: expr.FormatURIReference},
		}},
		&expr.NamedAttributeExpr{Name: "mixed_uri", Attribute: &expr.AttributeExpr{
			Type:        expr.String,
			Description: "Relative URI.",
			Validation: &expr.ValidationExpr{FormatClauses: []expr.ValidationFormat{
				expr.FormatURIReference,
				expr.FormatURI,
			}},
		}},
	}
	root := &expr.RootExpr{Types: []expr.UserType{
		uriType,
		&expr.UserTypeExpr{TypeName: "Download", AttributeExpr: &expr.AttributeExpr{Type: &object}},
	}}

	var report Report
	analyzeAttributeSemantics(root, &report)

	diagnostics := diagnosticsForRule(report.Diagnostics, RuleStringFormat)
	require.Len(t, diagnostics, 4)
	messages := make(map[string]string, len(diagnostics))
	for _, diagnostic := range diagnostics {
		messages[diagnostic.Location.Path] = diagnostic.Message
	}
	require.Equal(t, "relative URL string has no validation; use Format(FormatURIReference) or a Pattern", messages["type.Download.download_url"])
	require.Equal(t, "relative URI string uses Format(FormatURI); use Format(FormatURIReference) for relative references", messages["type.Download.preview_uri"])
	require.Equal(t, "relative URL string uses Format(FormatURI); use Format(FormatURIReference) for relative references", messages["type.Download.asset_url"])
	require.Equal(t, "relative URI string uses Format(FormatURI); use Format(FormatURIReference) for relative references", messages["type.Download.mixed_uri"])

	recommendation, ok := untypedScalarRecommendation("download_url", "relative local download url")
	require.True(t, ok)
	require.Equal(t, scalarRecommendation{"URI reference", "String with Format(FormatURIReference)"}, recommendation)
}

func TestStringValidationRecognizesExplicitClauseCarriers(t *testing.T) {
	require.True(t, hasStringValidation(&expr.AttributeExpr{
		Type:       expr.String,
		Validation: &expr.ValidationExpr{PatternClauses: []string{"^/"}},
	}))
	attribute := &expr.AttributeExpr{
		Type:       expr.String,
		Validation: &expr.ValidationExpr{FormatClauses: []expr.ValidationFormat{expr.FormatURIReference, expr.FormatURI}},
	}
	require.True(t, hasStringValidation(attribute))
	require.True(t, hasStringFormat(attribute, expr.FormatURI))
	require.True(t, hasStringFormat(attribute, expr.FormatURIReference))
	named := &expr.UserTypeExpr{TypeName: "URI", AttributeExpr: &expr.AttributeExpr{
		Type:       expr.String,
		Validation: &expr.ValidationExpr{Format: expr.FormatURI},
	}}
	require.True(t, hasStringFormat(&expr.AttributeExpr{
		Type:       named,
		Validation: &expr.ValidationExpr{Format: expr.FormatURIReference},
	}, expr.FormatURI))
}

func TestAnalyzeModuleFindsTypedMuxRoutes(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "go.mod"), "module example.com/service\n\ngo 1.27.0\n\nrequire github.com/CaliLuke/loom v1.2.3\nreplace github.com/CaliLuke/loom => ./.loomstub\n")
	writeTestFile(t, filepath.Join(root, ".loomstub", "go.mod"), "module github.com/CaliLuke/loom\n\ngo 1.27.0\n")
	writeTestFile(t, filepath.Join(root, ".loomstub", "http", "http.go"), `package http

import "net/http"

type Muxer interface {
	Handle(string, string, http.HandlerFunc)
}

type ResolverMuxer interface {
	Muxer
}

type mux struct{}

func (*mux) Handle(string, string, http.HandlerFunc) {}

func NewMuxer() ResolverMuxer { return &mux{} }
`)
	writeTestFile(t, filepath.Join(root, "router.go"), `package service

import (
	"net/http"

	loomhttp "github.com/CaliLuke/loom/http"
)

type otherMux struct{}

func (otherMux) Handle(string, string, http.HandlerFunc) {}

func otherRouter() otherMux { return otherMux{} }

func muxHelper() loomhttp.Muxer { return loomhttp.NewMuxer() }

type routeHolder struct {
	Mux loomhttp.Muxer
}

func routes() {
	mux := loomhttp.NewMuxer()
	mux.Handle("GET", "/manual", nil)
	{
		mux := otherRouter()
		mux.Handle("GET", "/not-loom", nil)
	}
	mux.Handle("GET", "/after-shadow", nil)
	var typed loomhttp.Muxer
	typed.Handle("GET", "/typed", nil)
	muxHelper().Handle("GET", "/helper", nil)
	holder := routeHolder{Mux: loomhttp.NewMuxer()}
	holder.Mux.Handle("GET", "/field", nil)
	//loom:vet ignore route-outside-design -- intentional probe
	mux.Handle("GET", "/probe", nil)
}
`)
	writeTestFile(t, filepath.Join(root, "broken.go"), `package service

var _ = missingSymbol
`)
	writeTestFile(t, filepath.Join(root, "generated.go"), `// Code generated by Loom, DO NOT EDIT.
package service

import loomhttp "github.com/CaliLuke/loom/http"

func mount(mux loomhttp.Muxer) { mux.Handle("GET", "/generated", nil) }
`)
	writeTestFile(t, filepath.Join(root, "nested", "go.mod"), "module example.com/nested\n\nrequire github.com/CaliLuke/loom v9.9.9\n")
	writeTestFile(t, filepath.Join(root, "nested", "gen", "loom.json"), `{"loom_version":"v0.0.1"}`)
	writeTestFile(t, filepath.Join(root, "nested", "router.go"), `package nested

import loomhttp "github.com/CaliLuke/loom/http"

func routes() {
	mux := loomhttp.NewMuxer()
	mux.Handle("GET", "/nested", nil)
}
`)

	diagnostics, err := analyzeModule(root)
	require.NoError(t, err)
	require.Len(t, diagnostics, 5)
	routeMessages := make([]string, 0, 5)
	for _, diagnostic := range diagnostics {
		require.Equal(t, RuleRouteOutsideDesign, diagnostic.Rule)
		routeMessages = append(routeMessages, diagnostic.Message)
	}
	require.ElementsMatch(t, []string{
		"route GET /manual is registered directly on a Loom mux; declare and mount it through the design",
		"route GET /after-shadow is registered directly on a Loom mux; declare and mount it through the design",
		"route GET /typed is registered directly on a Loom mux; declare and mount it through the design",
		"route GET /helper is registered directly on a Loom mux; declare and mount it through the design",
		"route GET /field is registered directly on a Loom mux; declare and mount it through the design",
	}, routeMessages)
}

func TestAnalyzeModuleReportsUnanalyzablePackage(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "go.mod"), "module example.com/service\n\ngo 1.27.0\n")
	writeTestFile(t, filepath.Join(root, "service.go"), "package service\n")
	writeTestFile(t, filepath.Join(root, "broken", "broken.go"), "package broken\n\nfunc invalid(\n")

	diagnostics, err := analyzeModule(root)

	require.NoError(t, err)
	require.Len(t, diagnostics, 1)
	require.Equal(t, RuleVetAnalysisIncomplete, diagnostics[0].Rule)
	require.Equal(t, SeverityError, diagnostics[0].Severity)
	require.Equal(t, "broken/broken.go", diagnostics[0].Location.Path)
	require.Contains(t, diagnostics[0].Message, "example.com/service/broken")
	require.Contains(t, diagnostics[0].Message, "expected ')'")

	report := Report{Diagnostics: diagnostics}
	for _, format := range []Format{FormatText, FormatJSON, FormatSARIF} {
		var output bytes.Buffer
		require.NoError(t, WriteReport(&output, report, format))
		require.Contains(t, output.String(), "vet-analysis-incomplete")
	}
}

func TestAnalyzeReportsDuplicateAndDesignConflictingRoutes(t *testing.T) {
	root := t.TempDir()
	writeMountHandlerTestModule(t, root, `func routes() {
	mux := loomhttp.NewMuxer()
	mux.Handle("GET", "/duplicate", nil)
	mux.Handle("GET", "/duplicate", nil)
	mux.Handle("POST", "/designed", nil)
	method := "POST"
	mux.Handle(method, "/designed", nil)
	//loom:vet ignore duplicate-route-registration -- exercised by another router in production
	mux.Handle("GET", "/suppressed", nil)
	//loom:vet ignore duplicate-route-registration -- exercised by another router in production
	mux.Handle("GET", "/suppressed", nil)
}
`)
	writeTestFile(t, filepath.Join(root, "generated.go"), `// Code generated by Loom, DO NOT EDIT.
package service

import loomhttp "github.com/CaliLuke/loom/http"

func generatedRoutes() {
	mux := loomhttp.NewMuxer()
	mux.Handle("POST", "/designed", nil)
}
`)
	design := designRootWithHTTPRoute("create", "POST", "/designed")

	report, err := Analyze([]eval.Root{design}, root, "example.com/service/design")

	require.NoError(t, err)
	duplicates := diagnosticsForRule(report.Diagnostics, RuleDuplicateRouteRegistration)
	require.Len(t, duplicates, 2)
	require.NotEqual(t, duplicates[0].Location.Line, duplicates[1].Location.Line)
	for _, diagnostic := range duplicates {
		require.Contains(t, diagnostic.Message, "GET /duplicate")
		require.Contains(t, diagnostic.Message, "router.go")
	}
	conflicts := diagnosticsForRule(report.Diagnostics, RuleRouteConflictWithDesign)
	require.Len(t, conflicts, 1)
	require.Contains(t, conflicts[0].Message, "POST /designed")
	require.Contains(t, conflicts[0].Message, "widgets.create")
	require.Equal(t, "router.go", conflicts[0].Location.Path)

	for _, format := range []Format{FormatText, FormatJSON, FormatSARIF} {
		var output bytes.Buffer
		require.NoError(t, WriteReport(&output, report, format))
		require.Contains(t, output.String(), "duplicate-route-registration")
		require.Contains(t, output.String(), "route-conflict-with-design")
	}
}

func TestAnalyzeRouteConflictSuppression(t *testing.T) {
	root := t.TempDir()
	writeMountHandlerTestModule(t, root, `func routes() {
	mux := loomhttp.NewMuxer()
	//loom:vet ignore route-conflict-with-design -- deliberate shadow probe
	mux.Handle("POST", "/designed", nil)
}
`)
	design := designRootWithHTTPRoute("create", "POST", "/designed")

	report, err := Analyze([]eval.Root{design}, root, "example.com/service/design")

	require.NoError(t, err)
	require.Empty(t, diagnosticsForRule(report.Diagnostics, RuleRouteConflictWithDesign))
	require.Len(t, diagnosticsForRule(report.Diagnostics, RuleRouteOutsideDesign), 1)
}

func TestAnalyzeModuleIgnoresUnanalyzableDependency(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "go.mod"), "module example.com/service\n\ngo 1.27.0\n\nrequire example.com/broken v0.0.0\nreplace example.com/broken => ./dependency\n")
	writeTestFile(t, filepath.Join(root, "service.go"), "package service\n\nimport _ \"example.com/broken\"\n")
	writeTestFile(t, filepath.Join(root, "dependency", "go.mod"), "module example.com/broken\n\ngo 1.27.0\n")
	writeTestFile(t, filepath.Join(root, "dependency", "broken.go"), "package broken\n\nfunc invalid(\n")

	diagnostics, err := analyzeModule(root)

	require.NoError(t, err)
	require.Empty(t, diagnostics)
}

func TestAnalyzeModuleFindsTypedMuxMountHandler(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		want       string
		wantLength int
	}{
		{
			name: "literal method and path through aliased import",
			source: `func routes() {
	mux := loomhttp.NewMuxer()
	loomhttp.MountHandler(mux, "POST", "/mounted", nil)
}
`,
			want:       "route POST /mounted is registered directly on a Loom mux; declare and mount it through the design",
			wantLength: 1,
		},
		{
			name: "standard library method constant",
			source: `func routes() {
	mux := loomhttp.NewMuxer()
	loomhttp.MountHandler(mux, http.MethodHead, "/mounted-head", nil)
}
`,
			want:       "route HEAD /mounted-head is registered directly on a Loom mux; declare and mount it through the design",
			wantLength: 1,
		},
		{
			name: "dynamic method and path",
			source: `func routes() {
	mux := loomhttp.NewMuxer()
	method := strings.ToUpper("PATCH")
	path := "/dynamic"
	loomhttp.MountHandler(mux, method, path, nil)
}
`,
			want:       "route is registered directly on a Loom mux; declare and mount it through the design",
			wantLength: 1,
		},
		{
			name: "generated file",
			source: `// Code generated by Loom, DO NOT EDIT.
func routes() {
	loomhttp.MountHandler(loomhttp.NewMuxer(), "GET", "/generated", nil)
}
`,
			wantLength: 0,
		},
		{
			name: "source suppression",
			source: `func routes() {
	mux := loomhttp.NewMuxer()
	//loom:vet ignore route-outside-design -- intentional probe
	loomhttp.MountHandler(mux, "OPTIONS", "/probe", nil)
}
`,
			wantLength: 0,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeMountHandlerTestModule(t, root, test.source)

			diagnostics, err := analyzeModule(root)

			require.NoError(t, err)
			require.Len(t, diagnostics, test.wantLength)
			if test.wantLength == 1 {
				require.Equal(t, test.want, diagnostics[0].Message)
			}
		})
	}
}

func TestAnalyzeGeneratedVersionsFindsSkew(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "go.mod"), "module example.com/service\n\nrequire github.com/CaliLuke/loom v1.2.3\n")
	writeTestFile(t, filepath.Join(root, "gen", "loom.json"), `{"loom_version":"v1.2.2"}`)

	diagnostics, err := analyzeGeneratedVersions(root)

	require.NoError(t, err)
	require.Equal(t, []string{RuleGeneratedVersionSkew + ":gen/loom.json"}, diagnosticKeys(diagnostics))
}

func TestAnalyzeGeneratedDesignFindsSkewAndRegenerationClearsIt(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "go.mod"), "module example.com/service\n\nrequire github.com/CaliLuke/loom v1.2.3\nreplace github.com/CaliLuke/loom => ../loom\n")
	design := designRootWithHTTPRoute("show", "GET", "/widgets/{id}")
	digest, err := designfingerprint.Digest(designfingerprint.Design{Package: "example.com/service/design", Roots: []eval.Root{design}}, "gen", "example.com/service/gen", codegen.DesignVersion)
	require.NoError(t, err)
	writeTestFile(t, filepath.Join(root, "gen", "loom.json"), `{"loom_version":"v1.2.3","design_package":"example.com/service/design","design_digest":"`+digest+`"}`)

	diagnostics, err := analyzeGeneratedManifests(root, &designfingerprint.Design{Package: "example.com/service/design", Roots: []eval.Root{design}})
	require.NoError(t, err)
	require.Empty(t, diagnostics)

	design.API.HTTP.Services[0].HTTPEndpoints[0].Routes[0].Path = "/inventory/{id}"
	diagnostics, err = analyzeGeneratedManifests(root, &designfingerprint.Design{Package: "example.com/service/design", Roots: []eval.Root{design}})
	require.NoError(t, err)
	require.Equal(t, []string{RuleGeneratedDesignSkew + ":gen/loom.json"}, diagnosticKeys(diagnostics))
	require.Contains(t, diagnostics[0].Message, "run loom gen")
	for _, format := range []Format{FormatText, FormatJSON, FormatSARIF} {
		var output bytes.Buffer
		require.NoError(t, WriteReport(&output, Report{Diagnostics: diagnostics}, format))
		require.Contains(t, output.String(), RuleGeneratedDesignSkew)
	}

	digest, err = designfingerprint.Digest(designfingerprint.Design{Package: "example.com/service/design", Roots: []eval.Root{design}}, "gen", "example.com/service/gen", codegen.DesignVersion)
	require.NoError(t, err)
	writeTestFile(t, filepath.Join(root, "gen", "loom.json"), `{"loom_version":"v1.2.3","design_package":"example.com/service/design","design_digest":"`+digest+`"}`)
	diagnostics, err = analyzeGeneratedManifests(root, &designfingerprint.Design{Package: "example.com/service/design", Roots: []eval.Root{design}})
	require.NoError(t, err)
	require.Empty(t, diagnostics)
}

func TestAnalyzeGeneratedDesignReportsLegacyManifest(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "go.mod"), "module example.com/service\n\nrequire github.com/CaliLuke/loom v1.2.3\nreplace github.com/CaliLuke/loom => ../loom\n")
	writeTestFile(t, filepath.Join(root, "gen", "loom.json"), `{"loom_version":"v1.2.3"}`)

	diagnostics, err := analyzeGeneratedManifests(root, &designfingerprint.Design{Package: "example.com/service/design", Roots: []eval.Root{designRootWithHTTPRoute("show", "GET", "/widgets/{id}")}})

	require.NoError(t, err)
	require.Equal(t, []string{RuleGeneratedDesignSkew + ":gen/loom.json"}, diagnosticKeys(diagnostics))
	require.Contains(t, diagnostics[0].Message, "incomplete provenance")
}

func TestAnalyzeGeneratedDesignHonorsAPISuppression(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "go.mod"), "module example.com/service\n\nrequire github.com/CaliLuke/loom v1.2.3\nreplace github.com/CaliLuke/loom => ../loom\n")
	writeTestFile(t, filepath.Join(root, "gen", "loom.json"), `{"loom_version":"v1.2.3","design_package":"example.com/service/design","design_digest":"stale"}`)
	design := designRootWithHTTPRoute("show", "GET", "/widgets/{id}")
	design.API.Meta = expr.MetaExpr{SuppressionMeta: {RuleGeneratedDesignSkew}}

	diagnostics, err := analyzeGeneratedManifests(root, &designfingerprint.Design{Package: "example.com/service/design", Roots: []eval.Root{design}})

	require.NoError(t, err)
	require.Empty(t, diagnostics)
}

func TestAnalyzeGeneratedVersionsSkipsLocalReplace(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "go.mod"), "module example.com/service\n\nrequire github.com/CaliLuke/loom v1.2.3\nreplace github.com/CaliLuke/loom => ../loom\n")
	writeTestFile(t, filepath.Join(root, "gen", "loom.json"), `{"loom_version":"v1.9.0"}`)

	diagnostics, err := analyzeGeneratedVersions(root)

	require.NoError(t, err)
	require.Empty(t, diagnostics)
}

func TestAnalyzeGeneratedVersionsResolvesSelectedRequirement(t *testing.T) {
	tests := []struct {
		name     string
		goMod    string
		manifest string
	}{
		{
			name:     "pseudo-version is not comparable",
			goMod:    "module example.com/service\n\nrequire github.com/CaliLuke/loom v0.0.0-20260824010101-abcdefabcdef\n",
			manifest: "v1.8.0",
		},
		{
			name:     "unselected version replacement is ignored",
			goMod:    "module example.com/service\n\nrequire github.com/CaliLuke/loom v1.3.0\nreplace github.com/CaliLuke/loom v1.2.0 => ../loom-old\n",
			manifest: "v1.3.0",
		},
		{
			name:     "selected version replacement is used",
			goMod:    "module example.com/service\n\nrequire github.com/CaliLuke/loom v1.3.0\nreplace github.com/CaliLuke/loom v1.3.0 => example.com/loom-fork v1.4.0\n",
			manifest: "v1.4.0",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "go.mod"), test.goMod)
			writeTestFile(t, filepath.Join(root, "gen", "loom.json"), `{"loom_version":"`+test.manifest+`"}`)

			diagnostics, err := analyzeGeneratedVersions(root)

			require.NoError(t, err)
			require.Empty(t, diagnostics)
		})
	}
}

func TestWriteReportFormats(t *testing.T) {
	report := Report{Diagnostics: []Diagnostic{{
		Rule:     RuleRouteOutsideDesign,
		Severity: SeverityError,
		Message:  "manual route",
		Location: Location{Path: "router.go", Line: 12, Column: 3},
	}}}

	var text bytes.Buffer
	require.NoError(t, WriteReport(&text, report, FormatText))
	require.Equal(t, "router.go:12:3: error[route-outside-design]: manual route\n", text.String())

	var jsonOutput bytes.Buffer
	require.NoError(t, WriteReport(&jsonOutput, report, FormatJSON))
	var decoded Report
	require.NoError(t, json.Unmarshal(jsonOutput.Bytes(), &decoded))
	require.Equal(t, report, decoded)

	var emptyJSON bytes.Buffer
	require.NoError(t, WriteReport(&emptyJSON, Report{}, FormatJSON))
	require.JSONEq(t, `{"diagnostics":[]}`, emptyJSON.String())

	var sarifOutput bytes.Buffer
	require.NoError(t, WriteReport(&sarifOutput, report, FormatSARIF))
	var sarif sarifLog
	require.NoError(t, json.Unmarshal(sarifOutput.Bytes(), &sarif))
	require.Equal(t, "2.1.0", sarif.Version)
	require.Equal(t, "router.go", sarif.Runs[0].Results[0].Locations[0].PhysicalLocation.ArtifactLocation.URI)
	externalSourceReport, err := externalsarif.FromBytes(sarifOutput.Bytes())
	require.NoError(t, err)
	require.NoError(t, externalSourceReport.Validate())

	graphReport := Report{Diagnostics: []Diagnostic{{
		Rule:     RuleRetryableError,
		Severity: SeverityError,
		Message:  "missing retry metadata",
		Location: Location{Path: "api.error.unavailable"},
	}}}
	var graphSARIFOutput bytes.Buffer
	require.NoError(t, WriteReport(&graphSARIFOutput, graphReport, FormatSARIF))
	var graphSARIF sarifLog
	require.NoError(t, json.Unmarshal(graphSARIFOutput.Bytes(), &graphSARIF))
	require.Equal(t, "api.error.unavailable", graphSARIF.Runs[0].Results[0].Locations[0].LogicalLocations[0].FullyQualifiedName)
	externalGraphReport, err := externalsarif.FromBytes(graphSARIFOutput.Bytes())
	require.NoError(t, err)
	require.NoError(t, externalGraphReport.Validate())
}

func httpError(name string, status int, meta expr.MetaExpr, remedy *expr.ErrorRemedyExpr) *expr.HTTPErrorExpr {
	errorExpr := &expr.ErrorExpr{
		Name: name,
		AttributeExpr: &expr.AttributeExpr{
			Type: expr.ErrorResult,
			Meta: meta,
		},
		Remedy: remedy,
	}
	return &expr.HTTPErrorExpr{
		ErrorExpr: errorExpr,
		Name:      name,
		Response:  &expr.HTTPResponseExpr{Status: expr.HTTPStatusSelector{Code: status}},
	}
}

func diagnosticKeys(diagnostics []Diagnostic) []string {
	keys := make([]string, 0, len(diagnostics))
	for _, diagnostic := range diagnostics {
		keys = append(keys, diagnostic.Rule+":"+diagnostic.Location.Path)
	}
	return keys
}

func diagnosticsForRule(diagnostics []Diagnostic, rule string) []Diagnostic {
	matching := make([]Diagnostic, 0, len(diagnostics))
	for _, diagnostic := range diagnostics {
		if diagnostic.Rule == rule {
			matching = append(matching, diagnostic)
		}
	}
	return matching
}

func designRootWithHTTPRoute(methodName, method, path string) *expr.RootExpr {
	service := &expr.ServiceExpr{Name: "widgets"}
	methodExpr := &expr.MethodExpr{Name: methodName, Service: service}
	httpRoot := &expr.HTTPExpr{}
	httpService := &expr.HTTPServiceExpr{Root: httpRoot, ServiceExpr: service}
	endpoint := &expr.HTTPEndpointExpr{MethodExpr: methodExpr, Service: httpService}
	endpoint.Routes = []*expr.RouteExpr{{Method: method, Path: path, Endpoint: endpoint}}
	httpService.HTTPEndpoints = []*expr.HTTPEndpointExpr{endpoint}
	httpRoot.Services = []*expr.HTTPServiceExpr{httpService}
	return &expr.RootExpr{
		API:      &expr.APIExpr{HTTP: httpRoot},
		Services: []*expr.ServiceExpr{service},
	}
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}

func writeMountHandlerTestModule(t *testing.T, root, source string) {
	t.Helper()
	writeTestFile(t, filepath.Join(root, "go.mod"), "module example.com/service\n\ngo 1.27.0\n\nrequire github.com/CaliLuke/loom v1.2.3\nreplace github.com/CaliLuke/loom => ./.loomstub\n")
	writeTestFile(t, filepath.Join(root, ".loomstub", "go.mod"), "module github.com/CaliLuke/loom\n\ngo 1.27.0\n")
	writeTestFile(t, filepath.Join(root, ".loomstub", "http", "http.go"), `package http

import "net/http"

type Muxer interface {
	Handle(string, string, http.HandlerFunc)
}

type mux struct{}

func (*mux) Handle(string, string, http.HandlerFunc) {}

func NewMuxer() Muxer { return &mux{} }

func MountHandler(mux Muxer, method, pattern string, handler http.Handler) {
	mux.Handle(method, pattern, handler.ServeHTTP)
}
`)
	writeTestFile(t, filepath.Join(root, "router.go"), `package service

import (
	"net/http"
	"strings"

	loomhttp "github.com/CaliLuke/loom/http"
)

var (
	_ = http.MethodHead
	_ = strings.ToUpper
)

`+source)
}
