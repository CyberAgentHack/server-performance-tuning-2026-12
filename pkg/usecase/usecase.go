//go:generate mkdir -p mock
//go:generate mockgen -package=mock -source=./usecase.go -destination=./mock/usecase.go

package usecase

import (
	"context"

	"github.com/go-playground/validator/v10"
	"go.opentelemetry.io/otel"
	"golang.org/x/sync/singleflight"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/db"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/external"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/repository"
)

var (
	_      Usecase = (*UsecaseImpl)(nil)
	tracer         = otel.Tracer("github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/usecase")
)

type Usecase interface {
	ListEpisodes(ctx context.Context, req *ListEpisodesRequest) (*ListEpisodesResponse, error)

	ListSeries(ctx context.Context, req *ListSeriesRequest) (*ListSeriesResponse, error)

	ListSeasons(ctx context.Context, req *ListSeasonsRequest) (*ListSeasonsResponse, error)

	BatchGetViewingHistories(ctx context.Context, req *BatchGetViewingHistoriesRequest) (*BatchGetViewingHistoriesResponse, error)
}

type UsecaseImpl struct {
	db       *repository.Database
	valkey   db.ValkeyClient
	external external.Client
	validate *validator.Validate
	group    *singleflight.Group
}

func NewUsecase(db *repository.Database, valkey db.ValkeyClient, ext external.Client) *UsecaseImpl {
	return &UsecaseImpl{
		db:       db,
		valkey:   valkey,
		external: ext,
		validate: validator.New(),
		group:    &singleflight.Group{},
	}
}
