package http

import (
	"net/http"
	"strings"
)

// maxEpisodeIDs は 1 回のリクエストで受け付ける episodeID の上限。
const maxEpisodeIDs = 100

// episodeIDs はクエリの episodeIds (カンマ区切り) を取り出す。1〜maxEpisodeIDs 件でなければ false。
func episodeIDs(r *http.Request) ([]string, bool) {
	raw := r.URL.Query().Get("episodeIds")
	if raw == "" {
		return nil, false
	}
	parts := strings.Split(raw, ",")
	ids := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			ids = append(ids, p)
		}
	}
	if len(ids) == 0 || len(ids) > maxEpisodeIDs {
		return nil, false
	}
	return ids, true
}
