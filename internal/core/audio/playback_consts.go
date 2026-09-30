package audio

// Playback constants for the beep player.
const (
	speakerSampleRate = 44100 // the output sample rate every decoded track is resampled to.
	speakerBufferMs   = 100   // speaker latency budget.
	resampleQuality   = 3     // beep resample quality factor (1 is fast and blocky, 4 is smooth and slow).
)
