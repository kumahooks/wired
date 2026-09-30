package audio

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sys/unix"
)

// Player drives audio playback through an external mpv process over its JSON IPC protocol.
// TODO: this is actually not an ideal solution... as per mpv own words:
// "This is not intended to be a secure network protocol. ... the run command ... can run arbitrary system commands."
// it's fine for now, but maybe CGo bindings for something like the Bass library is a better approach eventually for playback.
type Player struct {
	ipcConnection  *os.File         // the app's end of the pipe to mpv.
	process        *exec.Cmd        // the spawned mpv process.
	commandChannel chan playRequest // where Play hands its requests over to the ipc goroutine.

	playedPath string // the track mpv is believed to have loaded.
	isPaused   bool   // whether that track is believed to be paused.

	isToggleInFlight atomic.Bool        // makes a second Play while one is still running fail with ErrBusy.
	closeOnce        sync.Once          // makes Close safe to call twice.
	cancelFunction   context.CancelFunc // stops the ipc loop and with it mpv.
	terminated       chan struct{}      // closes when the ipc loop is done tidying up.

	// why the connection died, if it did.
	terminatedErrMu sync.Mutex
	terminatedErr   error
}

// playRequest asks the ipc goroutine to play or pause a track.
type playRequest struct {
	filePath      string
	resultChannel chan playResult
}

// playResult tells the caller whether the track ended up paused.
type playResult struct {
	isPaused bool
	err      error
}

// ipcRequest is one command line on its way to mpv.
type ipcRequest struct {
	Command   []string `json:"command"`
	RequestID int64    `json:"request_id,omitempty"`
}

// ipcMessage is any line coming back from the IPC socket.
type ipcMessage struct {
	Event     string `json:"event"`
	RequestID int64  `json:"request_id"`
	Error     string `json:"error"`
	Reason    string `json:"reason"`
}

// ErrBusy is returned by Play when another play or pause call is still in flight.
var ErrBusy = errors.New("another play or pause call is in flight")

// errTransport marks an error as the connection itself being broken, not just a failed command.
var errTransport = errors.New("ipc transport failure")

// lookupMpv finds the mpv binary.
var lookupMpv = func() (string, error) {
	return exec.LookPath("mpv")
}

// StartPlayer finds mpv, spawns it with the child end of a socketpair handed over as its IPC fd, and starts the loop
// that talks to it. Any setup failure yields a dead player instead of a nil one.
func StartPlayer(parent context.Context) *Player {
	mpvPath, err := lookupMpv()
	if err != nil {
		return terminatedPlayer(fmt.Errorf("[audio:StartPlayer] mpv binary not found: %w", err))
	}

	socketpairFDs, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM|unix.SOCK_CLOEXEC|unix.SOCK_NONBLOCK, 0)
	if err != nil {
		return terminatedPlayer(fmt.Errorf("[audio:StartPlayer] create socketpair: %w", err))
	}

	ipcConnection := os.NewFile(uintptr(socketpairFDs[0]), "mpv-ipc-parent")
	childEnd := os.NewFile(uintptr(socketpairFDs[1]), "mpv-ipc-child")

	if err = unix.SetNonblock(socketpairFDs[1], false); err != nil {
		_ = childEnd.Close()
		_ = ipcConnection.Close()

		return terminatedPlayer(fmt.Errorf("[audio:StartPlayer] set child fd blocking: %w", err))
	}

	playerContext, cancelFunction := context.WithCancel(parent)

	process := exec.CommandContext(
		playerContext,
		mpvPath,
		"--no-config",
		"--no-video",
		"--no-terminal",
		"--idle=yes",
		"--load-scripts=no",
		"--ytdl=no",
		"--access-references=no",
		"--autoload-files=no",
		"--input-ipc-client=fd://3",
	)
	process.ExtraFiles = []*os.File{childEnd}

	if err = process.Start(); err != nil {
		cancelFunction()

		_ = childEnd.Close()
		_ = ipcConnection.Close()

		return terminatedPlayer(fmt.Errorf("[audio:StartPlayer] spawn mpv: %w", err))
	}

	_ = childEnd.Close()

	player := &Player{
		ipcConnection:  ipcConnection,
		process:        process,
		commandChannel: make(chan playRequest, playerCommandBuffer),
		cancelFunction: cancelFunction,
		terminated:     make(chan struct{}),
	}
	go player.runIpcLoop(playerContext, ipcConnection)

	return player
}

// Err says why the player is dead, or nil while it is still alive.
func (player *Player) Err() error {
	if player.terminated == nil {
		return fmt.Errorf("[audio:Err] player is not initialized")
	}

	select {
	case <-player.terminated:
		if cause := player.terminatedCause(); cause != nil {
			return cause
		}

		return fmt.Errorf("[audio:Err] player terminated")
	default:
		return nil
	}
}

// Close stops the ipc loop and waits a moment for it to shutdown.
func (player *Player) Close() {
	player.closeOnce.Do(func() {
		if player.cancelFunction != nil {
			player.cancelFunction()
		}
	})

	if player.terminated == nil {
		return
	}

	waitTimer := time.NewTimer(closeProcessTimeout)
	defer waitTimer.Stop()

	select {
	case <-player.terminated:
	case <-waitTimer.C:
	}
}

