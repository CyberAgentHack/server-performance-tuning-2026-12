package db

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/entity"
)

var seasonNumRe = regexp.MustCompile(`_s(\d+)$`)

func columnIndex(header []string, name string) (int, error) {
	for i, h := range header {
		if strings.EqualFold(strings.TrimSpace(h), name) {
			return i, nil
		}
	}
	return -1, fmt.Errorf("column %q not found in %v", name, header)
}

func readCSV(path string, cols []string, fn func(vals []string)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	idx := make([]int, len(cols))
	for i, c := range cols {
		if idx[i], err = columnIndex(header, c); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		vals := make([]string, len(cols))
		for i, j := range idx {
			if j < len(rec) {
				vals[i] = rec[j]
			}
		}
		fn(vals)
	}
}

// LoadCSV は dir の series.csv と episodes.csv から作品のシードデータを作る。
func LoadCSV(dir string) ([]entity.Series, error) {
	byID := map[string]*entity.Series{}
	var order []string
	err := readCSV(filepath.Join(dir, "series.csv"), []string{"SeriesID", "GenreID"}, func(v []string) {
		if _, ok := byID[v[0]]; !ok {
			order = append(order, v[0])
		}
		byID[v[0]] = &entity.Series{ID: v[0], GenreID: v[1]}
	})
	if err != nil {
		return nil, err
	}

	type first struct {
		season, order int
		id            string
	}
	firsts := map[string]first{}
	err = readCSV(filepath.Join(dir, "episodes.csv"), []string{"EpisodeID", "SeasonID", "SeriesID", "DisplayOrder"}, func(v []string) {
		s, ok := byID[v[2]]
		if !ok {
			return // 作品が series.csv にないエピソードは無視
		}
		s.EpisodeCount++
		season := math.MaxInt32
		if m := seasonNumRe.FindStringSubmatch(v[1]); m != nil {
			season, _ = strconv.Atoi(m[1])
		}
		ord, _ := strconv.Atoi(v[3])
		if f, ok := firsts[v[2]]; !ok || season < f.season || (season == f.season && ord < f.order) {
			firsts[v[2]] = first{season: season, order: ord, id: v[0]}
		}
	})
	if err != nil {
		return nil, err
	}

	series := make([]entity.Series, 0, len(order))
	for _, id := range order {
		s := byID[id]
		s.FirstEpisodeID = firsts[id].id
		series = append(series, *s)
	}
	return series, nil
}
