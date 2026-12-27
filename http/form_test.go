package http

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	loom "github.com/CaliLuke/loom/pkg"
)

type (
	testFormPayload struct {
		ClientID string   `form:"client_id"`
		Scope    []string `form:"scope,omitempty"`
		Active   *bool    `form:"active,omitempty"`
	}

	testFormItem struct {
		Sub string `form:"sub" json:"sub"`
	}

	testFormMapPayload struct {
		Items map[string]testFormItem `form:"items"`
	}

	testGrant struct {
		kind         string
		Code         string
		RefreshToken string
	}
)

func (g testGrant) MarshalFormValues(values url.Values, prefix string) error {
	values.Set(FormChildKey(prefix, "type"), g.kind)
	switch g.kind {
	case "authorization_code":
		values.Set(FormChildKey(prefix, "value"), g.Code)
	case "refresh_token":
		values.Set(FormChildKey(prefix, "value"), g.RefreshToken)
	}
	return nil
}

func (g *testGrant) UnmarshalFormValues(values url.Values, prefix string) error {
	switch values.Get(FormChildKey(prefix, "type")) {
	case "authorization_code":
		var code string
		seen, err := DecodeFormValue(values, FormChildKey(prefix, "value"), &code)
		if err != nil {
			return err
		}
		if seen {
			g.kind = "authorization_code"
			g.Code = code
		}
	case "refresh_token":
		var token string
		seen, err := DecodeFormValue(values, FormChildKey(prefix, "value"), &token)
		if err != nil {
			return err
		}
		if seen {
			g.kind = "refresh_token"
			g.RefreshToken = token
		}
	}
	return nil
}

func TestEncodeFormValues(t *testing.T) {
	active := true
	values, err := EncodeFormValues(testFormPayload{
		ClientID: "client-123",
		Scope:    []string{"openid", "profile"},
		Active:   &active,
	})
	require.NoError(t, err)
	require.Equal(t, "client-123", values.Get("client_id"))
	require.Equal(t, []string{"openid", "profile"}, values["scope"])
	require.Equal(t, "true", values.Get("active"))
}

func TestDecodeFormValues(t *testing.T) {
	var payload testFormPayload
	err := DecodeFormValues(url.Values{
		"client_id": {"client-123"},
		"scope":     {"openid", "profile"},
		"active":    {"true"},
	}, &payload)
	require.NoError(t, err)
	require.Equal(t, "client-123", payload.ClientID)
	require.Equal(t, []string{"openid", "profile"}, payload.Scope)
	require.NotNil(t, payload.Active)
	require.True(t, *payload.Active)
}

func TestDecodeFormValuesInvalidScalar(t *testing.T) {
	var payload struct {
		Count int `form:"count"`
	}
	err := DecodeFormValues(url.Values{"count": {"nope"}}, &payload)
	require.Error(t, err)
}

func TestDecodeFormValuesUnion(t *testing.T) {
	var grant testGrant
	err := DecodeFormValues(url.Values{
		"type":  {"authorization_code"},
		"value": {"abc123"},
	}, &grant)
	require.NoError(t, err)
	require.Equal(t, "authorization_code", grant.kind)
	require.Equal(t, "abc123", grant.Code)
}

func TestFormValuesRoundTripMapOfObject(t *testing.T) {
	in := testFormMapPayload{
		Items: map[string]testFormItem{
			"k": {Sub: "hello"},
		},
	}
	values, err := EncodeFormValues(in)
	require.NoError(t, err)
	require.Equal(t, `{"k":{"sub":"hello"}}`, values.Get("items"))

	var out testFormMapPayload
	err = DecodeFormValues(values, &out)
	require.NoError(t, err)
	require.Equal(t, in, out)
}

func TestFormValuesRoundTripEmptyNestedMapKey(t *testing.T) {
	type nestedMaps struct {
		Groups map[string]map[string]string `form:"groups"`
	}
	cases := []struct {
		name string
		in   any
		out  func() any
	}{
		{
			name: "map of object",
			in:   &testFormMapPayload{Items: map[string]testFormItem{"": {Sub: "hello"}, "k": {Sub: "world"}}},
			out:  func() any { return &testFormMapPayload{} },
		},
		{
			name: "map of object with empty field value",
			in:   &testFormMapPayload{Items: map[string]testFormItem{"": {}}},
			out:  func() any { return &testFormMapPayload{} },
		},
		{
			name: "map of map",
			in:   &nestedMaps{Groups: map[string]map[string]string{"": {"": "a", "x": "b"}, "g": {"": "c"}}},
			out:  func() any { return &nestedMaps{} },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			values, err := EncodeFormValues(tc.in)
			require.NoError(t, err)
			parsed, err := url.ParseQuery(values.Encode())
			require.NoError(t, err)
			out := tc.out()
			require.NoError(t, DecodeFormValues(parsed, out), "encoded as %q", values.Encode())
			require.Equal(t, tc.in, out)
		})
	}
}

func TestFormValuesRoundTripRootMap(t *testing.T) {
	in := map[string]string{"": "empty", "region": "west", "region[a]": "north", "region[b]": "south"}
	values, err := EncodeFormValues(in)
	require.NoError(t, err)
	require.Equal(t, "west", values.Get("region"))
	require.Equal(t, "north", values.Get("region[a]"))
	require.Equal(t, "south", values.Get("region[b]"))

	var out map[string]string
	err = DecodeFormValues(values, &out)
	require.NoError(t, err)
	require.Equal(t, in, out)
}

