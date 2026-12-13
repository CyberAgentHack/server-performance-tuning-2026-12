package db

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestSyntheticShape(t *testing.T) {
	series := Synthetic()
	if len(series) != syntheticSeriesCount {
		t.Fatalf("series = %d", len(series))
	}
	withEpisodes, total := 0, 0
	byID := map[string]int{}
	for _, s := range series {
		total += s.EpisodeCount
		byID[s.ID]++
		if s.EpisodeCount > 0 {
			withEpisodes++
			if s.FirstEpisodeID != s.ID+"_s1_p1" {
				t.Errorf("%s: first = %q", s.ID, s.FirstEpisodeID)
			}
		} else if s.FirstEpisodeID != "" {
			t.Errorf("%s: no episodes but first = %q", s.ID, s.FirstEpisodeID)
		}
	}
	for id, n := range byID {
		if n != 1 {
			t.Errorf("duplicated series id %s", id)
		}
	}
	// 全作品にエピソードがある
	if withEpisodes != syntheticSeriesCount {
		t.Errorf("series with episodes = %d, want %d", withEpisodes, syntheticSeriesCount)
	}
	if total != 482_520 {
		t.Errorf("episodes = %d, want 482520", total)
	}
	if series[0].ID != "374-745" || series[0].EpisodeCount != 10*1000 {
		t.Errorf("ONE PIECE = %+v", series[0])
	}
	if want := "4000-" + strconv.Itoa((4000*37)%900+100); series[3999].ID != want {
		t.Errorf("series[3999] = %q, want %q", series[3999].ID, want)
	}
}

func TestLoadCSV(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("series.csv", "SeriesID,DisplayName,Description,ImageURL,GenreID\n"+
		"a-1,作品A,\"説明,カンマ入り\",u,g1\n"+
		"b-2,作品B,d,u,g1\n"+
		"c-3,作品C,d,u,g2\n")
	// a-1 は s2 が先に出てくる。最初のシーズン (s1) の第 1 話が選ばれるはず
	write("episodes.csv", "EpisodeID,SeasonID,SeriesID,DisplayName,Description,ImageURL,DisplayOrder\n"+
		"a-1_s2_p1,a-1_s2,a-1,第1話,d,u,1\n"+
		"a-1_s1_p2,a-1_s1,a-1,第2話,d,u,2\n"+
		"a-1_s1_p1,a-1_s1,a-1,第1話,d,u,1\n"+
		"b-2_s1_p1,b-2_s1,b-2,第1話,d,u,1\n"+
		"zzz_s1_p1,zzz_s1,zzz,第1話,d,u,1\n") // series.csv にない作品は無視される

	series, err := LoadCSV(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(series) != 3 {
		t.Fatalf("series = %d", len(series))
	}
	if a := series[0]; a.ID != "a-1" || a.EpisodeCount != 3 || a.FirstEpisodeID != "a-1_s1_p1" || a.GenreID != "g1" {
		t.Errorf("a-1 = %+v", a)
	}
	if c := series[2]; c.EpisodeCount != 0 || c.FirstEpisodeID != "" {
		t.Errorf("c-3 = %+v", c)
	}

	if _, err := LoadCSV(t.TempDir()); err == nil {
		t.Error("missing files should fail")
	}
	write("series.csv", "SeriesID,Other\na-1,x\n")
	if _, err := LoadCSV(dir); err == nil {
		t.Error("missing column should fail")
	}
}
