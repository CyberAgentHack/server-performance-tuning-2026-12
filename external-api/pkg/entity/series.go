package entity

// Series は、external-api が持っている作品のシードデータ (1 作品分)。
type Series struct {
	ID             string
	GenreID        string
	EpisodeCount   int
	FirstEpisodeID string // おすすめとして返すエピソード (最初のシーズンの第1話)。エピソードがなければ空
}

// SeriesStats は、Series に人気順位を加えたもの。
type SeriesStats struct {
	Series
	Rank int // 人気順位 (1 が一番人気)
}
