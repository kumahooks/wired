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

// Lookup resolves the metatags of a track. It tries the mirror first and falls back to MusicBrainz only when the mirror returns no match.
func (client *Client) Lookup(
	ctx context.Context,
	metatags audio.Metatags,
	maxAttempts int,
	progress *LookupProgress,
) (TrackMetadata, error) {
	if maxAttempts < 1 {
		return TrackMetadata{}, fmt.Errorf(
			"[musicbrainzapi:Lookup] maxAttempts must be at least 1, got %d",
			maxAttempts,
		)
	}

	mirror, musicBrainz := client.providers()
	attemptOffset := 0

	if mirror != nil {
		metadata, attemptsUsed, err := lookupWithRetries(ctx, mirror, metatags, maxAttempts, progress, attemptOffset)
		attemptOffset += attemptsUsed
		if !errors.Is(err, ErrNoMatch) {
			return metadata, err
		}
	}

	metadata, _, err := lookupWithRetries(ctx, musicBrainz, metatags, maxAttempts, progress, attemptOffset)
	return metadata, err
}

// lookupWithRetries resolves a track against one endpoint, retrying transient failures up to maxAttempts times.
func lookupWithRetries(
	ctx context.Context,
	provider *backend,
	metatags audio.Metatags,
	maxAttempts int,
	progress *LookupProgress,
	attemptOffset int,
) (TrackMetadata, int, error) {
	var lastErr error
	for attempt := range maxAttempts {
		if attempt > 0 {
			if err := waitForRetry(ctx, provider.retryBackoff); err != nil {
				return TrackMetadata{}, attempt, err
			}
		}

		if progress != nil {
			progress.SetAttempt(attemptOffset + attempt + 1)
		}

		metadata, err := provider.lookupOnce(ctx, metatags)
		if err == nil {
			return metadata, attempt + 1, nil
		}
		if !isRetryableLookupError(err) {
			return TrackMetadata{}, attempt + 1, err
		}

		lastErr = err
	}

	return TrackMetadata{}, maxAttempts, lastErr
}

// lookupOnce resolves the metatags of a track without retrying.
func (backend *backend) lookupOnce(ctx context.Context, metatags audio.Metatags) (TrackMetadata, error) {
	recordingID := firstTagValue(metatags, musicBrainzTrackID)
	if recordingID != "" {
		metadata, err := backend.resolveRecording(ctx, metatags, recordingID, preferredReleaseID(metatags))
		if err == nil {
			return metadata, nil
		}

		if !errors.Is(err, ErrNoMatch) {
			return TrackMetadata{}, err
		}
	}

	candidates, err := backend.searchRecordings(ctx, metatags)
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
	return backend.resolveRecording(ctx, metatags, topCandidate.recordingID, topCandidate.releaseID)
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
func (backend *backend) searchRecordings(ctx context.Context, metatags audio.Metatags) ([]searchCandidate, error) {
	queries, err := backend.searchQueries(metatags)
	if err != nil {
		return nil, err
	}

	for _, query := range queries {
		candidates, err := backend.searchRecordingQuery(ctx, query, metatags)
		if err != nil {
			return nil, err
		}
		if len(candidates) > 0 {
			return candidates, nil
		}
	}

	return nil, nil
}

// searchQueries returns the ordered search queries for one provider.
func (backend *backend) searchQueries(metatags audio.Metatags) ([]string, error) {
	title := firstTagValue(metatags, metatagfields.TitleProperty)
	artist := firstTagValue(metatags, metatagfields.ArtistProperty)
	album := firstTagValue(metatags, metatagfields.AlbumProperty)

	if backend.progressiveSearch {
		if title == "" {
			return nil, ErrNoMatch
		}

		return progressiveSearchQueries(title, artist, album), nil
	}

	queryParts := make([]string, 0, 3)
	if title != "" {
		queryParts = append(queryParts, recordingQueryPart(title))
	}
	if artist != "" {
		queryParts = append(queryParts, artistQueryPart(artist))
	}
	if album != "" {
		queryParts = append(queryParts, releaseQueryPart(album))
	}
	if len(queryParts) == 0 {
		return nil, errors.New("missing title, artist, and album tags")
	}

	return []string{strings.Join(queryParts, " AND ")}, nil
}

// searchRecordingQuery runs one recording search query and decodes its candidates.
func (backend *backend) searchRecordingQuery(
	ctx context.Context,
	query string,
	metatags audio.Metatags,
) ([]searchCandidate, error) {
	params := url.Values{}
	params.Set("query", query)
	params.Set("limit", strconv.Itoa(searchLimit))

	responseBody, err := backend.get(ctx, "recording/", params)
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

// progressiveSearchQueries builds the primary mirror queries from most to least specific, dropping empty and duplicate stages.
func progressiveSearchQueries(title string, artist string, album string) []string {
	recordingPart := recordingQueryPart(title)
	artistPart := ""
	if artist != "" {
		artistPart = artistQueryPart(artist)
	}
	releasePart := ""
	if album != "" {
		releasePart = releaseQueryPart(album)
	}

	candidates := make([]string, 0, 4)
	if artistPart != "" && releasePart != "" {
		candidates = append(candidates, strings.Join([]string{recordingPart, artistPart, releasePart}, " AND "))
	}
	if releasePart != "" {
		candidates = append(candidates, strings.Join([]string{recordingPart, releasePart}, " AND "))
	}
	if artistPart != "" {
		candidates = append(candidates, strings.Join([]string{recordingPart, artistPart}, " AND "))
	}
	candidates = append(candidates, recordingPart)

	queries := make([]string, 0, len(candidates))
	seen := make(map[string]bool, len(candidates))
	for _, query := range candidates {
		if seen[query] {
			continue
		}
		seen[query] = true
		queries = append(queries, query)
	}

	return queries
}

// recordingQueryPart builds the recording title query field.
func recordingQueryPart(title string) string {
	return "recording:" + luceneQuote(title)
}

// artistQueryPart builds the artist query field.
func artistQueryPart(artist string) string {
	return "artist:" + luceneQuote(artist)
}

// releaseQueryPart builds the release query field.
func releaseQueryPart(album string) string {
	return "release:" + luceneQuote(album)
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
		if strings.TrimSpace(album) != "" &&
			strings.EqualFold(strings.TrimSpace(release.Title), strings.TrimSpace(album)) {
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
