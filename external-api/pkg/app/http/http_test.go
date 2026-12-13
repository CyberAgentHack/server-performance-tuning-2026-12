package http

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/config"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/db"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/repository/memory"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/usecase"
)

func TestNextRange(t *testing.T) {
	l := config.Latency{Base: 100 * time.Millisecond, Jitter: 0.3, TailFactor: 2}
	for i := 0; i < 10000; i++ {
		d := next(l, rand.Float64)
		if d < 70*time.Millisecond || d > 130*time.Millisecond {
			t.Fatalf("out of range: %v", d)
		}
	}
}

func TestNextTail(t *testing.T) {
	l := config.Latency{Base: 100 * time.Millisecond, TailRatio: 0.02, TailFactor: 2}
	const n = 100000
	slow := 0
	for i := 0; i < n; i++ {
		if next(l, rand.Float64) > 150*time.Millisecond {
			slow++
		}
	}
	if got := float64(slow) / n; got < 0.015 || got > 0.025 {
		t.Fatalf("tail ratio = %.4f, want ~0.02", got)
	}
}

func TestNextVaries(t *testing.T) {
	l := config.Latency{Base: 100 * time.Millisecond, Jitter: 0.3}
	seen := map[time.Duration]bool{}
	for i := 0; i < 100; i++ {
		seen[next(l, rand.Float64)] = true
	}
	if len(seen) < 50 {
		t.Fatalf("latency barely varies: %d distinct values", len(seen))
	}
}

func newTestService() (*Service, *time.Duration) {
	var slept time.Duration
	cfg := &config.Config{
		Ads:       config.Latency{Base: 100 * time.Millisecond},
		Views:     config.Latency{Base: 150 * time.Millisecond},
		Recommend: config.Latency{Base: 250 * time.Millisecond},
	}
	s := NewService(usecase.NewUsecase(memory.NewCatalog(db.Synthetic())), cfg, func() float64 { return 0.5 })
	s.sleep = func(_ context.Context, d time.Duration) error { slept = d; return nil }
	return s, &slept
}

func get(h http.Handler, url string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
	return rec
}

func TestEndpoints(t *testing.T) {
	s, slept := newTestService()
	h := s.Handler()
	tests := []struct {
		path  string
		key   string
		delay time.Duration
	}{
		{"/ads", "ads", 100 * time.Millisecond},
		{"/views", "views", 150 * time.Millisecond},
		{"/recommendations", "recommendations", 250 * time.Millisecond},
	}
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			*slept = 0
			rec := get(h, tc.path+"?episodeIds=374-745_s1_p1,77-257_s1_p2,%20937-848_s2_p3")
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d: %s", rec.Code, rec.Body)
			}
			if *slept != tc.delay {
				t.Fatalf("slept %v, want %v", *slept, tc.delay)
			}
			var body map[string][]map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if len(body[tc.key]) != 3 {
				t.Fatalf("got %d items, want 3", len(body[tc.key]))
			}
			if body[tc.key][0]["episodeId"] != "374-745_s1_p1" || body[tc.key][2]["episodeId"] != "937-848_s2_p3" {
				t.Fatalf("order/trim not preserved: %v", body[tc.key])
			}
		})
	}
}

func TestDeterministic(t *testing.T) {
	s, _ := newTestService()
	h := s.Handler()
	for _, p := range []string{"/ads", "/views", "/recommendations"} {
		a := get(h, p+"?episodeIds=374-745_s1_p5").Body.String()
		b := get(h, p+"?episodeIds=374-745_s1_p5").Body.String()
		if a != b {
			t.Fatalf("%s: same episodeID gave different data:\n%s\n%s", p, a, b)
		}
	}
}

func TestBadRequestIsNotDelayed(t *testing.T) {
	s, slept := newTestService()
	h := s.Handler()
	if rec := get(h, "/ads"); rec.Code != http.StatusBadRequest {
		t.Fatalf("missing ids: status = %d", rec.Code)
	}
	if rec := get(h, "/views?episodeIds=,,"); rec.Code != http.StatusBadRequest {
		t.Fatalf("empty ids: status = %d", rec.Code)
	}
	if rec := get(h, "/ads?episodeIds="+strings.Repeat("e,", maxEpisodeIDs+1)); rec.Code != http.StatusBadRequest {
		t.Fatalf("too many ids: status = %d", rec.Code)
	}
	if *slept != 0 {
		t.Fatalf("bad requests should not wait, slept %v", *slept)
	}
}

func TestHealthzHasNoDelay(t *testing.T) {
	s, slept := newTestService()
	if rec := get(s.Handler(), "/healthz"); rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if *slept != 0 {
		t.Fatalf("healthz slept %v", *slept)
	}
}

func TestClientDisconnectSkipsHandler(t *testing.T) {
	s, _ := newTestService()
	s.sleep = func(context.Context, time.Duration) error { return context.Canceled }
	rec := get(s.Handler(), "/ads?episodeIds=a")
	if rec.Body.Len() != 0 {
		t.Fatalf("expected no body, got %s", rec.Body)
	}
}

func TestSleepCtxCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	if err := sleepCtx(ctx, time.Second); err == nil {
		t.Fatal("expected error")
	}
	if time.Since(start) > 200*time.Millisecond {
		t.Fatal("did not return promptly")
	}
}
