package scrobble

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// longSeasonSignature is the md5 of "api_keylainartistfishmansmethodauth.gettokentokenlong-season".
const longSeasonSignature = "d4d61f51b6bf7b82e872f2249aec9f82"

func TestSignMatchesKnownAnswer(t *testing.T) {
	t.Parallel()

	params := map[string]string{
		"api_key": "lain",
		"artist":  "fishmans",
		"method":  "auth.gettoken",
		"token":   "long-season",
	}

	assert.Equal(t, longSeasonSignature, sign(params))
}

func TestSignIsOrderIndependent(t *testing.T) {
	t.Parallel()

	first := map[string]string{"season": "long", "artist": "fishmans", "album": "98.12.28"}
	second := map[string]string{"album": "98.12.28", "artist": "fishmans", "season": "long"}

	assert.Equal(t, sign(first), sign(second))
}

func TestSignIgnoresFormatCallbackAndApiSig(t *testing.T) {
	t.Parallel()

	params := map[string]string{
		"api_key": "lain",
		"artist":  "fishmans",
		"method":  "auth.gettoken",
		"token":   "long-season",
	}

	signature := sign(params)

	params["format"] = "json"
	params["callback"] = "cb"
	params["api_sig"] = "deadbeef"

	assert.Equal(t, signature, sign(params))
}

func TestSignChangesWithValue(t *testing.T) {
	t.Parallel()

	first := map[string]string{"method": "auth.gettoken", "token": "long-season"}
	second := map[string]string{"method": "auth.gettoken", "token": "long-season-2"}

	assert.NotEqual(t, sign(first), sign(second))
}
