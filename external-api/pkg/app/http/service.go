package http

import (
	"context"
	"net/http"
	"time"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/config"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/usecase"
)

type Service struct {
	usecase usecase.Usecase
	latency map[string]config.Latency

	// 遅延の元になる乱数と待ち方。テストで差し替えられるようにしてある
	rnd   func() float64
	sleep func(ctx context.Context, d time.Duration) error
}

// 遅延の種類 (config.Config のどのフィールドに対応するか)
const (
	latencyAds       = "ads"
	latencyViews     = "views"
	latencyRecommend = "recommend"
	latencyEvents    = "events"
)

func NewService(uc usecase.Usecase, cfg *config.Config, rnd func() float64) *Service {
	return &Service{
		usecase: uc,
		latency: map[string]config.Latency{
			latencyAds:       cfg.Ads,
			latencyViews:     cfg.Views,
			latencyRecommend: cfg.Recommend,
			latencyEvents:    cfg.Events,
		},
		rnd:   rnd,
		sleep: sleepCtx,
	}
}

func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", livenessCheck)
	mux.HandleFunc("GET /ads", s.withLatency(latencyAds, s.listAds))
	mux.HandleFunc("GET /views", s.withLatency(latencyViews, s.listViews))
	mux.HandleFunc("GET /recommendations", s.withLatency(latencyRecommend, s.listRecommendations))
	mux.HandleFunc("POST /events", s.postEvents)
	return mux
}
