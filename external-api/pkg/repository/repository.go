package repository

import "github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/entity"

// Catalog は、作品のシードデータへのアクセスを表す。
type Catalog interface {
	// Series は作品を返す。なければ false。
	Series(id string) (*entity.SeriesStats, bool)
	// SeriesCount は作品の数を返す。
	SeriesCount() int
	// Top はエピソードがある作品を、人気順に返す。
	Top() []*entity.SeriesStats
	// TopByGenre はエピソードがある作品を、ジャンルで絞って人気順に返す。
	TopByGenre(genreID string) []*entity.SeriesStats
}
