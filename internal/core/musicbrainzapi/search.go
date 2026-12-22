package musicbrainzapi

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"wired/internal/core/audio"
	"wired/internal/core/metatagfields"
)

// searchResponse is the recording search JSON payload.
type searchResponse struct {
	Recordings []searchRecording `json:"recordings"`
}

// searchRecording is one recording entry of the search payload.
type searchRecording struct {
	ID           string         `json:"id"`
	Title        string         `json:"title"`
	Score        int            `json:"score"`
	ArtistCredit []artistCredit `json:"artist-credit"`
	Releases     []releaseStub  `json:"releases"`
}

// artistCredit is one credited artist name and the phrase joining it to the next.
type artistCredit struct {
	Name       string `json:"name"`
	JoinPhrase string `json:"joinphrase"`
	Artist     artist `json:"artist"`
}

// artist is the artist carried by an artist credit entry.
type artist struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// releaseStub is a release entry attached to a recording or search result.
type releaseStub struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Date   string `json:"date"`
	Status string `json:"status"`
}

// searchCandidate is one recording match returned by a MusicBrainz search.
type searchCandidate struct {
	recordingID string
	score       int
	releaseID   string
}

// Lookup resolves the metatags of a track, retrying transient failures up to maxAttempts times.
func (client *Client) Lookup(
	ctx context.Context,
	metatags audio.Metatags,
	maxAttempts int,
	progress *LookupProgress,
) (TrackMetadata, error) {
	if maxAttempts < 1 {
		return TrackMetadata{}, fmt.Errorf("[musicbrainzapi:Lookup] maxAttempts must be at least 1, got %d", maxAttempts)
	}

	var lastErr error
	for attempt := range maxAttempts {
		if attempt > 0 {
			if err := waitForRetry(ctx, client.retryBackoff); err != nil {
				return TrackMetadata{}, err
			}
		}

		if progress != nil {
			progress.SetAttempt(attempt + 1)
		}

		metadata, err := client.lookupOnce(ctx, metatags)
		if err == nil {
			return metadata, nil
		}
		if !isRetryableLookupError(err) {
			return TrackMetadata{}, err
		}

		lastErr = err
	}

	return TrackMetadata{}, lastErr
}

// lookupOnce resolves the metatags of a track without retrying.
func (client *Client) lookupOnce(ctx context.Context, metatags audio.Metatags) (TrackMetadata, error) {
	recordingID := firstTagValue(metatags, musicBrainzTrackID)
	if recordingID != "" {
		metadata, err := client.resolveRecording(ctx, metatags, recordingID, preferredReleaseID(metatags))
		if err == nil {
			return metadata, nil
		}

		if !errors.Is(err, ErrNoMatch) {
			return TrackMetadata{}, err
		}
	}

	candidates, err := client.searchRecordings(ctx, metatags)
	if err != nil {
		return TrackMetadata{}, err
	}
	if len(candidates) == 0 {
		return TrackMetadata{}, ErrNoMatch
	}

	// TODO: this case needs to be addressed somehow eventually...
	if !isUnambiguous(candidates) {
		return TrackMetadata{}, ErrAmbiguous
	}

	topCandidate := candidates[0]
	return client.resolveRecording(ctx, metatags, topCandidate.recordingID, topCandidate.releaseID)
}

// isRetryableLookupError reports whether a lookup failure is retriable.
func isRetryableLookupError(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	if errors.Is(err, ErrNoMatch) || errors.Is(err, ErrAmbiguous) {
		return false
	}

	var retryable *retryableError
	return errors.Is(err, ErrUnavailable) || errors.As(err, &retryable)
}

