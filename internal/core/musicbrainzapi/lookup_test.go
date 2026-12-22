package musicbrainzapi

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/core/audio"
	"wired/internal/core/metatagfields"
)

func TestLookupResolvesFromRecordingID(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/recording/rec-1":
			assert.Equal(t, "artist-credits releases genres tags", request.URL.Query().Get("inc"))
			_, _ = writer.Write([]byte(`{
				"id": "rec-1",
				"title": "Xtal",
				"artist-credit": [
					{"name": "Aphex Twin", "joinphrase": " & "},
					{"artist": {"name": "Richard D. James"}}
				],
				"releases": [
					{"id": "rel-1", "title": "Other"},
					{"id": "rel-2", "title": "Selected Ambient Works 85-92"}
				],
				"genres": [{"name": "ambient"}]
			}`))
		case "/release/rel-2":
			assert.Equal(t, "artist-credits labels recordings genres tags", request.URL.Query().Get("inc"))
			_, _ = writer.Write([]byte(`{
				"id": "rel-2",
				"title": "Selected Ambient Works 85-92",
				"date": "1992-02-12",
				"artist-credit": [{"name": "Aphex Twin"}],
				"label-info": [
					{"label": null},
					{"label": {"id": "label-1", "name": " Apollo "}}
				],
				"media": [
					{
						"position": 1,
						"track-count": 13,
						"tracks": [
							{
								"id": "track-1",
								"position": 1,
								"number": "A1",
								"title": "Xtal",
								"recording": {"id": "rec-1"}
							}
						]
					}
				],
				"genres": [{"name": "IDM"}, {"name": "ambient"}]
			}`))
		default:
			t.Errorf("unexpected request path %s", request.URL.Path)
			writer.WriteHeader(http.StatusNotFound)
		}
	})

	metadata, err := client.Lookup(
		context.Background(),
		audio.Metatags{
			"MUSICBRAINZ_TRACKID":       {"rec-1"},
			"MUSICBRAINZ_RELEASEID":     {"rel-2"},
			metatagfields.AlbumProperty: {"Selected Ambient Works 85-92"},
		},
		1,
		NewLookupProgress(1),
	)

	require.NoError(t, err)
	assert.Equal(t, TrackMetadata{
		Title:       "Xtal",
		Album:       "Selected Ambient Works 85-92",
		Artist:      "Aphex Twin & Richard D. James",
		AlbumArtist: "Aphex Twin",
		Artists:     []string{"Aphex Twin", "Richard D. James"},
		TrackNumber: "1",
		TrackTotal:  "13",
		Date:        "1992-02-12",
		Label:       "Apollo",
		Genres:      []string{"ambient", "IDM"},
	}, metadata)
}

func TestLookupFallsBackToSearchWhenRecordingIDMissing(t *testing.T) {
	t.Parallel()

	var recordingMissingCalled atomic.Bool
	client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/recording/rec-missing":
			recordingMissingCalled.Store(true)
			writer.WriteHeader(http.StatusNotFound)
		case "/recording/":
			_, _ = writer.Write([]byte(`{
				"recordings": [
					{"id": "rec-found", "title": "Xtal", "score": 100, "releases": []}
				]
			}`))
		case "/recording/rec-found":
			_, _ = writer.Write([]byte(`{
				"id": "rec-found",
				"title": "Found",
				"artist-credit": [{"name": "Aphex Twin"}],
				"releases": []
			}`))
		default:
			t.Errorf("unexpected request path %s", request.URL.Path)
			writer.WriteHeader(http.StatusNotFound)
		}
	})

	metadata, err := client.Lookup(
		context.Background(),
		audio.Metatags{
			"MUSICBRAINZ_TRACKID":        {"rec-missing"},
			metatagfields.TitleProperty:  {"Xtal"},
			metatagfields.ArtistProperty: {"Aphex Twin"},
		},
		1,
		NewLookupProgress(1),
	)

	require.NoError(t, err)
	assert.True(t, recordingMissingCalled.Load(), "the tag recording lookup must run first")
	assert.Equal(t, "Found", metadata.Title)
	assert.Equal(t, "Aphex Twin", metadata.Artist)
}

