package scrobble

import (
	"crypto/md5"
	"encoding/hex"
	"sort"
	"strings"
)

// sign builds the last.fm API method signature: order the parameters by name, concat name+value, append the shared secret,
// then md5 the result.
//
// Reference: https://www.last.fm/api/authspec
func sign(params map[string]string) string {
	names := make([]string, 0, len(params))
	for name := range params {
		if name == "format" || name == "callback" || name == "api_sig" {
			continue
		}

		names = append(names, name)
	}
	sort.Strings(names)

	var signatureInput strings.Builder
	for _, name := range names {
		signatureInput.WriteString(name)
		signatureInput.WriteString(params[name])
	}
	signatureInput.WriteString(sharedSecret)

	digest := md5.Sum([]byte(signatureInput.String()))
	return hex.EncodeToString(digest[:])
}
