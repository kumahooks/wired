package musicbrainzapi

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"

	"wired/internal/core/audio"
	"wired/internal/core/metatagfields"
)

// recordingLookupResponse is the recording lookup JSON payload.
type recordingLookupResponse struct {
	ID           string         `json:"id"`
	Title        string         `json:"title"`
	ArtistCredit []artistCredit `json:"artist-credit"`
	Releases     []releaseStub  `json:"releases"`
	Genres       []genreItem    `json:"genres"`
	Tags         []genreItem    `json:"tags"`
}

// releaseLookupResponse is the release lookup JSON payload.
type releaseLookupResponse struct {
	ID           string         `json:"id"`
	Title        string         `json:"title"`
	Date         string         `json:"date"`
	ArtistCredit []artistCredit `json:"artist-credit"`
	LabelInfo    []labelInfo    `json:"label-info"`
	Media        []medium       `json:"media"`
	Genres       []genreItem    `json:"genres"`
	Tags         []genreItem    `json:"tags"`
}

// genreItem is one genre or tag entry.
type genreItem struct {
	Name string `json:"name"`
}

// labelInfo is one release label entry.
type labelInfo struct {
	Label *label `json:"label"`
}

// label is the label carried by a label info entry.
type label struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// medium is one disc of a release.
type medium struct {
	Position   int            `json:"position"`
	TrackCount int            `json:"track-count"`
	Tracks     []releaseTrack `json:"tracks"`
}

// releaseTrack is one track of a release medium.
type releaseTrack struct {
	ID        string `json:"id"`
	Position  int    `json:"position"`
	Number    string `json:"number"`
	Title     string `json:"title"`
	Recording struct {
		ID string `json:"id"`
	} `json:"recording"`
}

// resolveRecording fetches a recording and its release metadata.
func (client *Client) resolveRecording(
	ctx context.Context,
	metatags audio.Metatags,
	recordingID string,
	preferredReleaseID string,
) (TrackMetadata, error) {
	params := url.Values{}
	params.Set("inc", "artist-credits releases genres tags")

	responseBody, err := client.get(
		ctx,
		"recording/"+url.PathEscape(recordingID),
		params,
	)
	if err != nil {
		return TrackMetadata{}, err
	}

	var recording recordingLookupResponse
	if err = decodeResponse(responseBody, &recording); err != nil {
		return TrackMetadata{}, err
	}

	metadata := TrackMetadata{
		Title:   recording.Title,
		Artist:  joinArtistCredit(recording.ArtistCredit),
		Artists: artistCreditNames(recording.ArtistCredit),
		Genres:  genreNames(recording.Genres, recording.Tags),
	}

	albumTag := firstTagValue(metatags, metatagfields.AlbumProperty)
	releaseID := chooseReleaseID(recording.Releases, preferredReleaseID, albumTag)
	if releaseID == "" {
		return metadata, nil
	}

	release, err := client.fetchRelease(ctx, releaseID)
	if err != nil {
		if errors.Is(err, ErrNoMatch) {
			return metadata, nil
		}

		return TrackMetadata{}, err
	}

	metadata.Album = release.Title
	metadata.AlbumArtist = joinArtistCredit(release.ArtistCredit)
	metadata.Date = release.Date
	metadata.Label = firstLabelName(release.LabelInfo)
	metadata.Genres = mergeGenres(metadata.Genres, genreNames(release.Genres, release.Tags))

	if track, medium, found := findReleaseTrack(release.Media, recording.ID, recording.Title); found {
		metadata.TrackNumber = trackNumber(track)
		if medium.TrackCount > 0 {
			metadata.TrackTotal = strconv.Itoa(medium.TrackCount)
		}
	}

	return metadata, nil
}

// fetchRelease fetches a release with its artist credits, labels, recordings, genres, and tags.
func (client *Client) fetchRelease(ctx context.Context, releaseID string) (releaseLookupResponse, error) {
	params := url.Values{}
	params.Set("inc", "artist-credits labels recordings genres tags")

	responseBody, err := client.get(
		ctx,
		"release/"+url.PathEscape(releaseID),
		params,
	)
	if err != nil {
		return releaseLookupResponse{}, err
	}

	var release releaseLookupResponse
	if err = decodeResponse(responseBody, &release); err != nil {
		return releaseLookupResponse{}, err
	}

	return release, nil
}

// chooseReleaseID selects the release to resolve metadata from, preferring the file's release tag, then the release
// matching the album tag, then the first release.
func chooseReleaseID(releases []releaseStub, preferredReleaseID string, album string) string {
	if preferredReleaseID != "" {
		for _, release := range releases {
			if release.ID == preferredReleaseID {
				return preferredReleaseID
			}
		}

		if len(releases) == 0 {
			return preferredReleaseID
		}
	}

	if strings.TrimSpace(album) != "" {
		for _, release := range releases {
			if strings.EqualFold(strings.TrimSpace(release.Title), strings.TrimSpace(album)) {
				return release.ID
			}
		}
	}

	if len(releases) == 0 {
		return ""
	}

	return releases[0].ID
}

// firstLabelName returns the first label name with a value on a release.
func firstLabelName(labelInfos []labelInfo) string {
	for _, labelInfo := range labelInfos {
		if labelInfo.Label == nil {
			continue
		}

		name := strings.TrimSpace(labelInfo.Label.Name)
		if name != "" {
			return name
		}
	}

	return ""
}

// findReleaseTrack finds the release track matching the recording ID, falling back to its title.
func findReleaseTrack(media []medium, recordingID string, recordingTitle string) (releaseTrack, medium, bool) {
	for _, disc := range media {
		for _, track := range disc.Tracks {
			if track.Recording.ID == recordingID {
				return track, disc, true
			}
		}
	}

	for _, disc := range media {
		for _, track := range disc.Tracks {
			if recordingTitle != "" &&
				strings.EqualFold(strings.TrimSpace(track.Title), strings.TrimSpace(recordingTitle)) {
				return track, disc, true
			}
		}
	}

	return releaseTrack{}, medium{}, false
}

// trackNumber returns the numeric track position, falling back to the track's printed number.
func trackNumber(track releaseTrack) string {
	if track.Position > 0 {
		return strconv.Itoa(track.Position)
	}

	return strings.TrimSpace(track.Number)
}

// genreNames returns the genre names in order, falling back to tags when no genres are present.
func genreNames(genres []genreItem, tags []genreItem) []string {
	items := genres
	if len(items) == 0 {
		items = tags
	}

	names := make([]string, 0, len(items))
	for _, item := range items {
		name := strings.TrimSpace(item.Name)
		if name != "" {
			names = append(names, name)
		}
	}

	return names
}

// mergeGenres combines two genre lists preserving order and dropping duplicate names.
func mergeGenres(first []string, second []string) []string {
	merged := make([]string, 0, len(first)+len(second))
	seen := make(map[string]bool, len(first)+len(second))

	for _, list := range [][]string{first, second} {
		for _, genre := range list {
			normalized := strings.ToLower(strings.TrimSpace(genre))
			if normalized == "" || seen[normalized] {
				continue
			}

			seen[normalized] = true
			merged = append(merged, strings.TrimSpace(genre))
		}
	}

	return merged
}
