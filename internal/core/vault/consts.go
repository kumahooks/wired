package vault

import "time"

// probeService and probeKey are used by Probe to test whether the operating system's secret store answers.
const (
	probeService = "wire_d"
	probeKey     = "vault_probe"
	probeTimeout = 2 * time.Second // how long Probe waits for the secret store to answer.
)

const (
	fallbackFileName       = "lastfm_profile"
	fallbackFilePermission = 0o600 // restricts the fallback file to its owner.
	fallbackDirPermission  = 0o755 // the config directory mode the fallback file's directory is created with.
)

const (
	fallbackKeyLength   = 32 // the AES-256 key length derived for the fallback.
	fallbackNonceLength = 12 // the AES-GCM nonce prefixing every fallback file.
	fallbackKeySalt     = "wire_d:fallback:v1:salt"
	fallbackKeyInfo     = "wire_d:fallback:v1:key"
)

const (
	fallbackAESKeyValuesSeparator = "\x1f" // joins the fixed system values the fallback key derives from.
	fallbackServiceKeySeparator   = "\x00" // joins a secret's service and key into its fallbackPayload entry name.
)
