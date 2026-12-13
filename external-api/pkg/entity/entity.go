package entity

type Ad struct {
	EpisodeID string  `json:"episodeId"`
	AdSlots   []int32 `json:"adSlots"` // CM を挿入する位置 (秒)
}

type ListAdsResponse struct {
	Ads []Ad `json:"ads"`
}

type View struct {
	EpisodeID string `json:"episodeId"`
	ViewCount int64  `json:"viewCount"`
	Rank      int32  `json:"rank"` // 作品の人気順位 (1 が一番人気)
}

type ListViewsResponse struct {
	Views []View `json:"views"`
}

type Recommendation struct {
	EpisodeID   string   `json:"episodeId"`
	Recommended []string `json:"recommendedEpisodeIds"`
}

type ListRecommendationsResponse struct {
	Recommendations []Recommendation `json:"recommendations"`
}
