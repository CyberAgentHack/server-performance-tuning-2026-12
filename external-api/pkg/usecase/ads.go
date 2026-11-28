package usecase

import (
	"context"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/entity"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/hash"
)

// ListAds は、episodeID から決まる、CM を挿入する位置 (秒) を返す。
func (u *UsecaseImpl) ListAds(_ context.Context, req *ListRequest) (*entity.ListAdsResponse, error) {
	ads := make([]entity.Ad, 0, len(req.EpisodeIDs))
	for _, id := range req.EpisodeIDs {
		h := hash.String(id)
		slots := []int32{int32(300 + h%120)}
		for len(slots) < 2+int(h%3) {
			slots = append(slots, slots[len(slots)-1]+int32(420+h%240))
		}
		ads = append(ads, entity.Ad{EpisodeID: id, AdSlots: slots})
	}
	return &entity.ListAdsResponse{Ads: ads}, nil
}
