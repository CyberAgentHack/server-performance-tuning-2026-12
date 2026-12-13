package repository

import "github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/entity"

type Catalog interface {
	Series(id string) (*entity.SeriesStats, bool)
	SeriesCount() int
	// Top はエピソードがある作品を、人気順に返す。
	Top() []*entity.SeriesStats
	// TopByGenre はエピソードがある作品を、ジャンルで絞って人気順に返す。
	TopByGenre(genreID string) []*entity.SeriesStats
}
