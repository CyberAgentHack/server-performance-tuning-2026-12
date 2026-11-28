// Package external は、アプリが依存する「外部サービス」(広告・視聴数・おすすめ) のクライアント。
//
// 外部サービスは別チーム・別会社が運用しているものという想定で、
// 手元のコードでは遅さそのものを直せない点がポイント。
// (ハンズオンでは external-api が代役を務める)
package external

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-xray-sdk-go/xray"
)

// Ad は広告 (CM枠) の情報。
type Ad struct {
	EpisodeID string  `json:"episodeId"`
	AdSlots   []int32 `json:"adSlots"` // CM を挿入する位置 (秒)
}

// View は視聴数・人気の情報。
type View struct {
	EpisodeID string `json:"episodeId"`
	ViewCount int64  `json:"viewCount"`
	Rank      int32  `json:"rank"`
}

// Recommendation はおすすめの情報。
type Recommendation struct {
	EpisodeID   string   `json:"episodeId"`
	Recommended []string `json:"recommendedEpisodeIds"`
}

// Client は外部サービスへのアクセスを表す。いずれも複数のエピソードIDをまとめて渡す。
type Client interface {
	ListAds(ctx context.Context, episodeIDs []string) ([]Ad, error)
	ListViews(ctx context.Context, episodeIDs []string) ([]View, error)
	ListRecommendations(ctx context.Context, episodeIDs []string) ([]Recommendation, error)

	// SendViewEvents は、エピソードが閲覧されたというイベントを、メッセージ基盤に送る。
	SendViewEvents(ctx context.Context, episodeIDs []string) error
}

var _ Client = (*HTTPClient)(nil)

// HTTPClient は HTTP で外部サービスを呼ぶ Client。
type HTTPClient struct {
	endpoint string
	client   *http.Client
}

func NewHTTPClient(endpoint string) *HTTPClient {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	// 既定 (ホストあたり 2) だと、負荷時にコネクションを張り直し続けてしまうので増やしておく。
	tr.MaxIdleConns = 200
	tr.MaxIdleConnsPerHost = 100
	return &HTTPClient{
		endpoint: strings.TrimRight(endpoint, "/"),
		client:   &http.Client{Transport: tr, Timeout: 5 * time.Second},
	}
}

func (c *HTTPClient) ListAds(ctx context.Context, episodeIDs []string) ([]Ad, error) {
	ctx, seg := xray.BeginSubsegment(ctx, "external.HTTPClient#ListAds")
	defer seg.Close(nil)

	var body struct {
		Ads []Ad `json:"ads"`
	}
	if err := c.get(ctx, "/ads", episodeIDs, &body); err != nil {
		return nil, err
	}
	return body.Ads, nil
}

func (c *HTTPClient) ListViews(ctx context.Context, episodeIDs []string) ([]View, error) {
	ctx, seg := xray.BeginSubsegment(ctx, "external.HTTPClient#ListViews")
	defer seg.Close(nil)

	var body struct {
		Views []View `json:"views"`
	}
	if err := c.get(ctx, "/views", episodeIDs, &body); err != nil {
		return nil, err
	}
	return body.Views, nil
}

func (c *HTTPClient) ListRecommendations(ctx context.Context, episodeIDs []string) ([]Recommendation, error) {
	ctx, seg := xray.BeginSubsegment(ctx, "external.HTTPClient#ListRecommendations")
	defer seg.Close(nil)

	var body struct {
		Recommendations []Recommendation `json:"recommendations"`
	}
	if err := c.get(ctx, "/recommendations", episodeIDs, &body); err != nil {
		return nil, err
	}
	return body.Recommendations, nil
}

func (c *HTTPClient) SendViewEvents(ctx context.Context, episodeIDs []string) error {
	ctx, seg := xray.BeginSubsegment(ctx, "external.HTTPClient#SendViewEvents")
	defer seg.Close(nil)

	if len(episodeIDs) == 0 {
		return nil
	}

	body, err := json.Marshal(map[string][]string{"episodeIds": episodeIDs})
	if err != nil {
		return fmt.Errorf("external: marshal events: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint+"/events", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("external: new request /events: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("external: request /events: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusAccepted {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return fmt.Errorf("external: /events returned %d: %s", res.StatusCode, msg)
	}
	_, _ = io.Copy(io.Discard, res.Body) // コネクションを使い回すため、読み切る
	return nil
}

func (c *HTTPClient) get(ctx context.Context, path string, episodeIDs []string, out any) error {
	if len(episodeIDs) == 0 {
		return nil
	}

	q := url.Values{}
	q.Set("episodeIds", strings.Join(episodeIDs, ","))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint+path+"?"+q.Encode(), nil)
	if err != nil {
		return fmt.Errorf("external: new request %s: %w", path, err)
	}

	res, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("external: request %s: %w", path, err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return fmt.Errorf("external: %s returned %d: %s", path, res.StatusCode, msg)
	}
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		return fmt.Errorf("external: decode %s: %w", path, err)
	}
	return nil
}
