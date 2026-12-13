package usecase

import (
	"context"
	"strconv"
	"testing"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/db"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/repository/memory"
)

func newTestUsecase() *UsecaseImpl { return NewUsecase(memory.NewCatalog(db.Synthetic())) }

func TestParseEpisodeID(t *testing.T) {
	sid, n, ok := parseEpisodeID("374-745_s12_p340")
	if !ok || sid != "374-745" || n != 340 {
		t.Fatalf("got %q %d %v", sid, n, ok)
	}
	if _, _, ok := parseEpisodeID("not-an-episode"); ok {
		t.Fatal("expected !ok")
	}
}

func TestListAds(t *testing.T) {
	u := newTestUsecase()
	resp, err := u.ListAds(context.Background(), &ListRequest{EpisodeIDs: []string{"a", "b"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Ads) != 2 || resp.Ads[0].EpisodeID != "a" || len(resp.Ads[0].AdSlots) < 2 {
		t.Fatalf("ads = %+v", resp.Ads)
	}
	again, _ := u.ListAds(context.Background(), &ListRequest{EpisodeIDs: []string{"a"}})
	if again.Ads[0].AdSlots[0] != resp.Ads[0].AdSlots[0] {
		t.Error("not deterministic")
	}
}

func TestViewStats(t *testing.T) {
	u := newTestUsecase()
	topCount, topRank := u.viewStats("374-745_s1_p1")
	laterCount, _ := u.viewStats("374-745_s1_p400")
	if laterCount >= topCount {
		t.Errorf("later episodes should have fewer views: p1=%d p400=%d", topCount, laterCount)
	}
	// 人気下位 (エピソードのない作品) より、人気作品のほうが視聴数が多く、順位が高い
	lowCount, lowRank := u.viewStats("4000-" + strconv.Itoa((4000*37)%900+100) + "_s1_p1")
	if topCount <= lowCount || topRank >= lowRank {
		t.Errorf("popular series should rank higher: top=(%d,%d) low=(%d,%d)", topCount, topRank, lowCount, lowRank)
	}
	// 未知のIDでも値は返る (同じIDなら同じ値)
	a, ar := u.viewStats("unknown")
	b, br := u.viewStats("unknown")
	if a != b || ar != br || a <= 0 {
		t.Errorf("unknown id: %d/%d vs %d/%d", a, ar, b, br)
	}
}

func TestRecommend(t *testing.T) {
	u := newTestUsecase()
	firsts := map[string]bool{}
	for _, s := range db.Synthetic() {
		if s.FirstEpisodeID != "" {
			firsts[s.FirstEpisodeID] = true
		}
	}
	for _, id := range []string{"374-745_s1_p1", "77-257_s3_p10", "10-470_s1_p1", "unknown"} {
		rec := u.recommend(id)
		if len(rec) != 3 {
			t.Fatalf("%s: got %v", id, rec)
		}
		seen := map[string]bool{}
		sid, _, _ := parseEpisodeID(id)
		for _, r := range rec {
			if !firsts[r] {
				t.Errorf("%s: %s is not a real episode", id, r)
			}
			if seen[r] {
				t.Errorf("%s: duplicated %s", id, r)
			}
			seen[r] = true
			if rsid, _, _ := parseEpisodeID(r); rsid == sid {
				t.Errorf("%s: recommended its own series: %s", id, r)
			}
		}
		again := u.recommend(id)
		for i := range rec {
			if rec[i] != again[i] {
				t.Errorf("%s: not deterministic", id)
			}
		}
	}

	empty := NewUsecase(memory.NewCatalog(nil))
	if got := empty.recommend("x_s1_p1"); got == nil || len(got) != 0 {
		t.Errorf("empty catalog should give [] not nil: %#v", got)
	}
}
