package usecase

import (
	"context"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/entity"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/hash"
)

const (
	maxCandidates   = 10
	recommendations = 3
)

// 同じジャンルの人気作品を優先し、足りなければ全体の人気作品から選ぶ。自分の作品は含めない。
func (u *UsecaseImpl) ListRecommendations(_ context.Context, req *ListRequest) (*entity.ListRecommendationsResponse, error) {
	recs := make([]entity.Recommendation, 0, len(req.EpisodeIDs))
	for _, id := range req.EpisodeIDs {
		recs = append(recs, entity.Recommendation{EpisodeID: id, Recommended: u.recommend(id)})
	}
	return &entity.ListRecommendationsResponse{Recommendations: recs}, nil
}

func (u *UsecaseImpl) recommend(episodeID string) []string {
	seriesID, _, _ := parseEpisodeID(episodeID)

	seen := map[string]bool{seriesID: true}
	var cand []*entity.SeriesStats
	add := func(list []*entity.SeriesStats) {
		for _, s := range list {
			if len(cand) >= maxCandidates {
				return
			}
			if !seen[s.ID] {
				seen[s.ID] = true
				cand = append(cand, s)
			}
		}
	}
	if stats, ok := u.catalog.Series(seriesID); ok {
		add(u.catalog.TopByGenre(stats.GenreID))
	}
	add(u.catalog.Top())
	if len(cand) == 0 {
		return []string{} // JSON で null ではなく [] にする
	}

	n := recommendations
	if len(cand) < n {
		n = len(cand)
	}
	start := int(hash.String(episodeID) % uint32(len(cand)))
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, cand[(start+k)%len(cand)].FirstEpisodeID)
	}
	return out
}