// Play starts playing the track at filePath. Playing the already loaded track toggles its pause instead.
func (player *Player) Play(filePath string) (isPaused bool, err error) {
	if !player.isToggleInFlight.CompareAndSwap(false, true) {
		return false, fmt.Errorf("[audio:Play] %w", ErrBusy)
	}

	defer player.isToggleInFlight.Store(false)

	select {
	case <-player.terminated:
		return false, player.closingError("[audio:Play]")
	default:
	}

	if player.commandChannel == nil {
		return false, fmt.Errorf("[audio:Play] player is not initialized")
	}

	request := playRequest{filePath: filePath, resultChannel: make(chan playResult, 1)}

	select {
	case player.commandChannel <- request:
	case <-player.terminated:
		return false, player.closingError("[audio:Play]")
	}

	waitTimer := time.NewTimer(commandWaitTimeout)
	defer waitTimer.Stop()

	select {
	case result := <-request.resultChannel:
		return result.isPaused, result.err
	case <-player.terminated:
		return false, player.closingError("[audio:Play]")
	case <-waitTimer.C:
		return false, fmt.Errorf("[audio:Play] command did not complete within %s", commandWaitTimeout)
	}
}

// terminatedCause reads the death reason.
func (player *Player) terminatedCause() error {
	player.terminatedErrMu.Lock()
	defer player.terminatedErrMu.Unlock()

	return player.terminatedErr
}

// setTerminatedErr stores the death reason.
func (player *Player) setTerminatedErr(reason error) {
	player.terminatedErrMu.Lock()
	defer player.terminatedErrMu.Unlock()

	player.terminatedErr = reason
}

// closingError explains to a caller that the player gave up mid-command.
func (player *Player) closingError(prefix string) error {
	if cause := player.terminatedCause(); cause != nil {
		return fmt.Errorf("%s player terminated: %w", prefix, cause)
	}

	return fmt.Errorf("%s player is closed", prefix)
}

// runIpcLoop owns the mpv IPC connection and the lifecycle of the spawned process. A transport failure in a command is
// fatal to the loop.
func (player *Player) runIpcLoop(
	playerContext context.Context,
	ipcConnection *os.File,
) {
	defer func() {
		if cause := player.terminatedCause(); cause == nil {
			player.setTerminatedErr(context.Cause(playerContext))
		}

		if player.process != nil {
			_ = player.process.Wait()
		}

		_ = ipcConnection.Close()

		close(player.terminated)
	}()

	reader := bufio.NewReaderSize(ipcConnection, ipcReadBufferSize)
	if probeErr := player.runStartupProbe(ipcConnection, reader); probeErr != nil {
		player.setTerminatedErr(probeErr)
		player.cancelFunction()

		return
	}

	// The probe's reply carries request id 1, so the user commands count from 2.
	nextRequestID := int64(1)

	for {
		select {
		case <-playerContext.Done():
			return
		case request := <-player.commandChannel:
			if fatalErr := player.runCommand(ipcConnection, reader, &nextRequestID, &request); fatalErr != nil {
				player.setTerminatedErr(fatalErr)
				player.cancelFunction()

				return
			}
		}
	}
}

// runCommand answers one queued play request, returning an error only when the connection is broken.
func (player *Player) runCommand(
	ipcConnection *os.File,
	reader *bufio.Reader,
	nextRequestID *int64,
	request *playRequest,
) error {
	if request.filePath == player.playedPath {
		if player.playedPath == "" {
			request.resultChannel <- playResult{
				err: fmt.Errorf("[audio:runCommand] no track path was provided"),
			}

			return nil
		}

		targetPause := !player.isPaused
		if err := player.transact(
			ipcConnection,
			reader,
			nextRequestID,
			[]string{"set", "pause", pauseValue(targetPause)},
		); err != nil {
			if errors.Is(err, errTransport) {
				return fmt.Errorf("[audio:runCommand] set pause: %w", err)
			}

			player.forgetLoadedTrack()

			request.resultChannel <- playResult{err: fmt.Errorf("[audio:runCommand] set pause: %w", err)}

			return nil
		}

		player.isPaused = targetPause
		request.resultChannel <- playResult{isPaused: targetPause}

		return nil
	}

	if err := player.transact(
		ipcConnection, reader, nextRequestID,
		[]string{"loadfile", request.filePath, "replace"},
	); err != nil {
		if errors.Is(err, errTransport) {
			return fmt.Errorf("[audio:runCommand] load file: %w", err)
		}

		player.forgetLoadedTrack()

		request.resultChannel <- playResult{err: fmt.Errorf("[audio:runCommand] load file: %w", err)}

		return nil
	}

	if err := player.transact(
		ipcConnection, reader, nextRequestID,
		[]string{"set", "pause", "no"},
	); err != nil {
		if errors.Is(err, errTransport) {
			return fmt.Errorf("[audio:runCommand] unpause: %w", err)
		}

		player.forgetLoadedTrack()

		request.resultChannel <- playResult{err: fmt.Errorf("[audio:runCommand] unpause: %w", err)}

		return nil
	}

	player.playedPath = request.filePath
	player.isPaused = false

	request.resultChannel <- playResult{}

	return nil
}

