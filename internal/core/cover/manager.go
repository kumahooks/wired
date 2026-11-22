// Package cover handles album cover art operations.
package cover

import (
	"container/list"
	"crypto/rand"
	"encoding/binary"
	"image"
	"slices"
)

const (
	maxConcurrentLoads = 4          // the number of album cover lookups allowed to run at once.
	maxCachedAlbums    = 32         // the number of resolved album covers the session keeps.
	minImageID         = 0x01000000 // the lowest kitty image id the allocator seeds.
	maxImageID         = 0x7fffffff // the highest kitty image id the allocator yields.
	fallbackImageID    = 0x7d0b279a // the seed used when crypto/rand fails.
)

// LoadTarget is one visible album whose cover the session resolves.
type LoadTarget struct {
	AlbumKey   string   // the album the lookup belongs to.
	TrackPaths []string // the album's track paths, in catalog order.
}

// Transmission identifies one album's bitmap encoded for the terminal.
type Transmission struct {
	AlbumKey        string      // the album the bitmap belongs to.
	Generation      uint64      // the transmission generation the bitmap was encoded under.
	ImageID         int         // the kitty image id the bitmap is transmitted under.
	CellPixelWidth  int         // the terminal cell width the bitmap was fitted to.
	CellPixelHeight int         // the terminal cell height the bitmap was fitted to.
	TrackPaths      []string    // the album's track paths the bitmap was resolved from.
	Source          image.Image // the cover bitmap source, or nil for the placeholder.
}

// Plan is the work a reconcile leaves to the caller.
type Plan struct {
	Loads         []LoadTarget   // album lookups to run asynchronously.
	Transmissions []Transmission // bitmaps to encode for the terminal.
	Evicted       []string       // albums dropped from the cache.
}

// cachedCover is one album's resolved cover and its terminal image identity.
type cachedCover struct {
	trackPaths []string    // the album's track paths the cover was resolved from.
	image      image.Image // the cached cover thumbnail, nil when the album has no art or the lookup failed.
	imageID    int         // the kitty image id the terminal holds, 0 when none.
}

// transmissionKey identifies one album's bitmap transmission within a generation.
type transmissionKey struct {
	albumKey   string
	generation uint64
}

// Manager coordinates album cover lookups, caching, and terminal image identity for one session. It is mutated only on
// the tea goroutine.
//
// TODO: this... became more of a protocol than actual API. should improve this later.
type Manager struct {
	generation      uint64 // bumps whenever in-flight transmissions become stale.
	cellPixelWidth  int    // the terminal cell width the current generation was fitted to.
	cellPixelHeight int    // the terminal cell height the current generation was fitted to.

	covers  map[string]*cachedCover // the resolved covers, keyed by album.
	queue   []LoadTarget            // albums waiting for a cover lookup.
	queued  map[string]struct{}     // albums waiting for a cover lookup.
	loading map[string]struct{}     // albums whose cover lookup is running.

	loadsInFlight int                          // the number of lookups currently running.
	transmitKeys  map[transmissionKey]struct{} // bitmaps being encoded or awaiting application.
	failed        map[string]struct{}          // albums whose bitmap failed to encode this generation.

	nextImageID     int   // the next kitty image id to allocate.
	retiredImageIDs []int // image ids whose deletion can run once in-flight work drains.

	lru        *list.List               // album keys ordered from most to least recently used.
	lruEntries map[string]*list.Element // the lru element for each album key.
}

// newImageIDBase returns a random kitty image id base above the true-color placeholder range.
func newImageIDBase() int {
	var seed [4]byte
	if _, err := rand.Read(seed[:]); err != nil {
		return fallbackImageID
	}

	value := int(binary.BigEndian.Uint32(seed[:]) & 0x7fffffff)
	span := maxImageID - minImageID + 1

	return minImageID + value%span
}

