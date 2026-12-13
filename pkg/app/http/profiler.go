package http

import (
	"net/http"
	"net/http/pprof"
)

// registerProfiler は、プロファイル (pprof) を /debug/pprof/ に公開する。
//
//	go tool pprof 'http://localhost:8080/debug/pprof/profile?seconds=30'   # CPU
//	go tool pprof http://localhost:8080/debug/pprof/heap                   # ヒープ
//	curl 'http://localhost:8080/debug/pprof/goroutine?debug=1'             # goroutine
func registerProfiler(mux *http.ServeMux) {
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
}