// forgetLoadedTrack unlearns the cached track, so the next Play loads it fresh.
func (player *Player) forgetLoadedTrack() {
	player.playedPath = ""
	player.isPaused = false
}

// observeEvent is the event side of the loadfile cache: end-file and idle mean the cached track is no longer playing,
// so it is forgotten.
func (player *Player) observeEvent(message ipcMessage) {
	if message.Event != "end-file" && message.Event != "idle" {
		return
	}

	if message.Event == "end-file" && message.Reason != "eof" {
		return
	}

	player.forgetLoadedTrack()
}

// runStartupProbe sends an mpv-version request and waits for its reply, reading past any event lines mpv sent first.
func (player *Player) runStartupProbe(ipcConnection *os.File, reader *bufio.Reader) error {
	if err := ipcConnection.SetDeadline(time.Now().Add(startupProbeTimeout)); err != nil {
		return fmt.Errorf("[audio:runStartupProbe] set deadline: %w", err)
	}

	if _, err := ipcConnection.Write(
		[]byte(`{"command":["get_property","mpv-version"],"request_id":1}` + "\n"),
	); err != nil {
		return fmt.Errorf("[audio:runStartupProbe] write probe: %w", err)
	}

	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			return fmt.Errorf("[audio:runStartupProbe] read probe: %w", err)
		}

		var message ipcMessage
		if err = json.Unmarshal(line, &message); err != nil {
			continue
		}

		if message.Event != "" {
			player.observeEvent(message)
			continue
		}

		if message.RequestID != 1 {
			continue
		}

		if probeErr := ipcErrorOrNil(message); probeErr != nil {
			return fmt.Errorf("[audio:runStartupProbe] mpv rejected the probe: %w", probeErr)
		}

		break
	}

	// Hand the deadline back so the transactions set their own.
	return ipcConnection.SetDeadline(time.Time{})
}

// transact sends one command under a fresh request id and waits for its reply, skipping past event lines on the way.
// A timeout means the outcome is unknown and returns an error, never success.
func (player *Player) transact(
	ipcConnection *os.File,
	reader *bufio.Reader,
	nextRequestID *int64,
	command []string,
) error {
	*nextRequestID++
	requestID := *nextRequestID

	payload, _ := json.Marshal(ipcRequest{Command: command, RequestID: requestID})
	payload = append(payload, '\n')

	if err := ipcConnection.SetDeadline(time.Now().Add(sendTimeout)); err != nil {
		return fmt.Errorf("[audio:transact] %w: set deadline: %w", errTransport, err)
	}

	if _, err := ipcConnection.Write(payload); err != nil {
		return fmt.Errorf("[audio:transact] %w: write: %w", errTransport, err)
	}

	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			if errors.Is(err, os.ErrDeadlineExceeded) {
				player.resyncReplyFraming(ipcConnection, reader)

				return fmt.Errorf("[audio:transact] reply did not arrive within %s", sendTimeout)
			}

			return fmt.Errorf("[audio:transact] %w: read: %w", errTransport, err)
		}

		var message ipcMessage
		if err = json.Unmarshal(line, &message); err != nil {
			continue
		}

		if message.Event != "" {
			player.observeEvent(message)
			continue
		}

		if message.RequestID != requestID {
			continue
		}

		return ipcErrorOrNil(message)
	}
}

// resyncReplyFraming reads one line off the socket after a timeout. Event and garbage lines get consumed so the next reply
// is not read mid-line, but the first reply-shaped line with an event-less request_id is left on the wire, for it is either
// the late reply of the timed-out command or the next command's reply.
func (player *Player) resyncReplyFraming(ipcConnection *os.File, reader *bufio.Reader) {
	if err := ipcConnection.SetDeadline(time.Now().Add(resyncTimeout)); err != nil {
		return
	}

	line, err := reader.ReadBytes('\n')
	if err != nil {
		return
	}

	var message ipcMessage
	if jsonErr := json.Unmarshal(line, &message); jsonErr != nil {
		return
	}

	if message.Event != "" {
		player.observeEvent(message)
	}
}

// pauseValue spells a pause target the way mpv wants it.
func pauseValue(pause bool) string {
	if pause {
		return "yes"
	}

	return "no"
}

// terminatedPlayer builds an already dead player, carrying its cause.
func terminatedPlayer(reason error) *Player {
	player := &Player{
		terminated: make(chan struct{}),
	}

	player.setTerminatedErr(reason)
	close(player.terminated)

	return player
}

// ipcErrorOrNil turns mpv's error field into a Go error.
func ipcErrorOrNil(message ipcMessage) error {
	if message.Error == "success" {
		return nil
	}

	return fmt.Errorf("[audio:ipcErrorOrNil] mpv error: %s", message.Error)
}
