package http

import (
	"net/http"
	"slices"
	"strings"
)

const corsMaxAge = "604800"

var (
	corsAllowedMethods = []string{"GET", "POST", "DELETE", "PATCH", "PUT", "OPTIONS"}
	corsAllowedHeaders = []string{
		"Accept",
		"Accept-Encoding",
		"Content-Type",
		"Authorization",
		"If-Modified-Since",
		"X-Requested-With",
		"Origin",
	}
)

// プリフライト (OPTIONS) には、後ろのハンドラを呼ばずに応答する。
func newCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			handlePreflight(w, r)
			w.WriteHeader(http.StatusOK)
			return
		}
		h := w.Header()
		h.Add("Vary", "Origin")
		if r.Header.Get("Origin") != "" && slices.Contains(corsAllowedMethods, r.Method) {
			h.Set("Access-Control-Allow-Origin", "*")
			h.Set("Access-Control-Allow-Credentials", "true")
		}
		next.ServeHTTP(w, r)
	})
}

func handlePreflight(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Add("Vary", "Origin")
	h.Add("Vary", "Access-Control-Request-Method")
	h.Add("Vary", "Access-Control-Request-Headers")
	if r.Header.Get("Origin") == "" {
		return
	}
	method := strings.ToUpper(r.Header.Get("Access-Control-Request-Method"))
	if !slices.Contains(corsAllowedMethods, method) {
		return
	}
	var headers []string
	for v := range strings.SplitSeq(r.Header.Get("Access-Control-Request-Headers"), ",") {
		v = http.CanonicalHeaderKey(strings.TrimSpace(v))
		if v == "" {
			continue
		}
		if !slices.Contains(corsAllowedHeaders, v) {
			return
		}
		headers = append(headers, v)
	}
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Access-Control-Allow-Methods", method)
	if len(headers) > 0 {
		h.Set("Access-Control-Allow-Headers", strings.Join(headers, ", "))
	}
	h.Set("Access-Control-Allow-Credentials", "true")
	h.Set("Access-Control-Max-Age", corsMaxAge)
}
