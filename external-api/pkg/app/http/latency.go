package http

import (
	"context"
	"net/http"
	"time"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/config"
)

// next は、今回のリクエストの待ち時間を返す。毎回少しずつ変わる。
func next(l config.Latency, rnd func() float64) time.Duration {
	f := 1 + (rnd()*2-1)*l.Jitter
	if rnd() < l.TailRatio {
		f *= l.TailFactor
	}
	if f < 0 {
		f = 0
	}
	return time.Duration(float64(l.Base) * f)
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// withLatency は、h を呼ぶ前に、外部サービスらしい待ち時間を入れる。
// 引数が不正なリクエストは、待たせずに h に任せてすぐ 400 を返す。
func (s *Service) withLatency(kind string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := episodeIDs(r); !ok {
			h(w, r)
			return
		}
		if err := s.sleep(r.Context(), next(s.latency[kind], s.rnd)); err != nil {
			return // クライアントが切断した
		}
		h(w, r)
	}
}
