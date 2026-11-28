package external

import "github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/entity"

// MergeIntoEpisodes は、外部サービスから取得した情報をエピソードに反映する。
// 外部サービスが返さなかったエピソードは、そのまま (何も付与しない)。
func MergeIntoEpisodes(episodes entity.Episodes, ads []Ad, views []View, recs []Recommendation) {
	adByID := make(map[string]Ad, len(ads))
	for _, a := range ads {
		adByID[a.EpisodeID] = a
	}
	viewByID := make(map[string]View, len(views))
	for _, v := range views {
		viewByID[v.EpisodeID] = v
	}
	recByID := make(map[string]Recommendation, len(recs))
	for _, r := range recs {
		recByID[r.EpisodeID] = r
	}

	for _, e := range episodes {
		if a, ok := adByID[e.ID]; ok {
			e.AdSlots = a.AdSlots
		}
		if v, ok := viewByID[e.ID]; ok {
			e.ViewCount = v.ViewCount
			e.ViewRank = v.Rank
		}
		if r, ok := recByID[e.ID]; ok {
			e.RecommendedEpisodeIDs = r.Recommended
		}
	}
}
