package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	apphttp "github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/app/http"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/config"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/db"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/repository/memory"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/usecase"
)

type App struct {
	cfg *config.Config
}

func New(getenv func(string) string) (*App, error) {
	cfg, err := config.NewConfig(getenv)
	if err != nil {
		return nil, err
	}
	return &App{cfg: cfg}, nil
}

func (a *App) Run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	series := db.Synthetic()
	if a.cfg.DataDir != "" {
		var err error
		if series, err = db.LoadCSV(a.cfg.DataDir); err != nil {
			return fmt.Errorf("failed to load seed data from %s: %w", a.cfg.DataDir, err)
		}
		log.Printf("seed data loaded from %s: %d series", a.cfg.DataDir, len(series))
	}

	uc := usecase.NewUsecase(memory.NewCatalog(series))

	service := apphttp.NewService(uc, a.cfg, rand.Float64)
	srv := &http.Server{Addr: ":" + a.cfg.Port, Handler: service.Handler(), ReadHeaderTimeout: 5 * time.Second}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	log.Printf("external-api listening on :%s (ads=%v views=%v recommend=%v jitter=±%.0f%% tail=%.1f%%x%.1f)",
		a.cfg.Port, a.cfg.Ads.Base, a.cfg.Views.Base, a.cfg.Recommend.Base,
		a.cfg.Ads.Jitter*100, a.cfg.Ads.TailRatio*100, a.cfg.Ads.TailFactor)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
