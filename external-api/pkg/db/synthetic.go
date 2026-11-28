package db

import (
	"fmt"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/entity"
)

// Synthetic は、アプリのリポジトリの pkg/db/sql/seed.sql と同じ規則で作る作品のシードデータ。
// ローカルの docker compose でも AWS でも、DB (seed.sql から作ったスナップショット) と同じ内容になる。
//
// 作品・シーズン・エピソードの規則を変えるときは、seed.sql と両方を変えること。
// 全作品にエピソードがあり、大型・中型・小型の 3 段階に分かれる。
//
//	i = 1..5       大型 (ONE PIECE など)。10 シーズン × 1,000 話
//	i = 6..500     中型。(3 + i%8) シーズン × (80 + i%5*10) 話
//	i = 501..5000  小型。(1 + i%3) シーズン × (8 + i%9) 話
const syntheticSeriesCount = 5000

var syntheticGenreIDs = [...]string{
	"976-755", "878-285", "51-872", "816-680", "719-306", "861-477", "749-102", "116-303",
	"495-197", "269-428", "995-56", "475-259", "706-86", "897-309", "956-116", "992-340",
	"119-780", "811-945", "467-571", "958-752", "12-750", "923-392",
}

var syntheticNamedSeriesIDs = [...]string{"374-745", "77-257", "937-848", "703-400", "565-598"}

func syntheticSeriesID(i int) string {
	if i <= len(syntheticNamedSeriesIDs) {
		return syntheticNamedSeriesIDs[i-1]
	}
	return fmt.Sprintf("%d-%d", i, (i*37)%900+100)
}

func syntheticSeasonCount(i int) int {
	switch {
	case i <= 5:
		return 10
	case i <= 500:
		return 3 + i%8
	default:
		return 1 + i%3
	}
}

func syntheticEpisodesPerSeason(i int) int {
	switch {
	case i <= 5:
		return 1000
	case i <= 500:
		return 80 + (i%5)*10
	default:
		return 8 + i%9
	}
}

func Synthetic() []entity.Series {
	series := make([]entity.Series, 0, syntheticSeriesCount)
	for i := 1; i <= syntheticSeriesCount; i++ {
		id := syntheticSeriesID(i)
		perSeason := syntheticEpisodesPerSeason(i)
		s := entity.Series{
			ID:           id,
			GenreID:      syntheticGenreIDs[(i-1)%len(syntheticGenreIDs)],
			EpisodeCount: syntheticSeasonCount(i) * perSeason,
		}
		if perSeason > 0 {
			s.FirstEpisodeID = id + "_s1_p1"
		}
		series = append(series, s)
	}
	return series
}
