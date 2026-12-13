package http

import (
	"net/http"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/external-api/pkg/usecase"
)

func (s *Service) listRecommendations(w http.ResponseWriter, r *http.Request) {
	ids, ok := episodeIDs(r)
	if !ok {
		badRequest(w)
		return
	}
	resp, err := s.usecase.ListRecommendations(r.Context(), &usecase.ListRequest{EpisodeIDs: ids})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}
