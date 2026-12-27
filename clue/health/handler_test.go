package health

import (
	"context"
	"encoding/json/v2"
	"encoding/xml"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHandlerDependencyNames(t *testing.T) {
	for _, tc := range []struct {
		format  string
		failure error
		code    int
		status  string
	}{
		{"application/xml", nil, http.StatusOK, "OK"},
		{"application/xml", errors.New("offline"), http.StatusServiceUnavailable, "NOT OK"},
		{"application/json", nil, http.StatusOK, "OK"},
	} {
		t.Run(tc.format+"/"+tc.status, func(t *testing.T) {
			const unusual = "read db & <cache>"
			check := NewChecker(contextPinger{"db", func(context.Context) error { return nil }}, contextPinger{unusual, func(context.Context) error { return tc.failure }})
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Accept", tc.format)
			w := httptest.NewRecorder()
			Handler(check).ServeHTTP(w, req)
			require.Equal(t, tc.code, w.Code)
			require.Contains(t, w.Header().Get("Content-Type"), tc.format)
			if tc.format == "application/json" {
				var report Health
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &report))
				require.Equal(t, map[string]string{"db": "OK", unusual: tc.status}, report.Status)
				return
			}
			var got struct {
				DB    string `xml:"status>db"`
				Other struct {
					Name   string `xml:"name,attr"`
					Status string `xml:",chardata"`
				} `xml:"status>dependency"`
			}
			require.NoError(t, xml.Unmarshal(w.Body.Bytes(), &got))
			require.Equal(t, "OK", got.DB)
			require.Equal(t, unusual, got.Other.Name)
			require.Equal(t, tc.status, got.Other.Status)
		})
	}
}
