// Package memory は、シードデータをメモリ上に持つ repository の実装。
package memory

import (
	"sort"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/entity"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/hash"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/repository"
)

var _ repository.Catalog = (*Catalog)(nil)

type Catalog struct {
	series     map[string]*entity.SeriesStats
	top        []*entity.SeriesStats
	topByGenre map[string][]*entity.SeriesStats
}

// 人気は「エピソードが多い作品ほど高い」という単純な規則 (作品ごとの揺らぎを少し足す)。
func NewCatalog(series []entity.Series) *Catalog {
	c := &Catalog{
		series:     make(map[string]*entity.SeriesStats, len(series)),
		topByGenre: map[string][]*entity.SeriesStats{},
	}

	type scored struct {
		stats *entity.SeriesStats
		score float64
	}
	all := make([]scored, 0, len(series))
	for _, s := range series {
		stats := &entity.SeriesStats{Series: s}
		c.series[s.ID] = stats
		score := float64(s.EpisodeCount+1) * (0.5 + float64(hash.String(s.ID)%1000)/1000)
		all = append(all, scored{stats: stats, score: score})
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].score != all[j].score {
			return all[i].score > all[j].score
		}
		return all[i].stats.ID < all[j].stats.ID
	})
	for i, a := range all {
		a.stats.Rank = i + 1
		if a.stats.FirstEpisodeID == "" {
			continue
		}
		c.top = append(c.top, a.stats)
		c.topByGenre[a.stats.GenreID] = append(c.topByGenre[a.stats.GenreID], a.stats)
	}
	return c
}

func (c *Catalog) Series(id string) (*entity.SeriesStats, bool) {
	s, ok := c.series[id]
	return s, ok
}

func (c *Catalog) SeriesCount() int { return len(c.series) }

func (c *Catalog) Top() []*entity.SeriesStats { return c.top }

func (c *Catalog) TopByGenre(genreID string) []*entity.SeriesStats { return c.topByGenre[genreID] }
