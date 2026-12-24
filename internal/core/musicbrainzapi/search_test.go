package musicbrainzapi

import (
	"context"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/core/audio"
	"wired/internal/core/metatagfields"
)

// searchMetatags builds a tag set that forces the search path.
func searchMetatags() audio.Metatags {
	return audio.Metatags{
		metatagfields.TitleProperty:  {"Xtal"},
		metatagfields.ArtistProperty: {"Aphex Twin"},
		metatagfields.AlbumProperty:  {"Selected Ambient Works 85-92"},
	}
}

// singleSearchResult returns a search payload with one high-scoring recording.
func singleSearchResult(recordingID string) string {
	return `{"recordings":[{"id":"` + recordingID + `","title":"Xtal","score":100,"releases":[]}]}`
}

func TestLookupRetriesTransientFailuresUntilSuccess(t *testing.T) {
	t.Parallel()

	var searchCalls atomic.Int32
	var mutex sync.Mutex
	observedAttempts := []int{}
	progress := NewLookupProgress(3)

	client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/recording/":
			mutex.Lock()
			observedAttempts = append(observedAttempts, progress.Attempt())
			mutex.Unlock()

			if searchCalls.Add(1) == 1 {
				writer.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			_, _ = writer.Write([]byte(singleSearchResult("rec-found")))
		case "/recording/rec-found":
			_, _ = writer.Write(
				[]byte(`{"id":"rec-found","title":"Xtal","artist-credit":[{"name":"Aphex Twin"}],"releases":[]}`),
			)
		default:
			t.Errorf("unexpected request path %s", request.URL.Path)
			writer.WriteHeader(http.StatusNotFound)
		}
	})

	metadata, err := client.Lookup(context.Background(), searchMetatags(), 3, progress)

	require.NoError(t, err)
	assert.Equal(t, "Xtal", metadata.Title)
	assert.Equal(t, "Aphex Twin", metadata.Artist)
	assert.Equal(t, int32(2), searchCalls.Load())

	mutex.Lock()
	assert.Equal(t, []int{1, 2}, observedAttempts)
	mutex.Unlock()

	assert.Equal(t, 2, progress.Attempt())
	assert.Equal(t, 6, progress.Total())
}

func TestLookupRetriesDecodeFailures(t *testing.T) {
	t.Parallel()

	var searchCalls atomic.Int32
	client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/recording/":
			if searchCalls.Add(1) == 1 {
				_, _ = writer.Write([]byte(`{"recordings":`))
				return
			}
			_, _ = writer.Write([]byte(singleSearchResult("rec-found")))
		case "/recording/rec-found":
			_, _ = writer.Write([]byte(`{"id":"rec-found","title":"Xtal","releases":[]}`))
		}
	})

	progress := NewLookupProgress(2)
	metadata, err := client.Lookup(context.Background(), searchMetatags(), 2, progress)

	require.NoError(t, err)
	assert.Equal(t, "Xtal", metadata.Title)
	assert.Equal(t, int32(2), searchCalls.Load())
	assert.Equal(t, 2, progress.Attempt())
}

func TestLookupExhaustsAttempts(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	client := newTestClient(t, func(writer http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writer.WriteHeader(http.StatusServiceUnavailable)
	})

	progress := NewLookupProgress(3)
	_, err := client.Lookup(context.Background(), searchMetatags(), 3, progress)

	require.ErrorIs(t, err, ErrUnavailable)
	assert.Equal(t, int32(3), calls.Load())
	assert.Equal(t, 3, progress.Attempt())
}

func TestLookupStopsOnNonRetryableErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		handler      http.HandlerFunc
		cancelBefore bool
		wantErrorIs  error
		wantContains string
		wantCalls    int32
	}{
		{
			name: "no match",
			handler: func(writer http.ResponseWriter, _ *http.Request) {
				writer.WriteHeader(http.StatusNotFound)
			},
			wantErrorIs: ErrNoMatch,
			wantCalls:   1,
		},
		{
			name: "ambiguous",
			handler: jsonHandler(`{"recordings":[
				{"id":"rec-1","title":"A","score":95},
				{"id":"rec-2","title":"B","score":92}
			]}`),
			wantErrorIs: ErrAmbiguous,
			wantCalls:   1,
		},
		{
			name: "generic status",
			handler: func(writer http.ResponseWriter, _ *http.Request) {
				writer.WriteHeader(http.StatusBadRequest)
			},
			wantContains: "400",
			wantCalls:    1,
		},
		{
			name:         "canceled context",
			handler:      statusHandler(http.StatusOK, `{}`),
			cancelBefore: true,
			wantErrorIs:  context.Canceled,
			wantCalls:    0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var calls atomic.Int32
			client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
				calls.Add(1)
				test.handler(writer, request)
			})

			requestContext := context.Background()
			if test.cancelBefore {
				var cancel context.CancelFunc
				requestContext, cancel = context.WithCancel(requestContext)
				cancel()
			}

			_, err := client.Lookup(requestContext, searchMetatags(), 3, NewLookupProgress(3))

			require.Error(t, err)
			if test.wantErrorIs != nil {
				assert.ErrorIs(t, err, test.wantErrorIs)
			}
			if test.wantContains != "" {
				assert.Contains(t, err.Error(), test.wantContains)
			}
			assert.Equal(t, test.wantCalls, calls.Load())
		})
	}
}

