package external

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/entity"
)

func TestHTTPClient(t *testing.T) {
	var gotPath, gotIDs string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotIDs = r.URL.Path, r.URL.Query().Get("episodeIds")
		switch r.URL.Path {
		case "/ads":
			_, _ = w.Write([]byte(`{"ads":[{"episodeId":"e1","adSlots":[300,900]}]}`))
		case "/views":
			_, _ = w.Write([]byte(`{"views":[{"episodeId":"e1","viewCount":42,"rank":3}]}`))
		case "/recommendations":
			_, _ = w.Write([]byte(`{"recommendations":[{"episodeId":"e1","recommendedEpisodeIds":["x","y"]}]}`))
		default:
			http.Error(w, "boom", http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	c := NewHTTPClient(srv.URL + "/")
	ctx := context.Background()

	ads, err := c.ListAds(ctx, []string{"e1", "e2"})
	require.NoError(t, err)
	require.Equal(t, []Ad{{EpisodeID: "e1", AdSlots: []int32{300, 900}}}, ads)
	require.Equal(t, "/ads", gotPath)
	require.Equal(t, "e1,e2", gotIDs)

	views, err := c.ListViews(ctx, []string{"e1"})
	require.NoError(t, err)
	require.Equal(t, []View{{EpisodeID: "e1", ViewCount: 42, Rank: 3}}, views)

	recs, err := c.ListRecommendations(ctx, []string{"e1"})
	require.NoError(t, err)
	require.Equal(t, []Recommendation{{EpisodeID: "e1", Recommended: []string{"x", "y"}}}, recs)
}

func TestHTTPClientSendViewEvents(t *testing.T) {
	var gotMethod, gotPath, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"accepted":2}`))
	}))
	defer srv.Close()

	c := NewHTTPClient(srv.URL)
	require.NoError(t, c.SendViewEvents(context.Background(), []string{"e1", "e2"}))
	require.Equal(t, http.MethodPost, gotMethod)
	require.Equal(t, "/events", gotPath)
	require.JSONEq(t, `{"episodeIds":["e1","e2"]}`, gotBody)

	gotPath = ""
	require.NoError(t, c.SendViewEvents(context.Background(), nil))
	require.Empty(t, gotPath)

	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer bad.Close()
	require.Error(t, NewHTTPClient(bad.URL).SendViewEvents(context.Background(), []string{"e1"}))
}

func TestHTTPClientEmptyIDsSkipsRequest(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	defer srv.Close()

	c := NewHTTPClient(srv.URL)
	ads, err := c.ListAds(context.Background(), nil)
	require.NoError(t, err)
	require.Empty(t, ads)
	require.False(t, called)
}

func TestHTTPClientErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/views" {
			_, _ = w.Write([]byte(`not json`))
			return
		}
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewHTTPClient(srv.URL)
	_, err := c.ListAds(context.Background(), []string{"e1"})
	require.ErrorContains(t, err, "500")

	_, err = c.ListViews(context.Background(), []string{"e1"})
	require.ErrorContains(t, err, "decode")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = c.ListRecommendations(ctx, []string{"e1"})
	require.Error(t, err)

	srv.Close()
	_, err = c.ListAds(context.Background(), []string{"e1"})
	require.Error(t, err)
}

func TestMergeIntoEpisodes(t *testing.T) {
	episodes := entity.Episodes{{ID: "e1"}, {ID: "e2"}, {ID: "e3"}}
	MergeIntoEpisodes(episodes,
		[]Ad{{EpisodeID: "e1", AdSlots: []int32{300}}, {EpisodeID: "e2", AdSlots: []int32{600}}},
		[]View{{EpisodeID: "e1", ViewCount: 10, Rank: 2}},
		[]Recommendation{{EpisodeID: "e2", Recommended: []string{"r1"}}},
	)

	require.Equal(t, &entity.Episode{ID: "e1", AdSlots: []int32{300}, ViewCount: 10, ViewRank: 2}, episodes[0])
	require.Equal(t, &entity.Episode{ID: "e2", AdSlots: []int32{600}, RecommendedEpisodeIDs: []string{"r1"}}, episodes[1])
	require.Equal(t, &entity.Episode{ID: "e3"}, episodes[2], "外部サービスが返さなかったエピソードは変わらない")
}

func TestEpisodesIDs(t *testing.T) {
	require.Equal(t, []string{"a", "b"}, entity.Episodes{{ID: "a"}, {ID: "b"}}.IDs())
	require.Empty(t, entity.Episodes{}.IDs())
}