// NewManager returns an empty cover manager.
func NewManager() *Manager {
	return &Manager{
		covers:  make(map[string]*cachedCover),
		queued:  make(map[string]struct{}),
		loading: make(map[string]struct{}),

		transmitKeys: make(map[transmissionKey]struct{}),
		failed:       make(map[string]struct{}),

		nextImageID: newImageIDBase(),

		lru:        list.New(),
		lruEntries: make(map[string]*list.Element),
	}
}

// ConfigureCellSize records the terminal cell size and reports whether it changed.
func (manager *Manager) ConfigureCellSize(cellPixelWidth int, cellPixelHeight int) bool {
	if manager.cellPixelWidth == cellPixelWidth && manager.cellPixelHeight == cellPixelHeight {
		return false
	}

	manager.cellPixelWidth = cellPixelWidth
	manager.cellPixelHeight = cellPixelHeight

	return true
}

// CellPixelSize returns the terminal cell size the current generation was fitted to.
func (manager *Manager) CellPixelSize() (cellPixelWidth int, cellPixelHeight int) {
	return manager.cellPixelWidth, manager.cellPixelHeight
}

// Generation returns the current transmission generation.
func (manager *Manager) Generation() uint64 {
	return manager.generation
}

// InvalidateTransmissions starts a new transmission generation, retiring every current image id.
func (manager *Manager) InvalidateTransmissions() {
	manager.generation++

	for _, cover := range manager.covers {
		if cover.imageID == 0 {
			continue
		}

		manager.retiredImageIDs = append(manager.retiredImageIDs, cover.imageID)
		cover.imageID = 0
	}

	clear(manager.failed)
}

// Reset starts a new transmission generation and drops every cached cover and pending lookup.
func (manager *Manager) Reset() {
	manager.generation++

	for _, cover := range manager.covers {
		if cover.imageID != 0 {
			manager.retiredImageIDs = append(manager.retiredImageIDs, cover.imageID)
		}
	}

	manager.covers = make(map[string]*cachedCover)
	manager.queue = nil
	clear(manager.queued)
	clear(manager.failed)

	manager.lru.Init()
	clear(manager.lruEntries)
}

// Reconcile matches the cache against the visible albums, queues missing lookups, admits the lookups under the concurrency
// cap, schedules transmissions for resolved covers the terminal does not hold, and evicts the least recently used covers.
func (manager *Manager) Reconcile(visible []LoadTarget) Plan {
	wanted := make(map[string]LoadTarget, len(visible))
	for _, target := range visible {
		wanted[target.AlbumKey] = target
	}
	manager.pruneQueue(wanted)

	var plan Plan

	for _, target := range visible {
		cover, isKnown := manager.covers[target.AlbumKey]
		if isKnown && !slices.Equal(cover.trackPaths, target.TrackPaths) {
			manager.forget(target.AlbumKey)
			plan.Evicted = append(plan.Evicted, target.AlbumKey)
			isKnown = false
		}

		if isKnown {
			manager.touch(target.AlbumKey)
			if cover.imageID != 0 || manager.isFailed(target.AlbumKey) || manager.isTransmitting(target.AlbumKey) {
				continue
			}

			transmission, isTransmitted := manager.beginTransmit(target.AlbumKey, cover)
			if isTransmitted {
				plan.Transmissions = append(plan.Transmissions, transmission)
			}
			continue
		}

		if manager.isQueuedOrLoading(target.AlbumKey) {
			continue
		}

		manager.queued[target.AlbumKey] = struct{}{}
		manager.queue = append(manager.queue, LoadTarget{
			AlbumKey:   target.AlbumKey,
			TrackPaths: slices.Clone(target.TrackPaths),
		})
	}

	plan.Loads = manager.admitLoads()
	plan.Evicted = append(plan.Evicted, manager.evict(wanted)...)

	return plan
}

// FinishLoad records that one album's cover lookup as settled.
func (manager *Manager) FinishLoad(albumKey string) {
	if _, isLoading := manager.loading[albumKey]; !isLoading {
		return
	}

	delete(manager.loading, albumKey)
	if manager.loadsInFlight > 0 {
		manager.loadsInFlight--
	}
}

