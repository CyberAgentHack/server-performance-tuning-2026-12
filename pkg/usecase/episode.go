package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/entity"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/errcode"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/external"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/repository"
	"github.com/aws/aws-xray-sdk-go/xray"
	"golang.org/x/sync/errgroup"
)

type ListEpisodesRequest struct {
	Limit    int
	Offset   int
	SeasonID string
	SeriesID string
}

type ListEpisodesResponse struct {
	Episodes entity.Episodes
	Series   entity.SeriesMulti
	Seasons  entity.Seasons
}

func (u *UsecaseImpl) ListEpisodes(ctx context.Context, req *ListEpisodesRequest) (*ListEpisodesResponse, error) {
	ctx, seg := xray.BeginSubsegment(ctx, "usecase.UsecaseImpl#ListEpisodes")
	defer seg.Close(nil)

	// リクエストのパラメータ (limit/offset/seasonId/seriesId) をキーに、レスポンス全体を Valkey に入れる。
	key := fmt.Sprintf("episodes:%v", req)
	resp := &ListEpisodesResponse{}
	hit, err := u.valkey.Get(ctx, key, resp)
	if err != nil {
		return nil, errcode.New(err)
	}
	if hit {
		return resp, nil
	}

	// 同じキーの同時リクエストは、DB と外部 API への問い合わせを 1 回にまとめる (キャッシュスタンピード対策)。
	v, err, _ := u.group.Do(key, func() (any, error) {
		// 待っている間に、別のリクエストがキャッシュに入れたかもしれない。
		cached := &ListEpisodesResponse{}
		if hit, err := u.valkey.Get(ctx, key, cached); err == nil && hit {
			return cached, nil
		}
		r, err := u.listEpisodes(ctx, req)
		if err != nil {
			return nil, err
		}
		u.valkey.Set(ctx, key, r, episodesCacheTTL)
		return r, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(*ListEpisodesResponse), nil
}

const episodesCacheTTL = 10 * time.Second

func (u *UsecaseImpl) listEpisodes(ctx context.Context, req *ListEpisodesRequest) (*ListEpisodesResponse, error) {
	params := &repository.ListEpisodesParams{
		Limit:    req.Limit,
		Offset:   req.Offset,
		SeasonID: req.SeasonID,
	}
	episodes, err := u.db.Episode.List(ctx, params)
	if err != nil {
		return nil, errcode.New(err)
	}

	// 重複を除いた ID を集めて、1 回のクエリで取得する (N+1 の解消)。
	seriesIDs := make([]string, 0, len(episodes))
	seasonIDs := make([]string, 0, len(episodes))
	seenSeries := map[string]struct{}{}
	seenSeasons := map[string]struct{}{}
	for _, e := range episodes {
		if _, ok := seenSeries[e.SeriesID]; !ok {
			seenSeries[e.SeriesID] = struct{}{}
			seriesIDs = append(seriesIDs, e.SeriesID)
		}
		if e.SeasonID == nil {
			continue
		}
		if _, ok := seenSeasons[*e.SeasonID]; !ok {
			seenSeasons[*e.SeasonID] = struct{}{}
			seasonIDs = append(seasonIDs, *e.SeasonID)
		}
	}
	series, err := u.db.Series.BatchGet(ctx, seriesIDs)
	if err != nil {
		return nil, errcode.New(err)
	}
	seasons, err := u.db.Season.BatchGet(ctx, seasonIDs)
	if err != nil {
		return nil, errcode.New(err)
	}

	episodeIDs := episodes.IDs()
	// 互いに依存しない外部 API 呼び出しを並列にする。
	var (
		ads   []external.Ad
		views []external.View
		recs  []external.Recommendation
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() (err error) {
		ads, err = u.external.ListAds(gctx, episodeIDs)
		return err
	})
	g.Go(func() (err error) {
		views, err = u.external.ListViews(gctx, episodeIDs)
		return err
	})
	g.Go(func() (err error) {
		recs, err = u.external.ListRecommendations(gctx, episodeIDs)
		return err
	})
	if err := g.Wait(); err != nil {
		return nil, errcode.New(err)
	}
	external.MergeIntoEpisodes(episodes, ads, views, recs)

	u.sendViewEvents(ctx, episodeIDs)

	resp := &ListEpisodesResponse{
		Episodes: episodes,
		Series:   series,
		Seasons:  seasons,
	}
	sanitizeListEpisodes(resp)
	return resp, nil
}
