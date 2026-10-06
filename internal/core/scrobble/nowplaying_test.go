package scrobble

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateNowPlayingSignsAndPostsRequest(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
		require.NoError(t, request.ParseForm())

		assert.Equal(t, http.MethodPost, request.Method)
		assert.Equal(t, userAgent, request.Header.Get("User-Agent"))

		form := request.PostForm
		assert.Equal(t, "track.updateNowPlaying", form.Get("method"))
		assert.Equal(t, apiKey, form.Get("api_key"))
		assert.Equal(t, "json", form.Get("format"))
		assert.Equal(t, "session123", form.Get("sk"))
		assert.Equal(t, "fishmans", form.Get("artist"))
		assert.Equal(t, "long season", form.Get("track"))
		assert.Equal(t, "98.12.28", form.Get("album"))
		assert.Equal(t, "3", form.Get("trackNumber"))
		assert.Equal(t, "215", form.Get("duration"))

		params := map[string]string{}
		for name := range form {
			if name == "api_sig" {
				continue
			}

			params[name] = form.Get(name)
		}
		assert.Equal(t, sign(params), form.Get("api_sig"))

		_, _ = writer.Write([]byte(`{"nowplaying":{}}`))
	})

	client.SetSession("session123", "listener")
	err := client.UpdateNowPlaying(context.Background(), NowPlayingTrack{
		Artist:      "fishmans",
		Title:       "long season",
		Album:       "98.12.28",
		TrackNumber: "3",
		Duration:    215,
	})

	require.NoError(t, err)
}

func TestUpdateNowPlayingOmitsEmptyOptionalParams(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
		require.NoError(t, request.ParseForm())

		form := request.PostForm
		assert.False(t, form.Has("album"))
		assert.False(t, form.Has("trackNumber"))
		assert.False(t, form.Has("duration"))

		_, _ = writer.Write([]byte(`{"nowplaying":{}}`))
	})

	client.SetSession("session123", "listener")
	err := client.UpdateNowPlaying(context.Background(), NowPlayingTrack{Artist: "fishmans", Title: "long season"})

	require.NoError(t, err)
}

func TestUpdateNowPlayingOmitsZeroTrackNumber(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
		require.NoError(t, request.ParseForm())

		assert.False(t, request.PostForm.Has("trackNumber"))

		_, _ = writer.Write([]byte(`{"nowplaying":{}}`))
	})

	client.SetSession("session123", "listener")
	err := client.UpdateNowPlaying(context.Background(), NowPlayingTrack{Artist: "fishmans", Title: "long season", TrackNumber: "0"})

	require.NoError(t, err)
}

func TestUpdateNowPlayingRequiresSession(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, jsonHandler(`{"nowplaying":{}}`))
	err := client.UpdateNowPlaying(context.Background(), NowPlayingTrack{Artist: "fishmans", Title: "long season"})

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidSessionKey)
}

func TestUpdateNowPlayingMapsAPIError(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, jsonHandler(`{"error":9,"message":"invalid session key"}`))
	client.SetSession("session123", "listener")

	err := client.UpdateNowPlaying(context.Background(), NowPlayingTrack{Artist: "fishmans", Title: "long season"})

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidSessionKey)
	assert.Contains(t, err.Error(), "reauthenticate")
}

func TestUpdateNowPlayingMapsGenericAPIError(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, jsonHandler(`{"error":16,"message":"service unavailable"}`))
	client.SetSession("session123", "listener")

	err := client.UpdateNowPlaying(context.Background(), NowPlayingTrack{Artist: "fishmans", Title: "long season"})

	require.Error(t, err)
	assert.NotErrorIs(t, err, ErrInvalidSessionKey)
	assert.Contains(t, err.Error(), "api error 16")
}
