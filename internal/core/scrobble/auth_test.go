package scrobble

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSignedGetSignsAndSendsRequest(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(writer http.ResponseWriter, request *http.Request) {
		query := request.URL.Query()

		assert.Equal(t, "auth.gettoken", query.Get("method"))
		assert.Equal(t, apiKey, query.Get("api_key"))
		assert.Equal(t, "json", query.Get("format"))
		assert.Equal(t, "xyz", query.Get("token"))
		assert.Equal(t, userAgent, request.Header.Get("User-Agent"))

		params := map[string]string{}
		for name := range query {
			if name == "api_sig" {
				continue
			}

			params[name] = query.Get(name)
		}
		assert.Equal(t, sign(params), query.Get("api_sig"))

		_, _ = writer.Write([]byte(`{"token":"token123"}`))
	})

	body, err := client.signedGet(context.Background(), "auth.gettoken", map[string]string{"token": "xyz"})

	require.NoError(t, err)
	assert.JSONEq(t, `{"token":"token123"}`, string(body))
}

func TestSignedGetBadBaseURL(t *testing.T) {
	t.Parallel()

	client := New()
	client.baseURL = "://invalid uwu"

	_, err := client.signedGet(context.Background(), "auth.gettoken", map[string]string{})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "parse base url")
}

func TestSignedGetCancelledContext(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, jsonHandler(`{"token":"token123"}`))

	cancelContext, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.signedGet(cancelContext, "auth.gettoken", map[string]string{})

	require.Error(t, err)
	assert.True(t, errors.Is(err, context.Canceled))
}

func TestSignedGetToleratesNonSuccessStatus(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusInternalServerError)
		_, _ = writer.Write([]byte(`{"token":"token123"}`))
	})

	body, err := client.signedGet(context.Background(), "auth.gettoken", map[string]string{})

	require.NoError(t, err)
	assert.JSONEq(t, `{"token":"token123"}`, string(body))
}

func TestDecodeResponseValidJSON(t *testing.T) {
	t.Parallel()

	var payload getTokenResponse
	require.NoError(t, decodeResponse([]byte(`{"token":"token123"}`), &payload))

	assert.Equal(t, "token123", payload.Token)
}

func TestDecodeResponseMalformedJSON(t *testing.T) {
	t.Parallel()

	var payload getTokenResponse
	err := decodeResponse([]byte(`{`), &payload)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "parse response")
}

func TestGetSessionParsesSession(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, jsonHandler(`{"session":{"name":"listener","key":"key123"}}`))

	sessionKey, username, err := client.getSession(context.Background(), "token123")

	require.NoError(t, err)
	assert.Equal(t, "key123", sessionKey)
	assert.Equal(t, "listener", username)
}

func TestGetSessionMapsTokenNotAuthorized(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, jsonHandler(`{"error":14,"message":"unauthorized token"}`))

	_, _, err := client.getSession(context.Background(), "token123")

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrTokenNotAuthorized)
}
