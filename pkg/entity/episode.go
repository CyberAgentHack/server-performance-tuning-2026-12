package entity

type Episode struct {
	ID           string  `json:"id"`                 // UUID
	DisplayName  string  `json:"displayName"`        // 表示名
	Description  string  `json:"description"`        // 説明
	ImageURL     string  `json:"imageUrl"`           // 画像URL
	SeriesID     string  `json:"seriesId"`           // シーズンID
	SeasonID     *string `json:"seasonId,omitempty"` // シーズンID
	DisplayOrder int32   `json:"displayOrder"`       // 表示順

	// 以下は外部サービスから取得して付与する情報
	AdSlots               []int32  `json:"adSlots,omitempty"`               // 広告(CM)の挿入位置 (秒)
	ViewCount             int64    `json:"viewCount,omitempty"`             // 視聴数
	ViewRank              int32    `json:"viewRank,omitempty"`              // 人気順位
	RecommendedEpisodeIDs []string `json:"recommendedEpisodeIds,omitempty"` // おすすめのエピソードID
}

type Episodes []*Episode

type ListEpisodesResponse struct {
	Episodes Episodes    `json:"episodes"`
	Series   SeriesMulti `json:"series"`
	Seasons  Seasons     `json:"seasons"`
}

// IDs はエピソードIDの一覧を返す。
func (e Episodes) IDs() []string {
	ret := make([]string, 0, len(e))
	for i := range e {
		ret = append(ret, e[i].ID)
	}
	return ret
}
