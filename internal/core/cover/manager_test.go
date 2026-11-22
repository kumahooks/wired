package cover

import (
	"fmt"
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// target builds a visible album target with one track path.
func target(albumKey string) LoadTarget {
	return LoadTarget{
		AlbumKey:   albumKey,
		TrackPaths: []string{fmt.Sprintf("/music/%s/01.flac", albumKey)},
	}
}

// storeTestCover stores a resolved cover for an album.
func storeTestCover(manager *Manager, albumKey string) {
	manager.StoreCover(albumKey, target(albumKey).TrackPaths, image.NewRGBA(image.Rect(0, 0, 2, 2)))
}

func TestReconcileCapsConcurrency(t *testing.T) {
	t.Parallel()

	manager := NewManager()
	targets := make([]LoadTarget, 0, maxConcurrentLoads+2)
	for index := range maxConcurrentLoads + 2 {
		targets = append(targets, target(fmt.Sprintf("album-%d", index)))
	}

	plan := manager.Reconcile(targets)

	assert.Len(t, plan.Loads, maxConcurrentLoads)
	assert.Equal(t, maxConcurrentLoads, manager.loadsInFlight)

	manager.FinishLoad(plan.Loads[0].AlbumKey)
	nextPlan := manager.Reconcile(targets)
	assert.Len(t, nextPlan.Loads, 1, "a settled lookup admits the next queued one")
}

func TestReconcilePrunesInvisibleTargets(t *testing.T) {
	t.Parallel()

	manager := NewManager()
	targets := make([]LoadTarget, 0, maxConcurrentLoads+2)
	for index := range maxConcurrentLoads + 2 {
		targets = append(targets, target(fmt.Sprintf("album-%d", index)))
	}
	manager.Reconcile(targets)
	require.Len(t, manager.queue, 2)

	// only album-0 stays visible, so the queued albums 4 and 5 are dropped.
	manager.Reconcile([]LoadTarget{target("album-0")})
	assert.Empty(t, manager.queue)
	assert.Empty(t, manager.queued)

	manager.FinishLoad("album-0")
	plan := manager.Reconcile([]LoadTarget{target("album-0")})
	require.Len(t, plan.Loads, 1)
	assert.Equal(t, "album-0", plan.Loads[0].AlbumKey, "an invisible album is not loaded")
}

func TestReconcileDropsChangedTrackPathsAndReloads(t *testing.T) {
	t.Parallel()

	manager := NewManager()
	storeTestCover(manager, "album-a")
	require.Len(t, manager.covers, 1)

	changed := LoadTarget{AlbumKey: "album-a", TrackPaths: []string{"/music/other/01.flac"}}
	plan := manager.Reconcile([]LoadTarget{changed})

	assert.Empty(t, manager.covers, "a changed track list invalidates the cached cover")
	require.Len(t, plan.Loads, 1)
	assert.Equal(t, changed.TrackPaths, plan.Loads[0].TrackPaths)
	assert.Equal(t, []string{"album-a"}, plan.Evicted, "the caller drops the album's rendered bitmap record")
}

func TestReconcileSchedulesOneTransmissionPerAlbum(t *testing.T) {
	t.Parallel()

	manager := NewManager()
	manager.ConfigureCellSize(10, 20)
	storeTestCover(manager, "album-a")

	plan := manager.Reconcile([]LoadTarget{target("album-a")})
	require.Len(t, plan.Transmissions, 1)
	require.NotZero(t, plan.Transmissions[0].ImageID)

	again := manager.Reconcile([]LoadTarget{target("album-a")})
	assert.Empty(t, again.Transmissions, "an album with an image id is not transmitted again")

	manager.FinishTransmit("album-a", plan.Transmissions[0].Generation)
	manager.InvalidateTransmissions()

	retransmit := manager.Reconcile([]LoadTarget{target("album-a")})
	require.Len(t, retransmit.Transmissions, 1, "a new generation retransmits the cached cover")
	assert.NotEqual(t, plan.Transmissions[0].ImageID, retransmit.Transmissions[0].ImageID)
}

func TestNewManagerSeedsImageIDAboveTrueColorRange(t *testing.T) {
	t.Parallel()

	manager := NewManager()

	assert.GreaterOrEqual(t, manager.nextImageID, minImageID)
	assert.LessOrEqual(t, manager.nextImageID, maxImageID)
}

func TestImageIDAllocatorWrapsAtTheCeiling(t *testing.T) {
	t.Parallel()

	manager := NewManager()
	manager.nextImageID = maxImageID
	storeTestCover(manager, "album-a")

	plan := manager.Reconcile([]LoadTarget{target("album-a")})
	require.Len(t, plan.Transmissions, 1)
	assert.Equal(t, maxImageID, plan.Transmissions[0].ImageID)
	assert.Equal(t, minImageID, manager.nextImageID)
}

func TestReconcileSkipsFailedTransmissionUntilReload(t *testing.T) {
	t.Parallel()

	manager := NewManager()
	storeTestCover(manager, "album-a")
	manager.MarkFailed("album-a", manager.Generation())

	plan := manager.Reconcile([]LoadTarget{target("album-a")})
	assert.Empty(t, plan.Transmissions)

	storeTestCover(manager, "album-a")
	plan = manager.Reconcile([]LoadTarget{target("album-a")})
	assert.Len(t, plan.Transmissions, 1, "a fresh cover clears the failure")
}

func TestEvictionClearsFailedTransmission(t *testing.T) {
	t.Parallel()

	manager := NewManager()
	storeTestCover(manager, "album-a")
	manager.MarkFailed("album-a", manager.Generation())

	for index := range maxCachedAlbums {
		storeTestCover(manager, fmt.Sprintf("filler-%d", index))
	}

	plan := manager.Reconcile(nil)
	require.Contains(t, plan.Evicted, "album-a")
	assert.Empty(t, manager.failed, "eviction clears the failure record")
}

func TestRetiredImageIDsWaitOnlyForTransmissions(t *testing.T) {
	t.Parallel()

	manager := NewManager()
	storeTestCover(manager, "album-a")
	plan := manager.Reconcile([]LoadTarget{target("album-a")})
	require.Len(t, plan.Transmissions, 1)
	manager.FinishTransmit("album-a", plan.Transmissions[0].Generation)
	manager.InvalidateTransmissions()

	// a lookup in flight never owns an image id, so it must not block deletion.
	manager.Reconcile([]LoadTarget{target("album-b")})
	require.Equal(t, 1, manager.loadsInFlight)

	assert.Equal(t, []int{plan.Transmissions[0].ImageID}, manager.TakeRetiredImageIDs())
}

func TestRetiredImageIDsWaitForTransmissions(t *testing.T) {
	t.Parallel()

	manager := NewManager()
	storeTestCover(manager, "album-a")
	plan := manager.Reconcile([]LoadTarget{target("album-a")})
	require.Len(t, plan.Transmissions, 1)
	manager.InvalidateTransmissions()

	assert.Nil(t, manager.TakeRetiredImageIDs(), "an in-flight write still references the id")

	manager.FinishTransmit("album-a", plan.Transmissions[0].Generation)
	assert.Equal(t, []int{plan.Transmissions[0].ImageID}, manager.TakeRetiredImageIDs())
}

func TestStoreCoverNoArt(t *testing.T) {
	t.Parallel()

	manager := NewManager()
	manager.StoreCover("album-a", target("album-a").TrackPaths, nil)

	assert.Nil(t, manager.covers["album-a"].image)
	assert.NotContains(t, manager.covers, "album-b")
}

func TestResetDropsCoversAndQueue(t *testing.T) {
	t.Parallel()

	manager := NewManager()
	storeTestCover(manager, "album-a")
	manager.Reconcile([]LoadTarget{target("album-b")})

	manager.Reset()

	assert.Empty(t, manager.covers)
	assert.Empty(t, manager.queue)
	assert.Empty(t, manager.queued)
	assert.Equal(t, 1, manager.loadsInFlight, "a running lookup still settles")
}

func TestEvictsLeastRecentlyUsed(t *testing.T) {
	t.Parallel()

	manager := NewManager()
	for index := range maxCachedAlbums + 1 {
		storeTestCover(manager, fmt.Sprintf("album-%d", index))
	}

	plan := manager.Reconcile(nil)

	require.Len(t, plan.Evicted, 1)
	assert.Equal(t, "album-0", plan.Evicted[0])
	assert.Equal(t, maxCachedAlbums, manager.lru.Len())
}

func TestEvictionSkipsVisibleAlbums(t *testing.T) {
	t.Parallel()

	manager := NewManager()
	storeTestCover(manager, "album-a")
	storeTestCover(manager, "album-b")
	for index := range maxCachedAlbums - 1 {
		storeTestCover(manager, fmt.Sprintf("filler-%d", index))
	}

	plan := manager.Reconcile([]LoadTarget{target("album-a")})

	require.Len(t, plan.Evicted, 1)
	assert.Equal(t, "album-b", plan.Evicted[0])
}

func TestEvictionRetiresImageID(t *testing.T) {
	t.Parallel()

	manager := NewManager()
	storeTestCover(manager, "album-a")
	plan := manager.Reconcile([]LoadTarget{target("album-a")})
	require.Len(t, plan.Transmissions, 1)
	manager.FinishTransmit("album-a", plan.Transmissions[0].Generation)

	for index := range maxCachedAlbums {
		storeTestCover(manager, fmt.Sprintf("filler-%d", index))
	}

	evicted := manager.Reconcile(nil)
	require.Len(t, evicted.Evicted, 1)
	assert.Equal(t, "album-a", evicted.Evicted[0])
	assert.Contains(t, manager.TakeRetiredImageIDs(), plan.Transmissions[0].ImageID)
}