func TestLookupBackoffCancellation(t *testing.T) {
	t.Parallel()

	requestContext, cancel := context.WithCancel(context.Background())
	var calls atomic.Int32
	client := newTestClient(t, func(writer http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writer.WriteHeader(http.StatusServiceUnavailable)
		cancel()
	})
	client.musicBrainz.retryBackoff = time.Hour

	progress := NewLookupProgress(3)
	_, err := client.Lookup(requestContext, searchMetatags(), 3, progress)

	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, int32(1), calls.Load())
	assert.Equal(t, 1, progress.Attempt())
}

func TestLookupInvalidMaxAttempts(t *testing.T) {
	t.Parallel()

	var called atomic.Bool
	client := newTestClient(t, func(writer http.ResponseWriter, _ *http.Request) {
		called.Store(true)
		writer.WriteHeader(http.StatusOK)
	})

	for _, maxAttempts := range []int{0, -1} {
		_, err := client.Lookup(context.Background(), searchMetatags(), maxAttempts, nil)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "maxAttempts must be at least 1")
		assert.False(t, called.Load())
	}
}

func TestLookupToleratesNilProgress(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/recording/":
			_, _ = writer.Write([]byte(singleSearchResult("rec-found")))
		case "/recording/rec-found":
			_, _ = writer.Write([]byte(`{"id":"rec-found","title":"Xtal","releases":[]}`))
		}
	})

	metadata, err := client.Lookup(context.Background(), searchMetatags(), 2, nil)

	require.NoError(t, err)
	assert.Equal(t, "Xtal", metadata.Title)
}

func TestSearchRecordingsBuildsQuery(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, "/recording/", request.URL.Path)
		assert.Equal(
			t,
			`recording:"Xtal" AND artist:"Aphex Twin" AND release:"Selected Ambient Works 85-92"`,
			request.URL.Query().Get("query"),
		)
		assert.Equal(t, "5", request.URL.Query().Get("limit"))
		_, _ = writer.Write([]byte(`{"recordings":[]}`))
	})

	candidates, err := client.musicBrainz.searchRecordings(context.Background(), searchMetatags())

	require.NoError(t, err)
	assert.Empty(t, candidates)
}

func TestSearchRecordingsRequiresAtLeastOneTag(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, jsonHandler(`{"recordings":[]}`))

	_, err := client.musicBrainz.searchRecordings(context.Background(), audio.Metatags{})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing title, artist, and album tags")
}

func TestSearchRecordingsSortsCandidatesByDescendingScoreStable(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, jsonHandler(`{
		"recordings": [
			{"id": "rec-70", "score": 70, "releases": []},
			{"id": "rec-95a", "score": 95, "releases": []},
			{"id": "rec-90", "score": 90, "releases": []},
			{"id": "rec-95b", "score": 95, "releases": []}
		]
	}`))

	candidates, err := client.musicBrainz.searchRecordings(context.Background(), searchMetatags())

	require.NoError(t, err)
	require.Len(t, candidates, 4)
	assert.Equal(t, []string{"rec-95a", "rec-95b", "rec-90", "rec-70"}, []string{
		candidates[0].recordingID,
		candidates[1].recordingID,
		candidates[2].recordingID,
		candidates[3].recordingID,
	})
}

func TestSearchRecordingsChoosesCandidateRelease(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, jsonHandler(`{
		"recordings": [
			{
				"id": "rec-1",
				"score": 100,
				"releases": [
					{"id": "rel-wrong", "title": "Wrong"},
					{"id": "rel-preferred", "title": "Preferred"},
					{"id": "rel-album", "title": "Album"}
				]
			}
		]
	}`))

	metatags := audio.Metatags{
		metatagfields.TitleProperty: {"Xtal"},
		musicBrainzReleaseID:        {"rel-preferred"},
		metatagfields.AlbumProperty: {"Album"},
	}

	candidates, err := client.musicBrainz.searchRecordings(context.Background(), metatags)

	require.NoError(t, err)
	require.Len(t, candidates, 1)
	assert.Equal(t, "rec-1", candidates[0].recordingID)
	assert.Equal(t, "rel-preferred", candidates[0].releaseID)
}

func TestIsUnambiguous(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		candidates []searchCandidate
		want       bool
	}{
		{
			name:       "single candidate always unambiguous",
			candidates: []searchCandidate{{recordingID: "rec-1", score: 10}},
			want:       true,
		},
		{
			name: "high score with enough lead",
			candidates: []searchCandidate{
				{recordingID: "rec-1", score: 90},
				{recordingID: "rec-2", score: 80},
			},
			want: true,
		},
		{
			name: "score below threshold",
			candidates: []searchCandidate{
				{recordingID: "rec-1", score: 89},
				{recordingID: "rec-2", score: 10},
			},
			want: false,
		},
		{
			name: "lead below threshold",
			candidates: []searchCandidate{
				{recordingID: "rec-1", score: 95},
				{recordingID: "rec-2", score: 86},
			},
			want: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.want, isUnambiguous(test.candidates))
		})
	}
}

func TestLuceneQuote(t *testing.T) {
	t.Parallel()

	tests := []struct {
		value string
		want  string
	}{
		{value: "Xtal", want: `"Xtal"`},
		{value: `He said "hi"`, want: `"He said \"hi\""`},
		{value: `a\b`, want: `"a\\b"`},
	}

	for _, test := range tests {
		assert.Equal(t, test.want, luceneQuote(test.value))
	}
}
