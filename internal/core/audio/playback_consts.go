package audio

import (
	"time"
)

// Playback variables for the mpv IPC player.
var (
	sendTimeout         = 2 * time.Second // how long one ipc transaction may take at most.
	commandWaitTimeout  = 6 * time.Second // how long a Play call may take at most.
	startupProbeTimeout = 2 * time.Second // how long the probe waits for mpv to speak up.
	resyncTimeout       = 2 * time.Second // how long the resync waits to read one line after a timeout.
	closeProcessTimeout = 2 * time.Second // how long Close waits for the ipc loop to wind down.
)

// Playback constants for the mpv IPC player.
const (
	playerCommandBuffer = 8         // how many play requests may wait for the ipc loop.
	ipcReadBufferSize   = 64 * 1024 // how big the ipc read buffer is.
)
