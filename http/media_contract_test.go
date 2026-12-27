package http

import (
	"bytes"
	"context"
	"io"
	"mime"
	"mime/multipart"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/require"

	loom "github.com/CaliLuke/loom/pkg"
)

func TestMediaContractFactories(t *testing.T) {
	contracts := []string{"application/json", "text/plain", "*/*"}
	for _, tc := range []struct {
		name, media string
		index       int
		value       any
		rejected    bool
	}{
		{"json", "", 0, 42, false}, {"text", "", 1, "hello", false},
		{"range", "application/octet-stream", 2, []byte("bytes"), false},
		{"mismatch", "text/plain", 0, 42, true}, {"missing range", "", 2, []byte("bytes"), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest("POST", "/", nil)
			if tc.media != "" {
				request.Header.Set("Content-Type", tc.media)
			}
			called := false
			err := EncodeMediaRequest(request, tc.index, contracts, tc.value, nil, func(r *stdhttp.Request) Encoder {
				called = true
				return EncodingFunc(func(value any) error {
					require.Equal(t, tc.value, value)
					return nil
				})
			})
			if tc.rejected {
				require.Error(t, err)
				require.False(t, called)
				return
			}
			require.NoError(t, err)
			require.True(t, called)
			selected, err := SelectMediaType(request.Header.Get("Content-Type"), contracts)
			require.NoError(t, err)
			require.Equal(t, tc.index, selected)
		})
	}
}

func TestSelectRequestMediaTypeWithoutContentType(t *testing.T) {
	for _, tc := range []struct {
		name     string
		body     io.ReadCloser
		optional bool
		readErr  error
	}{
		{"absent", nil, true, io.EOF},
		{"empty", stdhttp.NoBody, true, io.EOF},
		{"read failure", io.NopCloser(iotest.ErrReader(io.ErrClosedPipe)), true, io.ErrClosedPipe},
		{"nonempty", io.NopCloser(bytes.NewBufferString("x")), true, nil},
		{"required", stdhttp.NoBody, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest("POST", "/", nil)
			request.Body = tc.body
			index, err := SelectRequestMediaType(request, []string{"text/plain"}, tc.optional)
			require.Equal(t, -1, index)
			if tc.readErr != nil {
				require.ErrorIs(t, err, tc.readErr)
				return
			}
			var serviceErr *loom.ServiceError
			require.ErrorAs(t, err, &serviceErr)
			require.Equal(t, loom.UnsupportedMediaType, serviceErr.Name)
		})
	}
}

func TestMediaContractBuiltinCodecs(t *testing.T) {
	contracts := []string{"application/json", "text/plain", "application/octet-stream", "application/x-www-form-urlencoded", "multipart/form-data"}
	fields := map[string]string{"x[a]": "a+b", "x[b]": "v"}
	testMediaRoundTrip(t, contracts, 0, 42)
	testMediaRoundTrip(t, contracts, 1, "hello")
	testMediaRoundTrip(t, contracts, 2, []byte{0, 255})
	testMediaRoundTrip(t, contracts, 3, fields)
	testMediaRoundTrip(t, contracts, 4, fields)
}

func testMediaRoundTrip[T any](t *testing.T, contracts []string, index int, value T) {
	t.Run(contracts[index], func(t *testing.T) {
		request := httptest.NewRequest("POST", "/", nil)
		require.NoError(t, EncodeMediaRequest(request, index, contracts, value, nil, RequestEncoder))
		data, err := io.ReadAll(request.Body)
		require.NoError(t, err)
		incoming := httptest.NewRequest("POST", "/", bytes.NewReader(data))
		incoming.Header.Set("Content-Type", request.Header.Get("Content-Type"))
		selected, err := SelectRequestMediaType(incoming, contracts, true)
		require.NoError(t, err)
		require.Equal(t, index, selected)
		var requestValue T
		require.NoError(t, DecodeMediaRequest(incoming, &requestValue, false, nil, RequestDecoder))
		require.Equal(t, value, requestValue)

		writer := httptest.NewRecorder()
		encoder, err := MediaResponseEncoder(context.Background(), writer, index, contracts, value, nil, ResponseEncoder)
		require.NoError(t, err)
		writer.WriteHeader(201)
		require.NoError(t, encoder.Encode(nil))
		response := writer.Result()
		var responseValue T
		require.NoError(t, DecodeMediaResponse(response, &responseValue, false, nil, ResponseDecoder))
		require.Equal(t, value, responseValue)
	})
}

func TestMediaMultipartFileAndTextWithSameName(t *testing.T) {
	file := MultipartPart{Name: "x", Filename: "x.txt", Data: []byte("file")}
	field := MultipartPart{Name: "x", Data: []byte("text")}
	for _, parts := range [][]MultipartPart{{file, field}, {field, file}} {
		form := &MultipartForm{Parts: parts}
		request := httptest.NewRequest("POST", "/", nil)
		request = request.WithContext(WithMediaMultipartCodec(request.Context(), MediaMultipartCodec{
			Encode: func() (*MultipartForm, error) { return form, nil },
		}))
		require.NoError(t, EncodeMediaRequest(request, 0, []string{"multipart/form-data"}, nil, nil, RequestEncoder))
		var target map[string]string
		err := DecodeMediaRequest(request, &target, false, nil, RequestDecoder)
		require.ErrorContains(t, err, "duplicate multipart field x")
		require.Nil(t, target)

		var decoded *MultipartForm
		request = request.WithContext(WithMediaMultipartCodec(request.Context(), MediaMultipartCodec{
			Decode: func(got *MultipartForm) error {
				decoded = got
				return nil
			},
		}))
		request.Body, err = request.GetBody()
		require.NoError(t, err)
		require.NoError(t, DecodeMediaRequest(request, nil, false, nil, RequestDecoder))
		require.Equal(t, form, decoded)

		decoded = nil
		request.Body, err = request.GetBody()
		require.NoError(t, err)
		policy, err := NewRequestBodyPolicy(request.ContentLength - 1)
		require.NoError(t, err)
		policy.Handler(stdhttp.HandlerFunc(func(_ stdhttp.ResponseWriter, r *stdhttp.Request) {
			err := DecodeMediaRequest(r, nil, false, nil, RequestDecoder)
			var serviceErr *loom.ServiceError
			require.ErrorAs(t, err, &serviceErr)
			require.Equal(t, loom.RequestBodyTooLarge, serviceErr.Name)
		})).ServeHTTP(httptest.NewRecorder(), request)
		require.Nil(t, decoded)
	}
}

