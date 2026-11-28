package http

import (
	"encoding/json"
	"net/http"
)

// maxBodyBytes は、イベントのリクエストボディの上限。
const maxBodyBytes = 1 << 20

type postEventsRequest struct {
	EpisodeIDs []string `json:"episodeIds"`
}

// postEvents は、閲覧イベントを受け付ける。
// メッセージ基盤 (Pub/Sub など) への送信を模して、受け付けるまでに待ち時間がかかる。中身は保存しない。
func (s *Service) postEvents(w http.ResponseWriter, r *http.Request) {
	var req postEventsRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&req); err != nil ||
		len(req.EpisodeIDs) == 0 || len(req.EpisodeIDs) > maxEpisodeIDs {
		badRequest(w)
		return
	}
	if err := s.sleep(r.Context(), next(s.latency[latencyEvents], s.rnd)); err != nil {
		return // クライアントが切断した
	}
	writeJSON(w, http.StatusAccepted, map[string]int{"accepted": len(req.EpisodeIDs)})
}
