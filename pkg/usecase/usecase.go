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
	events   chan viewEvent
}

// viewEvent は、非同期に送る閲覧イベント。
type viewEvent struct {
	ctx        context.Context
	episodeIDs []string
}

const (
	// 閲覧イベントのバッファの大きさと、送信ワーカーの数。メモリと同時送信数の上限になる。
	eventBufferSize = 1024
	eventWorkers    = 32
)

func NewUsecase(db *repository.Database, valkey db.ValkeyClient, ext external.Client) *UsecaseImpl {
	u := &UsecaseImpl{
		db:       db,
		valkey:   valkey,
		external: ext,
		validate: validator.New(),
		group:    &singleflight.Group{},
		events:   make(chan viewEvent, eventBufferSize),
	}
	for i := 0; i < eventWorkers; i++ {
		go u.eventWorker()
	}
	return u
}

func (u *UsecaseImpl) eventWorker() {
	for ev := range u.events {
		_ = u.external.SendViewEvents(ev.ctx, ev.episodeIDs)
	}
}

// sendViewEvents は、閲覧イベントを待たずに送る。バッファが満杯のときは捨てる。
func (u *UsecaseImpl) sendViewEvents(ctx context.Context, episodeIDs []string) {
	select {
	case u.events <- viewEvent{ctx: context.WithoutCancel(ctx), episodeIDs: episodeIDs}:
	default:
	}
}
