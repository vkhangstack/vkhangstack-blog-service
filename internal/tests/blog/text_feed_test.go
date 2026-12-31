package blog

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
)

type publicFeeds struct {
	Total int              `json:"total"`
	Feeds []map[string]any `json:"feeds"`
}

func TestTextFeedLifecycle(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	public := func() publicFeeds {
		var got publicFeeds
		require.Zero(t, e.get(t, "/v1/blog/text-feeds?published_only=false", &got))
		return got
	}

	empty := public()
	require.NotNil(t, empty.Feeds, "an empty list must be [], not null")

	first, err := e.feeds.Create(ctx, "1", domain.SaveTextFeedRequest{Content: "first", Published: true})
	require.NoError(t, err)
	hidden, err := e.feeds.Create(ctx, "1", domain.SaveTextFeedRequest{Content: "hidden"})
	require.NoError(t, err)

	got := public()
	require.Equal(t, 1, got.Total)
	require.Equal(t, "first", got.Feeds[0]["content"])
	require.NotContains(t, got.Feeds[0], "created_by")
	all, total, err := e.feeds.List(ctx, domain.TextFeedFilter{})
	require.NoError(t, err)
	require.Equal(t, 2, total)
	require.Len(t, all, 2)

	// Publishing puts an entry on top; editing a published one keeps its date.
	_, err = e.feeds.Update(ctx, "2", hidden.ID, domain.SaveTextFeedRequest{Content: "second", Published: true})
	require.NoError(t, err)
	edited, err := e.feeds.Update(ctx, "2", first.ID, domain.SaveTextFeedRequest{Content: "first, edited", Published: true})
	require.NoError(t, err)
	require.WithinDuration(t, *first.PublishedAt, *edited.PublishedAt, 1000)
	got = public()
	require.Equal(t, "second", got.Feeds[0]["content"])
	require.Equal(t, "first, edited", got.Feeds[1]["content"])

	_, err = e.feeds.Update(ctx, "2", first.ID, domain.SaveTextFeedRequest{Content: "first"})
	require.NoError(t, err)
	require.Equal(t, 1, public().Total)

	require.NoError(t, e.feeds.Delete(ctx, hidden.ID))
	require.Zero(t, public().Total)
	require.ErrorIs(t, e.feeds.Delete(ctx, hidden.ID), domain.ErrTextFeedNotFound)
	_, err = e.feeds.Update(ctx, "1", hidden.ID, domain.SaveTextFeedRequest{Content: "x"})
	require.ErrorIs(t, err, domain.ErrTextFeedNotFound)
}
