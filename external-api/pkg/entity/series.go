package entity

type Series struct {
	ID             string
	GenreID        string
	EpisodeCount   int
	FirstEpisodeID string // おすすめとして返すエピソード (最初のシーズンの第1話)。エピソードがなければ空
}

type SeriesStats struct {
	Series
	Rank int // 人気順位 (1 が一番人気)
}