func TestLookupReportsRecordingFailure(t *testing.T) {
	t.Parallel()

	var searchCalled atomic.Bool
	client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/recording/" {
			searchCalled.Store(true)
		}
		writer.WriteHeader(http.StatusBadRequest)
	})

	_, err := client.Lookup(
		context.Background(),
		audio.Metatags{
			"MUSICBRAINZ_TRACKID":       {"rec-1"},
			metatagfields.TitleProperty: {"Xtal"},
		},
		1,
		NewLookupProgress(1),
	)

	require.Error(t, err)
	assert.False(t, searchCalled.Load(), "a non-404 recording failure must not fall back to search")
	assert.Contains(t, err.Error(), "400")
}

func TestLookupReleaseNotFoundStillReturnsRecordingMetadata(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/recording/rec-1":
			_, _ = writer.Write([]byte(`{
				"id": "rec-1",
				"title": "Xtal",
				"artist-credit": [{"name": "Aphex Twin"}],
				"releases": [{"id": "rel-1", "title": "Missing Release"}]
			}`))
		case "/release/rel-1":
			writer.WriteHeader(http.StatusNotFound)
		default:
			t.Errorf("unexpected request path %s", request.URL.Path)
			writer.WriteHeader(http.StatusNotFound)
		}
	})

	metadata, err := client.Lookup(
		context.Background(),
		audio.Metatags{"MUSICBRAINZ_TRACKID": {"rec-1"}},
		1,
		NewLookupProgress(1),
	)

	require.NoError(t, err)
	assert.Equal(t, "Xtal", metadata.Title)
	assert.Equal(t, "Aphex Twin", metadata.Artist)
	assert.Empty(t, metadata.Album)
}

func TestLookupReleaseFailurePropagates(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/recording/rec-1":
			_, _ = writer.Write([]byte(`{
				"id": "rec-1",
				"title": "Xtal",
				"releases": [{"id": "rel-1", "title": "Broken Release"}]
			}`))
		case "/release/rel-1":
			writer.WriteHeader(http.StatusBadRequest)
		}
	})

	_, err := client.Lookup(
		context.Background(),
		audio.Metatags{"MUSICBRAINZ_TRACKID": {"rec-1"}},
		1,
		NewLookupProgress(1),
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "400")
}

func TestChooseReleaseID(t *testing.T) {
	t.Parallel()

	releases := []releaseStub{
		{ID: "rel-1", Title: "First"},
		{ID: "rel-2", Title: "Second Album"},
	}

	tests := []struct {
		name               string
		releases           []releaseStub
		preferredReleaseID string
		album              string
		want               string
	}{
		{
			name:               "preferred release wins",
			releases:           releases,
			preferredReleaseID: "rel-2",
			album:              "First",
			want:               "rel-2",
		},
		{
			name:               "preferred release missing falls through to album",
			releases:           releases,
			preferredReleaseID: "rel-unknown",
			album:              " second album ",
			want:               "rel-2",
		},
		{
			name:               "missing preferred with no releases keeps preferred",
			releases:           nil,
			preferredReleaseID: "rel-2",
			want:               "rel-2",
		},
		{
			name:     "album match is case insensitive and trimmed",
			releases: releases,
			album:    " SECOND ALBUM ",
			want:     "rel-2",
		},
		{
			name:     "first release is the fallback",
			releases: releases,
			album:    "Missing",
			want:     "rel-1",
		},
		{
			name:     "no releases returns empty",
			releases: nil,
			album:    "First",
			want:     "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got := chooseReleaseID(test.releases, test.preferredReleaseID, test.album)
			assert.Equal(t, test.want, got)
		})
	}
}

// testReleaseTrack builds a release track assigned to a recording.
func testReleaseTrack(position int, number string, title string, recordingID string) releaseTrack {
	var track releaseTrack
	track.Position = position
	track.Number = number
	track.Title = title
	track.Recording.ID = recordingID

	return track
}

