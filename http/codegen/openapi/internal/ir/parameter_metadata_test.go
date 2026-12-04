package ir

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/CaliLuke/loom/codegen"
	"github.com/CaliLuke/loom/expr"
	"github.com/CaliLuke/loom/http/codegen/internal/transportir"
	"github.com/CaliLuke/loom/http/codegen/testdata"
	"github.com/CaliLuke/loom/internal/httpencoding"
)

func TestParameterEffectiveSerializationMetadata(t *testing.T) {
	root := codegen.RunDSL(t, testdata.ParameterMetadataDSL)
	document, err := BuildDocument(root.API, root.Types, root.ResultTypes)
	require.NoError(t, err)
	for _, tc := range []struct {
		name     string
		reserved bool
	}{
		{"inherited", true}, {"overridden", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			operation := document.Paths["/"+tc.name].Operations["GET"]
			parameter := operation.Parameters[0].Value
			require.NotNil(t, parameter)
			require.Equal(t, tc.reserved, parameter.AllowReserved)
			form := document.Paths["/"+tc.name+"/form"].Operations["POST"].RequestBody.Value.Content["application/x-www-form-urlencoded"]
			require.Equal(t, []string{strconv.FormatBool(tc.reserved)}, form.Metadata["openapi:encoding:labels:allowReserved"])
			require.Equal(t, []string{"form"}, form.Metadata["openapi:encoding:labels:style"])
			require.NotContains(t, form.Metadata, "openapi:encoding:labels:contentType")
		})
	}
}

func TestParameterAllowReservedByEncoding(t *testing.T) {
	for _, tc := range []struct {
		name, location string
		style          httpencoding.Style
		want           bool
	}{
		{"path", "path", httpencoding.Simple, true},
		{"query", "query", httpencoding.Form, true},
		{"query content", "query", httpencoding.JSON, false},
		{"header", "header", httpencoding.Simple, false},
		{"cookie style", "cookie", httpencoding.CookieStyle, false},
		{"cookie form style", "cookie", httpencoding.Form, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := &transportir.Parameter{
				In: tc.location,
				Attribute: &expr.AttributeExpr{
					Type: expr.String,
					Meta: expr.MetaExpr{"openapi:allowReserved": {"true"}},
				},
				Codec: httpencoding.Codec{Style: tc.style},
			}
			generator := expr.NewRandom("reserved-parameter-test")
			value := preparedOperationValue(t, source.Attribute, generator)
			parameter := paramFor(source.Attribute, value, "value", source.In, generator).Value
			applyParameterCodec(parameter, source)
			require.Equal(t, tc.want, parameter.AllowReserved)
		})
	}
}
