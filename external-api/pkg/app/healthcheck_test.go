package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckHealth(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			http.Error(w, "no", http.StatusNotFound)
		}
	}))
	defer srv.Close()

	if err := checkHealth(srv.URL + "/healthz"); err != nil {
		t.Fatalf("healthy server reported: %v", err)
	}
	if err := checkHealth(srv.URL + "/other"); err == nil {
		t.Fatal("expected error for non-200")
	}
	srv.Close()
	if err := checkHealth(srv.URL + "/healthz"); err == nil {
		t.Fatal("expected error for closed server")
	}
}
