package usecase

import (
	"context"
	"math"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/entity"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/hash"
)

// 人気作品ほど多く、同じ作品では話数が進むほど少しずつ減る。順位は作品の人気順位。
func (u *UsecaseImpl) ListViews(_ context.Context, req *ListRequest) (*entity.ListViewsResponse, error) {
	views := make([]entity.View, 0, len(req.EpisodeIDs))
	for _, id := range req.EpisodeIDs {
		count, rank := u.viewStats(id)
		views = append(views, entity.View{EpisodeID: id, ViewCount: count, Rank: rank})
	}
	return &entity.ListViewsResponse{Views: views}, nil
}

func (u *UsecaseImpl) viewStats(episodeID string) (count int64, rank int32) {
	h := hash.String(episodeID)
	seriesID, n, ok := parseEpisodeID(episodeID)
	var stats *entity.SeriesStats
	if ok {
		stats, ok = u.catalog.Series(seriesID)
	}
	if !ok {
		// 作品が分からないエピソードIDでも、同じIDなら同じ値を返す
		return int64(1000 + h%90_000), int32(u.catalog.SeriesCount() + 1 + int(h%1000))
	}

	base := 5_000_000 / math.Pow(float64(stats.Rank), 0.8)
	decay := 1 / (1 + 0.02*float64(n-1))
	noise := 0.9 + float64(h%200)/1000 // 0.9〜1.1
	return int64(base*decay*noise) + 1000, int32(stats.Rank)
}