// StoreCover records an album's resolved cover. A nil image means the album has no art.
func (manager *Manager) StoreCover(albumKey string, trackPaths []string, image image.Image) {
	if previous, isKnown := manager.covers[albumKey]; isKnown && previous.imageID != 0 {
		manager.retiredImageIDs = append(manager.retiredImageIDs, previous.imageID)
	}

	manager.covers[albumKey] = &cachedCover{
		trackPaths: slices.Clone(trackPaths),
		image:      image,
	}
	manager.touch(albumKey)

	delete(manager.failed, albumKey)
}

// FinishTransmit releases an album's reserved transmission.
func (manager *Manager) FinishTransmit(albumKey string, generation uint64) {
	delete(manager.transmitKeys, transmissionKey{albumKey: albumKey, generation: generation})
}

// MarkFailed records that an album's bitmap could not be encoded for the given generation.
func (manager *Manager) MarkFailed(albumKey string, generation uint64) {
	if generation != manager.generation {
		return
	}

	manager.failed[albumKey] = struct{}{}
}

// RetireTransmission releases an album's reserved transmission and retires its image id when the generation is current.
func (manager *Manager) RetireTransmission(albumKey string, generation uint64) {
	delete(manager.transmitKeys, transmissionKey{albumKey: albumKey, generation: generation})

	if generation != manager.generation {
		return
	}

	cover, isKnown := manager.covers[albumKey]
	if !isKnown || cover.imageID == 0 {
		return
	}

	manager.retiredImageIDs = append(manager.retiredImageIDs, cover.imageID)
	cover.imageID = 0
}

// TakeRetiredImageIDs returns the retired image ids once every in-flight transmission settled.
func (manager *Manager) TakeRetiredImageIDs() []int {
	if len(manager.transmitKeys) > 0 || len(manager.retiredImageIDs) == 0 {
		return nil
	}

	imageIDs := manager.retiredImageIDs
	manager.retiredImageIDs = nil

	return imageIDs
}

// touch marks an album as the most recently used cover.
func (manager *Manager) touch(albumKey string) {
	if element, isKnown := manager.lruEntries[albumKey]; isKnown {
		manager.lru.MoveToFront(element)
		return
	}

	manager.lruEntries[albumKey] = manager.lru.PushFront(albumKey)
}

// beginTransmit reserves an album's current-generation transmission and allocates its image id.
func (manager *Manager) beginTransmit(albumKey string, cover *cachedCover) (Transmission, bool) {
	if _, isFailed := manager.failed[albumKey]; isFailed {
		return Transmission{}, false
	}

	key := transmissionKey{albumKey: albumKey, generation: manager.generation}
	if _, isTransmitting := manager.transmitKeys[key]; isTransmitting {
		return Transmission{}, false
	}

	manager.transmitKeys[key] = struct{}{}

	if manager.nextImageID < minImageID || manager.nextImageID > maxImageID {
		manager.nextImageID = newImageIDBase()
	}

	imageID := manager.nextImageID
	manager.nextImageID++
	if manager.nextImageID > maxImageID {
		manager.nextImageID = minImageID
	}
	cover.imageID = imageID

	return Transmission{
		AlbumKey:        albumKey,
		Generation:      manager.generation,
		ImageID:         imageID,
		CellPixelWidth:  manager.cellPixelWidth,
		CellPixelHeight: manager.cellPixelHeight,
		TrackPaths:      cover.trackPaths,
		Source:          cover.image,
	}, true
}

// pruneQueue drops queued lookups whose album is no longer visible or whose track list changed.
func (manager *Manager) pruneQueue(wanted map[string]LoadTarget) {
	if len(manager.queue) == 0 {
		clear(manager.queued)
		return
	}

	kept := manager.queue[:0]
	for _, target := range manager.queue {
		wantedTarget, isWanted := wanted[target.AlbumKey]
		if !isWanted || !slices.Equal(target.TrackPaths, wantedTarget.TrackPaths) {
			continue
		}

		kept = append(kept, target)
	}

	clear(manager.queue[len(kept):])
	manager.queue = kept

	clear(manager.queued)
	for _, target := range kept {
		manager.queued[target.AlbumKey] = struct{}{}
	}
}

