package memory

import (
	"testing"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/db"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/entity"
)

func TestCatalog(t *testing.T) {
	c := NewCatalog(db.Synthetic())
	if c.SeriesCount() != 5000 {
		t.Fatalf("count = %d", c.SeriesCount())
	}
	op, ok := c.Series("374-745")
	if !ok || op.Rank > 5 {
		t.Fatalf("ONE PIECE = %+v (ok=%v), want top 5", op, ok)
	}
	if _, ok := c.Series("nope"); ok {
		t.Error("unknown series should not be found")
	}

	// 順位は 1..N で重複しない
	ranks := map[int]bool{}
	for i := 1; i <= 5000; i++ {
		ranks[i] = false
	}
	for _, s := range c.series {
		if _, ok := ranks[s.Rank]; !ok || ranks[s.Rank] {
			t.Fatalf("bad or duplicated rank %d", s.Rank)
		}
		ranks[s.Rank] = true
	}

	// Top は、エピソードがある作品だけを人気順に並べる (全作品にエピソードがある)
	if len(c.Top()) != 5000 {
		t.Errorf("top = %d, want 5000", len(c.Top()))
	}
	for i, s := range c.Top() {
		if s.FirstEpisodeID == "" {
			t.Errorf("series without episodes in Top: %s", s.ID)
		}
		if i > 0 && c.Top()[i-1].Rank >= s.Rank {
			t.Errorf("Top is not sorted at %d", i)
		}
	}
	for _, s := range c.TopByGenre(op.GenreID) {
		if s.GenreID != op.GenreID {
			t.Errorf("TopByGenre returned %s of genre %s", s.ID, s.GenreID)
		}
	}
}

func TestCatalogRankByEpisodeCount(t *testing.T) {
	c := NewCatalog([]entity.Series{
		{ID: "small", GenreID: "g", EpisodeCount: 1, FirstEpisodeID: "small_s1_p1"},
		{ID: "huge", GenreID: "g", EpisodeCount: 100000, FirstEpisodeID: "huge_s1_p1"},
		{ID: "none", GenreID: "g"},
	})
	huge, _ := c.Series("huge")
	small, _ := c.Series("small")
	none, _ := c.Series("none")
	if !(huge.Rank < small.Rank && small.Rank < none.Rank) {
		t.Errorf("ranks: huge=%d small=%d none=%d", huge.Rank, small.Rank, none.Rank)
	}
}
