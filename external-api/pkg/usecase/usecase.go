package usecase

import (
	"context"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/entity"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/repository"
)

var _ Usecase = (*UsecaseImpl)(nil)

type Usecase interface {
	ListAds(ctx context.Context, req *ListRequest) (*entity.ListAdsResponse, error)
	ListViews(ctx context.Context, req *ListRequest) (*entity.ListViewsResponse, error)
	ListRecommendations(ctx context.Context, req *ListRequest) (*entity.ListRecommendationsResponse, error)
}

// ListRequest は、どのエピソードの情報がほしいか。
type ListRequest struct {
	EpisodeIDs []string
}

type UsecaseImpl struct {
	catalog repository.Catalog
}

func NewUsecase(catalog repository.Catalog) *UsecaseImpl {
	return &UsecaseImpl{catalog: catalog}
}
