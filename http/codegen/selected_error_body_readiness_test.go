package codegen

import (
	"fmt"
	"testing"

	. "github.com/CaliLuke/loom/dsl"
	"github.com/CaliLuke/loom/internal/testingx"
)

func TestSelectedProblemBodyConstruction(t *testing.T) {
	cases := []struct {
		name           string
		body           string
		mapCode        bool
		custom         bool
		empty          bool
		shaped         bool
		cookie         bool
		override       bool
		mappedProperty string
	}{
		{name: "full problem"},
		{name: "type", body: "type"},
		{name: "title", body: "title"},
		{name: "status", body: "status"},
		{name: "detail", body: "detail"},
		{name: "instance", body: "instance"},
		{name: "code", body: "code"},
		{name: "retry hint", body: "retry_hint"},
		{name: "timeout", body: "timeout"},
		{name: "temporary", body: "temporary"},
		{name: "fault", body: "fault"},
		{name: "temporary header", mappedProperty: "header"},
		{name: "temporary cookie", mappedProperty: "cookie"},
		{name: "code header", mapCode: true},
		{name: "custom detail", body: "detail", custom: true},
		{name: "empty", empty: true},
		{name: "explicit detail object", shaped: true},
		{name: "code cookie", cookie: true},
		{name: "full overrides", override: true},
		{name: "type override", body: "type", override: true},
		{name: "title override", body: "title", override: true},
	}
	batch := testingx.NewModuleBatch(t, checkoutPinnedLoomModule(t), "")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := RunHTTPDSL(t, func() {
				Service("problems", func() {
					Method("selected", func() {
						if tc.custom {
							Error("oops", func() {
								Attribute("detail", String)
								Required("detail")
							})
						} else {
							Error("oops", func() {
								if tc.override {
									Meta("http:problem:type", "https://example.com/problem")
									Meta("http:problem:title", "Explicit title")
								}
							})
						}
						HTTP(func() {
							GET("/selected")
							Response("oops", StatusBadRequest, func() {
								if tc.body != "" {
									Body(tc.body)
								}
								if tc.empty {
									Body(Empty)
								}
								if tc.shaped {
									Body(func() { Attribute("detail") })
								}
								if tc.mappedProperty == "header" {
									Header("temporary:X-Temporary")
								} else if tc.mappedProperty == "cookie" {
									Cookie("temporary:transient")
								}
								if tc.cookie {
									Cookie("code:error_code")
								}
								if tc.mapCode {
									Header("code:X-Code")
								}
							})
						})
					})
				})
			})
			c := batch.Case(t, tc.name, "example.com/problems")
			renderHTTPModuleFiles(t, c.Dir, c.ModulePath+"/gen", root)
			if !tc.custom {
				harness := fmt.Sprintf(selectedProblemWireHarness, tc.body, tc.mapCode, tc.cookie, tc.empty, tc.shaped, tc.override, tc.mappedProperty)
				c.WriteFile(t, "problem_test.go", harness)
			}
		})
	}
	batch.Check(t)
}
