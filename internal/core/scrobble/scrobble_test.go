package scrobble

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScrobbleSignsAndPostsRequest(t *testing.T) {
	t.Parallel()

	playedAt := time.Unix(1287140447, 0).UTC()
	client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
		require.NoError(t, request.ParseForm())

		assert.Equal(t, http.MethodPost, request.Method)
		assert.Equal(t, userAgent, request.Header.Get("User-Agent"))

		form := request.PostForm
		assert.Equal(t, "track.scrobble", form.Get("method"))
		assert.Equal(t, apiKey, form.Get("api_key"))
		assert.Equal(t, "json", form.Get("format"))
		assert.Equal(t, "session123", form.Get("sk"))
		assert.Equal(t, "fishmans", form.Get("artist"))
		assert.Equal(t, "long season", form.Get("track"))
		assert.Equal(t, "98.12.28", form.Get("album"))
		assert.Equal(t, "3", form.Get("trackNumber"))
		assert.Equal(t, "215", form.Get("duration"))
		assert.Equal(t, "1287140447", form.Get("timestamp"))

		params := map[string]string{}
		for name := range form {
			if name == "api_sig" {
				continue
			}

			params[name] = form.Get(name)
		}
		assert.Equal(t, sign(params), form.Get("api_sig"))

		_, _ = writer.Write([]byte(`{"scrobbles":{"@attr":{"accepted":1,"ignored":0}}}`))
	})

	client.SetSession("session123", "listener")
	err := client.Scrobble(context.Background(), ScrobbleTrack{
		Artist:      "fishmans",
		Title:       "long season",
		Album:       "98.12.28",
		TrackNumber: "3",
		Duration:    215,
		Timestamp:   playedAt,
	})

	require.NoError(t, err)
}

func TestScrobbleOmitsEmptyOptionalParams(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
		require.NoError(t, request.ParseForm())

		form := request.PostForm
		assert.False(t, form.Has("album"))
		assert.False(t, form.Has("trackNumber"))
		assert.False(t, form.Has("duration"))

		_, _ = writer.Write([]byte(`{"scrobbles":{"@attr":{"accepted":1,"ignored":0}}}`))
	})

	client.SetSession("session123", "listener")
	err := client.Scrobble(context.Background(), ScrobbleTrack{
		Artist:    "fishmans",
		Title:     "long season",
		Timestamp: time.Unix(1287140447, 0).UTC(),
	})

	require.NoError(t, err)
}

func TestScrobbleOmitsZeroTrackNumber(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
		require.NoError(t, request.ParseForm())

		assert.False(t, request.PostForm.Has("trackNumber"))

		_, _ = writer.Write([]byte(`{"scrobbles":{"@attr":{"accepted":1,"ignored":0}}}`))
	})

	client.SetSession("session123", "listener")
	err := client.Scrobble(context.Background(), ScrobbleTrack{
		Artist:      "fishmans",
		Title:       "long season",
		TrackNumber: "0",
		Timestamp:   time.Unix(1287140447, 0).UTC(),
	})

	require.NoError(t, err)
}

func TestScrobbleRequiresSession(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, jsonHandler(`{"scrobbles":{"@attr":{"accepted":1,"ignored":0}}}`))
	err := client.Scrobble(context.Background(), ScrobbleTrack{Artist: "fishmans", Title: "long season"})

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidSessionKey)
}

func TestScrobbleMapsAPIError(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, jsonHandler(`{"error":9,"message":"invalid session key"}`))
	client.SetSession("session123", "listener")

	err := client.Scrobble(context.Background(), ScrobbleTrack{Artist: "fishmans", Title: "long season"})

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidSessionKey)
	assert.Contains(t, err.Error(), "reauthenticate")
}

func TestScrobbleMapsGenericAPIError(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, jsonHandler(`{"error":16,"message":"service unavailable"}`))
	client.SetSession("session123", "listener")

	err := client.Scrobble(context.Background(), ScrobbleTrack{Artist: "fishmans", Title: "long season"})

	require.Error(t, err)
	assert.NotErrorIs(t, err, ErrInvalidSessionKey)
	assert.Contains(t, err.Error(), "api error 16")
}

func TestMeetsScrobbleThreshold(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		elapsed         time.Duration
		durationSeconds int
		want            bool
	}{
		{
			name:            "half of a two minutes long track meets the threshold",
			elapsed:         100 * time.Second,
			durationSeconds: 200,
			want:            true,
		},
		{
			name:            "just below 60 seconds does not",
			elapsed:         59 * time.Second,
			durationSeconds: 200,
			want:            false,
		},
		{
			name:            "a short track under 30 seconds never scrobbles",
			elapsed:         25 * time.Second,
			durationSeconds: 29,
			want:            false,
		},
		{
			name:            "a 30 second track never scrobbles even when fully played",
			elapsed:         30 * time.Second,
			durationSeconds: 30,
			want:            false,
		},
		{
			name:            "the 1 minute minimum scrobbles a very long track",
			elapsed:         1 * time.Minute,
			durationSeconds: 1200,
			want:            true,
		},
		{
			name:            "below the 1 minute min on a very long track does not",
			elapsed:         59 * time.Second,
			durationSeconds: 1200,
			want:            false,
		},
		{
			name:            "an unknown duration falls back to 30 seconds elapsed",
			elapsed:         30 * time.Second,
			durationSeconds: 0,
			want:            true,
		},
		{
			name:            "an unknown duration below 30 seconds elapsed does not",
			elapsed:         29 * time.Second,
			durationSeconds: 0,
			want:            false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.want, MeetsScrobbleThreshold(test.elapsed, test.durationSeconds))
		})
	}
}