// admitLoads moves queued lookups into the running set up to the concurrency cap.
func (manager *Manager) admitLoads() []LoadTarget {
	if len(manager.queue) == 0 || manager.loadsInFlight >= maxConcurrentLoads {
		return nil
	}

	requests := make([]LoadTarget, 0, min(len(manager.queue), maxConcurrentLoads-manager.loadsInFlight))
	for manager.loadsInFlight < maxConcurrentLoads && len(manager.queue) > 0 {
		target := manager.queue[0]

		manager.queue[0] = LoadTarget{}
		manager.queue = manager.queue[1:]
		delete(manager.queued, target.AlbumKey)

		manager.loading[target.AlbumKey] = struct{}{}
		manager.loadsInFlight++

		requests = append(requests, target)
	}

	if len(manager.queue) == 0 {
		manager.queue = nil
	}

	return requests
}

// evict drops the least recently used covers above the cache cap and returns their album keys.
func (manager *Manager) evict(wanted map[string]LoadTarget) []string {
	var evictedAlbumKeys []string

	for manager.lru.Len() > maxCachedAlbums {
		albumKey, isEvictable := manager.oldestEvictable(wanted)
		if !isEvictable {
			break
		}

		manager.forget(albumKey)
		evictedAlbumKeys = append(evictedAlbumKeys, albumKey)
	}

	return evictedAlbumKeys
}

// forget drops an album from the cache, the failure set, and the least-recently-used order, retiring its image id.
func (manager *Manager) forget(albumKey string) {
	if cover, isKnown := manager.covers[albumKey]; isKnown {
		if cover.imageID != 0 {
			manager.retiredImageIDs = append(manager.retiredImageIDs, cover.imageID)
		}

		delete(manager.covers, albumKey)
	}

	delete(manager.failed, albumKey)

	element, isKnown := manager.lruEntries[albumKey]
	if !isKnown {
		return
	}

	manager.lru.Remove(element)
	delete(manager.lruEntries, albumKey)
}

// oldestEvictable returns the least recently used album that is neither visible nor busy.
func (manager *Manager) oldestEvictable(wanted map[string]LoadTarget) (string, bool) {
	for element := manager.lru.Back(); element != nil; element = element.Prev() {
		albumKey, _ := element.Value.(string)
		if _, isWanted := wanted[albumKey]; isWanted || manager.albumIsBusy(albumKey) {
			continue
		}

		return albumKey, true
	}

	return "", false
}

// isQueuedOrLoading reports whether an album is waiting for or running a cover lookup.
func (manager *Manager) isQueuedOrLoading(albumKey string) bool {
	if _, isQueued := manager.queued[albumKey]; isQueued {
		return true
	}

	_, isLoading := manager.loading[albumKey]
	return isLoading
}

// isTransmitting reports whether an album has a current-generation transmission in flight.
func (manager *Manager) isTransmitting(albumKey string) bool {
	key := transmissionKey{albumKey: albumKey, generation: manager.generation}
	_, isTransmitting := manager.transmitKeys[key]

	return isTransmitting
}

// isFailed reports whether an album's bitmap failed to encode this generation.
func (manager *Manager) isFailed(albumKey string) bool {
	_, isFailed := manager.failed[albumKey]
	return isFailed
}

// albumIsBusy reports whether an album has a cover lookup or transmission still in flight.
func (manager *Manager) albumIsBusy(albumKey string) bool {
	if manager.isQueuedOrLoading(albumKey) {
		return true
	}

	for key := range manager.transmitKeys {
		if key.albumKey == albumKey {
			return true
		}
	}

	return false
}
