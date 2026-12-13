package http

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCompressor(t *testing.T) {
	const body = `{"message":"hello hello hello hello"}`
	tests := []struct {
		name           string
		acceptEncoding string
		contentType    string
		status         int
		expectedGzip   bool
	}{
		{name: "gzip", acceptEncoding: "gzip, deflate, br", contentType: applicationJSON, status: http.StatusOK, expectedGzip: true},
		{name: "no accept-encoding", contentType: applicationJSON, status: http.StatusOK},
		{name: "gzip;q=0", acceptEncoding: "gzip;q=0", contentType: applicationJSON, status: http.StatusOK},
		{name: "not compressible", acceptEncoding: "gzip", contentType: "application/octet-stream", status: http.StatusOK},
		{name: "error status", acceptEncoding: "gzip", contentType: applicationJSON, status: http.StatusInternalServerError, expectedGzip: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newCompressor(6)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set(keyContentType, tt.contentType)
				w.WriteHeader(tt.status)
				io.WriteString(w, body)
			}))
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.acceptEncoding != "" {
				r.Header.Set("Accept-Encoding", tt.acceptEncoding)
			}
			h.ServeHTTP(w, r)

			require.Equal(t, tt.status, w.Code)
			if !tt.expectedGzip {
				require.Empty(t, w.Header().Get("Content-Encoding"))
				require.Equal(t, body, w.Body.String())
				return
			}
			require.Equal(t, "gzip", w.Header().Get("Content-Encoding"))
			require.Contains(t, w.Header().Values(keyVary), "Accept-Encoding")
			gz, err := gzip.NewReader(w.Body)
			require.NoError(t, err)
			got, err := io.ReadAll(gz)
			require.NoError(t, err)
			require.Equal(t, body, string(got))
		})
	}
}

func TestCompressorNoBody(t *testing.T) {
	h := newCompressor(6)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set(keyContentType, applicationJSON)
		w.WriteHeader(http.StatusNoContent)
	}))
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Accept-Encoding", "gzip")
	h.ServeHTTP(w, r)

	require.Equal(t, http.StatusNoContent, w.Code)
	require.Empty(t, w.Header().Get("Content-Encoding"))
	require.Zero(t, w.Body.Len())
}

func TestCORS(t *testing.T) {
	tests := []struct {
		name            string
		method          string
		header          map[string]string
		expectedCode    int
		expectedHeaders map[string]string
		calledNext      bool
	}{
		{
			name:         "actual request",
			method:       http.MethodGet,
			header:       map[string]string{"Origin": "http://example.com"},
			expectedCode: http.StatusOK,
			expectedHeaders: map[string]string{
				"Access-Control-Allow-Origin":      "*",
				"Access-Control-Allow-Credentials": "true",
			},
			calledNext: true,
		},
		{
			name:         "preflight",
			method:       http.MethodOptions,
			header:       map[string]string{"Origin": "http://example.com", "Access-Control-Request-Method": "get", "Access-Control-Request-Headers": "content-type, authorization"},
			expectedCode: http.StatusOK,
			expectedHeaders: map[string]string{
				"Access-Control-Allow-Origin":      "*",
				"Access-Control-Allow-Methods":     "GET",
				"Access-Control-Allow-Headers":     "Content-Type, Authorization",
				"Access-Control-Allow-Credentials": "true",
				"Access-Control-Max-Age":           corsMaxAge,
			},
		},
		{
			name:         "preflight with disallowed header",
			method:       http.MethodOptions,
			header:       map[string]string{"Origin": "http://example.com", "Access-Control-Request-Method": "GET", "Access-Control-Request-Headers": "x-foo"},
			expectedCode: http.StatusOK,
			expectedHeaders: map[string]string{
				"Access-Control-Allow-Origin": "",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			h := newCORS(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				called = true
			}))
			w := httptest.NewRecorder()
			r := httptest.NewRequest(tt.method, "/series", nil)
			for k, v := range tt.header {
				r.Header.Set(k, v)
			}
			h.ServeHTTP(w, r)

			require.Equal(t, tt.expectedCode, w.Code)
			require.Equal(t, tt.calledNext, called)
			for k, v := range tt.expectedHeaders {
				require.Equal(t, v, w.Header().Get(k), k)
			}
		})
	}
}
