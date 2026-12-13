package usecase

import (
	"regexp"
	"strconv"
)

var episodeIDRe = regexp.MustCompile(`^(.+)_s\d+_p(\d+)$`)

// parseEpisodeID は "374-745_s1_p3" を ("374-745", 3) に分ける。
func parseEpisodeID(id string) (seriesID string, number int, ok bool) {
	m := episodeIDRe.FindStringSubmatch(id)
	if m == nil {
		return "", 0, false
	}
	n, _ := strconv.Atoi(m[2])
	return m[1], n, true
}