func TestFindReleaseTrack(t *testing.T) {
	t.Parallel()

	media := []medium{
		{
			Position:   1,
			TrackCount: 2,
			Tracks: []releaseTrack{
				testReleaseTrack(1, "A1", "Other Song", "rec-other"),
				testReleaseTrack(2, "A2", "Xtal", "rec-xtal"),
			},
		},
	}

	t.Run("matches recording ID", func(t *testing.T) {
		t.Parallel()

		track, disc, found := findReleaseTrack(media, "rec-xtal", "Different Title")

		require.True(t, found)
		assert.Equal(t, "rec-xtal", track.Recording.ID)
		assert.Equal(t, 1, disc.Position)
	})

	t.Run("falls back to title match", func(t *testing.T) {
		t.Parallel()

		track, _, found := findReleaseTrack(media, "rec-missing", " xtal ")

		require.True(t, found)
		assert.Equal(t, "rec-xtal", track.Recording.ID)
		assert.Equal(t, 2, track.Position)
	})

	t.Run("missing returns false", func(t *testing.T) {
		t.Parallel()

		_, _, found := findReleaseTrack(media, "rec-missing", "Missing")

		assert.False(t, found)
	})
}

func TestTrackNumber(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "4", trackNumber(releaseTrack{Position: 4, Number: "A2"}))
	assert.Equal(t, "A2", trackNumber(releaseTrack{Position: 0, Number: " A2 "}))
	assert.Empty(t, trackNumber(releaseTrack{Position: 0, Number: "   "}))
}

func TestFirstLabelName(t *testing.T) {
	t.Parallel()

	labelInfos := []labelInfo{
		{Label: nil},
		{Label: &label{Name: "   "}},
		{Label: &label{Name: " Apollo "}},
		{Label: &label{Name: "Other"}},
	}

	assert.Equal(t, "Apollo", firstLabelName(labelInfos))
	assert.Empty(t, firstLabelName(nil))
}

func TestGenreNamesAndMergeGenres(t *testing.T) {
	t.Parallel()

	t.Run("genres preferred over tags", func(t *testing.T) {
		t.Parallel()

		got := genreNames(
			[]genreItem{{Name: " ambient "}, {Name: ""}},
			[]genreItem{{Name: "ignored"}},
		)
		assert.Equal(t, []string{"ambient"}, got)
	})

	t.Run("tags used when genres absent", func(t *testing.T) {
		t.Parallel()

		got := genreNames(nil, []genreItem{{Name: "idm"}, {Name: "ambient"}})
		assert.Equal(t, []string{"idm", "ambient"}, got)
	})

	t.Run("merge drops case-insensitive duplicates and blanks", func(t *testing.T) {
		t.Parallel()

		got := mergeGenres(
			[]string{"ambient", "", " IDM "},
			[]string{"AMBIENT", "techno", "idm"},
		)
		assert.Equal(t, []string{"ambient", "IDM", "techno"}, got)
	})
}

func TestArtistCreditHelpers(t *testing.T) {
	t.Parallel()

	credits := []artistCredit{
		{Name: "Aphex Twin", JoinPhrase: " & "},
		{Artist: artist{Name: "Richard D. James"}},
	}

	assert.Equal(t, "Aphex Twin & Richard D. James", joinArtistCredit(credits))
	assert.Equal(t, []string{"Aphex Twin", "Richard D. James"}, artistCreditNames(credits))
	assert.Equal(t, "Richard D. James", creditName(credits[1]))
	assert.Empty(t, joinArtistCredit(nil))
	assert.Empty(t, artistCreditNames([]artistCredit{{}}))
}

func TestFirstTagValueAndPreferredReleaseID(t *testing.T) {
	t.Parallel()

	metatags := audio.Metatags{
		"FIRST":  {"  ", "value"},
		"SECOND": {"other"},
	}

	assert.Equal(t, "value", firstTagValue(metatags, "MISSING", "FIRST", "SECOND"))
	assert.Empty(t, firstTagValue(metatags, "MISSING"))
	assert.Equal(t, "album-id", preferredReleaseID(audio.Metatags{
		musicBrainzAlbumID:   {"album-id"},
		musicBrainzReleaseID: {"release-id"},
	}))
	assert.Equal(t, "release-id", preferredReleaseID(audio.Metatags{
		musicBrainzReleaseID: {"release-id"},
	}))
	assert.Empty(t, preferredReleaseID(nil))
}