func TestFormMapFields(t *testing.T) {
	t.Run("named JSON with literal and empty keys", func(t *testing.T) {
		in := map[string]testFormItem{"": {Sub: "first"}, "[sub]": {Sub: "second"}}
		values, err := EncodeFormValues(in)
		require.NoError(t, err)
		require.Equal(t, url.Values{"": {`{"sub":"first"}`}, "[sub]": {`{"sub":"second"}`}}, values)
		var out map[string]testFormItem
		require.NoError(t, DecodeFormValues(values, &out))
		require.Equal(t, in, out)
	})

	t.Run("converted keys collide", func(t *testing.T) {
		out := map[int]string{9: "original"}
		err := DecodeFormValues(url.Values{"1": {"one"}, "01": {"other"}}, &out)
		require.ErrorContains(t, err, "duplicate converted keys")
		require.Equal(t, map[int]string{9: "original"}, out)
	})

	t.Run("scalar pointers", func(t *testing.T) {
		zero, n := 0, 23
		in := map[string]*int{"a[b]": &n, "z": &zero}
		values, err := EncodeFormValues(in)
		require.NoError(t, err)
		require.Equal(t, url.Values{"a[b]": {"23"}, "z": {"0"}}, values)
		var out map[string]*int
		require.NoError(t, DecodeFormValues(values, &out))
		require.Equal(t, in, out)

		repeated := map[string][]*int{"a[b]": {&n, &zero}}
		values, err = EncodeFormValues(repeated)
		require.NoError(t, err)
		require.Equal(t, url.Values{"a[b]": {"23", "0"}}, values)
		var decoded map[string][]*int
		require.NoError(t, DecodeFormValues(values, &decoded))
		require.Equal(t, repeated, decoded)
	})
}

func TestFormByteArray(t *testing.T) {
	in := map[string][2]byte{"token": {0, 255}}
	values, err := EncodeFormValues(in)
	require.NoError(t, err)
	require.Equal(t, "token=%00%FF", values.Encode())
	slices, err := EncodeFormValues(map[string][]byte{"token": {0, 255}})
	require.NoError(t, err)
	require.Equal(t, slices, values)
	parsed, err := url.ParseQuery(values.Encode())
	require.NoError(t, err)
	var out map[string][2]byte
	require.NoError(t, DecodeFormValues(parsed, &out))
	require.Equal(t, in, out)
	for _, invalid := range []string{"x", "xyz"} {
		require.Error(t, DecodeFormValues(url.Values{"token": {invalid}}, &out))
		require.Equal(t, in, out)
	}
}

func TestSetFormRequest(t *testing.T) {
	req := httptest.NewRequest("POST", "/", nil)
	err := SetFormRequest(req, testGrant{kind: "refresh_token", RefreshToken: "rt-1"})
	require.NoError(t, err)
	require.Equal(t, "application/x-www-form-urlencoded", req.Header.Get("Content-Type"))
	body, err := req.GetBody()
	require.NoError(t, err)
	buf, err := io.ReadAll(body)
	require.NoError(t, err)
	require.Contains(t, string(buf), "type=refresh_token")
	require.Contains(t, string(buf), "value=rt-1")
}

func TestParseFormWithLimit(t *testing.T) {
	t.Run("exact limit", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("value=ok"))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		err := ParseFormWithLimit(request, int64(len("value=ok")))

		require.NoError(t, err)
		require.Equal(t, "ok", request.PostForm.Get("value"))
	})

	t.Run("above limit", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("value=too-long"))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		err := ParseFormWithLimit(request, int64(len("value=ok")))

		var serviceErr *loom.ServiceError
		require.ErrorAs(t, err, &serviceErr)
		require.Equal(t, loom.RequestBodyTooLarge, serviceErr.Name)
	})

	t.Run("invalid arguments", func(t *testing.T) {
		require.Error(t, ParseFormWithLimit(nil, 1))
		request := httptest.NewRequest(http.MethodPost, "/", nil)
		require.Error(t, ParseFormWithLimit(request, 0))
	})
}

func BenchmarkEncodeFormValues(b *testing.B) {
	active := true
	payload := testFormPayload{
		ClientID: "client-123",
		Scope:    []string{"openid", "profile"},
		Active:   &active,
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := EncodeFormValues(payload); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDecodeFormValues(b *testing.B) {
	values := url.Values{
		"client_id": {"client-123"},
		"scope":     {"openid", "profile"},
		"active":    {"true"},
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		var payload testFormPayload
		if err := DecodeFormValues(values, &payload); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEncodeNestedFormValues(b *testing.B) {
	payload := testFormMapPayload{
		Items: map[string]testFormItem{
			"first":  {Sub: "hello"},
			"second": {Sub: "world"},
		},
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := EncodeFormValues(payload); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDecodeNestedFormValues(b *testing.B) {
	values := url.Values{
		"items": {`{"first":{"sub":"hello"},"second":{"sub":"world"}}`},
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		var payload testFormMapPayload
		if err := DecodeFormValues(values, &payload); err != nil {
			b.Fatal(err)
		}
	}
}
