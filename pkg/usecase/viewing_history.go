package usecase

import (
	"context"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/entity"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/errcode"
	"github.com/aws/aws-xray-sdk-go/xray"
)

type BatchGetViewingHistoriesRequest struct {
	UserID     string   `validate:"required"`
	EpisodeIDs []string `validate:"required"`
}

type BatchGetViewingHistoriesResponse struct {
	ViewingHistories entity.ViewingHistories
}

func (u *UsecaseImpl) BatchGetViewingHistories(ctx context.Context, req *BatchGetViewingHistoriesRequest) (*BatchGetViewingHistoriesResponse, error) {
	ctx, seg := xray.BeginSubsegment(ctx, "usecase.UsecaseImpl#BatchGetViewingHistories")
	defer seg.Close(nil)

	if err := u.validate.Struct(req); err != nil {
		return nil, errcode.New(err)
	}

	found, err := u.db.ViewingHistory.BatchGet(ctx, req.EpisodeIDs, req.UserID)
	if err != nil {
		return nil, errcode.New(err)
	}

	// 以前の Get と同じレスポンスにするため、リクエストの順に並べ、行がないものは空の値で埋める。
	byEpisode := make(map[string]*entity.ViewingHistory, len(found))
	for _, v := range found {
		byEpisode[v.EpisodeID] = v
	}
	viewingHistories := make(entity.ViewingHistories, 0, len(req.EpisodeIDs))
	for _, episodeID := range req.EpisodeIDs {
		v, ok := byEpisode[episodeID]
		if !ok {
			v = &entity.ViewingHistory{}
		}
		viewingHistories = append(viewingHistories, v)
	}

	return &BatchGetViewingHistoriesResponse{ViewingHistories: viewingHistories}, nil
}