func TestMediaJSONNullAndMalformed(t *testing.T) {
	for _, tc := range []struct {
		name, body      string
		nullable, valid bool
	}{
		{"zero", "0", false, true}, {"null rejected", "null", false, false},
		{"null allowed", "null", true, true}, {"empty", "", false, false},
		{"whitespace", " \n\t", false, false}, {"malformed", "!", false, false},
		{"truncated", "{", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest("POST", "/", bytes.NewBufferString(tc.body))
			request.Header.Set("Content-Type", "application/json")
			var value *int
			err := DecodeMediaRequest(request, &value, tc.nullable, nil, RequestDecoder)
			require.Equal(t, tc.valid, err == nil, "%v", err)
			response := &stdhttp.Response{Header: stdhttp.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(bytes.NewBufferString(tc.body))}
			value = nil
			err = DecodeMediaResponse(response, &value, tc.nullable, nil, ResponseDecoder)
			require.Equal(t, tc.valid, err == nil, "%v", err)
		})
	}
}

func TestMediaResponseFactorySelection(t *testing.T) {
	for _, tc := range []struct {
		name, header string
		index        int
		rejected     bool
	}{
		{"exact", "", 0, false}, {"range", "image/png", 1, false},
		{"different branch", "image/png", 0, true}, {"unselected", "", -1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writer := httptest.NewRecorder()
			writer.Header().Set("Content-Type", tc.header)
			called := false
			encoder, err := MediaResponseEncoder(context.Background(), writer, tc.index, []string{"text/plain", "*/*"}, "selected", nil, func(ctx context.Context, w stdhttp.ResponseWriter) Encoder {
				called = true
				require.Equal(t, w.Header().Get("Content-Type"), ctx.Value(ContentTypeKey))
				require.Empty(t, writer.Body.String())
				return EncodingFunc(func(value any) error {
					require.Equal(t, "selected", value)
					return nil
				})
			})
			require.Equal(t, !tc.rejected, called)
			if tc.rejected {
				require.Error(t, err)
				require.Nil(t, encoder)
			} else {
				require.NoError(t, err)
				require.NoError(t, encoder.Encode("ignored"))
			}
		})
	}
}

func TestMediaMultipartPartTypes(t *testing.T) {
	value := struct {
		Data []byte `form:"data"`
	}{Data: []byte{0, 255}}
	request := httptest.NewRequest("POST", "/", nil)
	require.NoError(t, EncodeMediaRequest(request, 0, []string{"multipart/form-data"}, value, map[string]string{"data": "image/png"}, RequestEncoder))
	_, params, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
	require.NoError(t, err)
	reader := multipart.NewReader(request.Body, params["boundary"])
	part, err := reader.NextPart()
	require.NoError(t, err)
	require.Equal(t, "data", part.FormName())
	require.Equal(t, "image/png", part.Header.Get("Content-Type"))
	data, err := io.ReadAll(part)
	require.NoError(t, err)
	require.Equal(t, value.Data, data)
	require.NoError(t, part.Close())
}

func TestMediaCustomCodecsHaveNoFallback(t *testing.T) {
	for _, media := range []string{"application/xml", "application/gob", "image/png"} {
		t.Run(media, func(t *testing.T) {
			request := httptest.NewRequest("POST", "/", nil)
			require.Error(t, EncodeMediaRequest(request, 0, []string{media}, "value", nil, RequestEncoder))
			request = httptest.NewRequest("POST", "/", bytes.NewBufferString(`"value"`))
			request.Header.Set("Content-Type", media)
			var value string
			require.Error(t, DecodeMediaRequest(request, &value, false, nil, RequestDecoder))
			writer := httptest.NewRecorder()
			_, err := MediaResponseEncoder(context.Background(), writer, 0, []string{media}, "value", nil, ResponseEncoder)
			require.Error(t, err)
			require.Empty(t, writer.Body.String())
		})
	}
}

func TestMediaEmptyFormRetainsObject(t *testing.T) {
	type form struct {
		Name *string `form:"name"`
	}
	request := httptest.NewRequest("POST", "/", nil)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var decoded *form
	require.NoError(t, DecodeMediaRequest(request, &decoded, false, nil, RequestDecoder))
	require.Equal(t, &form{}, decoded)
	response := &stdhttp.Response{Header: request.Header, Body: stdhttp.NoBody}
	decoded = nil
	require.NoError(t, DecodeMediaResponse(response, &decoded, false, nil, ResponseDecoder))
	require.Equal(t, &form{}, decoded)
}
