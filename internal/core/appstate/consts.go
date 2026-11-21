package appstate

// The state file lives alongside the config and cache files in the wire_d config directory.
const (
	stateFileName       = "state.json"
	stateFilePermission = 0o644
	stateDirPermission  = 0o755
)

// defaultStateVolume is the volume a state file without a stored volume restores.
const defaultStateVolume = 50
