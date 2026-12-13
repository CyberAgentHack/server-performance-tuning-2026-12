package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/config"
)

func post(h http.Handler, url, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, url, strings.NewReader(body)))
	return rec
}

func TestPostEvents(t *testing.T) {
	s, slept := newTestService()
	s.latency[latencyEvents] = config.Latency{Base: 50 * time.Millisecond}
	h := s.Handler()

	rec := post(h, "/events", `{"episodeIds":["a","b"]}`)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"accepted":2`) {
		t.Errorf("body = %s", rec.Body)
	}
	if *slept != 50*time.Millisecond {
		t.Errorf("slept = %v, want 50ms", *slept)
	}
}

func TestPostEventsBadRequest(t *testing.T) {
	s, slept := newTestService()
	h := s.Handler()

	for name, body := range map[string]string{
		"空":       `{"episodeIds":[]}`,
		"壊れたJSON": `{`,
		"100件超":   `{"episodeIds":["` + strings.Repeat(`a","`, maxEpisodeIDs) + `a"]}`,
	} {
		if rec := post(h, "/events", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", name, rec.Code)
		}
	}
	if *slept != 0 {
		t.Errorf("不正なリクエストは待たせない: slept = %v", *slept)
	}
}