// searchRecordings queries the recording search endpoint and returns the matches sorted by descending score.
func (client *Client) searchRecordings(ctx context.Context, metatags audio.Metatags) ([]searchCandidate, error) {
	queryParts := make([]string, 0, 3)

	if title := firstTagValue(metatags, metatagfields.TitleProperty); title != "" {
		queryParts = append(queryParts, "recording:"+luceneQuote(title))
	}
	if artist := firstTagValue(metatags, metatagfields.ArtistProperty); artist != "" {
		queryParts = append(queryParts, "artist:"+luceneQuote(artist))
	}
	if album := firstTagValue(metatags, metatagfields.AlbumProperty); album != "" {
		queryParts = append(queryParts, "release:"+luceneQuote(album))
	}
	if len(queryParts) == 0 {
		return nil, errors.New("missing title, artist, and album tags")
	}

	params := url.Values{}
	params.Set("query", strings.Join(queryParts, " AND "))
	params.Set("limit", strconv.Itoa(searchLimit))

	responseBody, err := client.get(ctx, "recording/", params)
	if err != nil {
		return nil, err
	}

	var response searchResponse
	if err = decodeResponse(responseBody, &response); err != nil {
		return nil, err
	}

	album := firstTagValue(metatags, metatagfields.AlbumProperty)
	preferredRelease := preferredReleaseID(metatags)

	candidates := make([]searchCandidate, 0, len(response.Recordings))
	for _, recording := range response.Recordings {
		releaseID := candidateRelease(recording.Releases, preferredRelease, album)

		candidates = append(candidates, searchCandidate{
			recordingID: recording.ID,
			score:       recording.Score,
			releaseID:   releaseID,
		})
	}

	sort.SliceStable(candidates, func(left int, right int) bool {
		return candidates[left].score > candidates[right].score
	})

	return candidates, nil
}

// isUnambiguous reports whether the top candidate is a confident enough match to select without asking the user.
func isUnambiguous(candidates []searchCandidate) bool {
	if len(candidates) == 1 {
		return true
	}

	return candidates[0].score >= minAutoMatchScore && candidates[0].score-candidates[1].score >= minAutoMatchLead
}

// candidateRelease picks the release matching the file's release tag, then the album tag, falling back to the first release.
func candidateRelease(releases []releaseStub, preferredReleaseID string, album string) string {
	if len(releases) == 0 {
		return ""
	}

	if preferredReleaseID != "" {
		for _, release := range releases {
			if release.ID == preferredReleaseID {
				return release.ID
			}
		}
	}

	for _, release := range releases {
		if strings.TrimSpace(album) != "" && strings.EqualFold(strings.TrimSpace(release.Title), strings.TrimSpace(album)) {
			return release.ID
		}
	}

	return releases[0].ID
}

// luceneQuote quotes a value for a MusicBrainz Lucene query.
func luceneQuote(value string) string {
	escaper := strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	return `"` + escaper.Replace(value) + `"`
}

// joinArtistCredit renders an artist credit array into its joined display name.
func joinArtistCredit(credits []artistCredit) string {
	var joined strings.Builder

	for _, credit := range credits {
		joined.WriteString(creditName(credit))
		joined.WriteString(credit.JoinPhrase)
	}

	return strings.TrimSpace(joined.String())
}

// artistCreditNames returns each credited artist display name, in order.
func artistCreditNames(credits []artistCredit) []string {
	names := make([]string, 0, len(credits))
	for _, credit := range credits {
		name := creditName(credit)
		if name != "" {
			names = append(names, name)
		}
	}

	return names
}

// creditName returns the credit's display name, falling back to the underlying artist name.
func creditName(credit artistCredit) string {
	if credit.Name != "" {
		return credit.Name
	}

	return credit.Artist.Name
}

// firstTagValue returns the first trimmed value with content from the first present property in properties.
func firstTagValue(metatags audio.Metatags, properties ...string) string {
	for _, property := range properties {
		for _, value := range metatags[property] {
			trimmedValue := strings.TrimSpace(value)
			if trimmedValue != "" {
				return trimmedValue
			}
		}
	}

	return ""
}

// preferredReleaseID returns the release ID tag carried by the file, if any.
func preferredReleaseID(metatags audio.Metatags) string {
	return firstTagValue(metatags, musicBrainzAlbumID, musicBrainzReleaseID)
}
