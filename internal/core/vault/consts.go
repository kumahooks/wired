package vault

import "time"

// probeService and probeKey are used by Probe to test whether the operating system's secret store answers.
const (
	probeService = "wire_d"
	probeKey     = "vault_probe"
)

// probeTimeout bounds how long Probe waits for the secret store to answer.
const probeTimeout = 2 * time.Second
