package scrobble

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// getTokenResponse is the auth.gettoken JSON payload.
type getTokenResponse struct {
	Token   string `json:"token"`
	Error   int    `json:"error"`
	Message string `json:"message"`
}

// getSessionResponse is the auth.getsession JSON payload.
type getSessionResponse struct {
	Session sessionPayload `json:"session"`
	Error   int            `json:"error"`
	Message string         `json:"message"`
}

// sessionPayload is the nested session object of auth.getsession.
type sessionPayload struct {
	Name string `json:"name"`
	Key  string `json:"key"`
}

// signedGet performs a signed last.fm API GET and returns the raw response body.
func (client *Client) signedGet(
	requestContext context.Context,
	method string,
	params map[string]string,
) ([]byte, error) {
	requestParams := map[string]string{
		"method":  method,
		"api_key": apiKey,
		"format":  "json",
	}
	for name, value := range params {
		requestParams[name] = value
	}
	requestParams["api_sig"] = sign(requestParams)

	requestURL, err := url.Parse(client.baseURL)
	if err != nil {
		return nil, fmt.Errorf("[scrobble:signedGet] parse base url: %w", err)
	}

	query := requestURL.Query()
	for name, value := range requestParams {
		query.Set(name, value)
	}
	requestURL.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(requestContext, http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("[scrobble:signedGet] build request: %w", err)
	}
	request.Header.Set("User-Agent", userAgent)

	response, err := client.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("[scrobble:signedGet] do request: %w", err)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes))
	if err != nil {
		return nil, fmt.Errorf("[scrobble:signedGet] read response: %w", err)
	}

	return responseBody, nil
}

// decodeResponse unmarshals the last.fm JSON body into the given target.
func decodeResponse(responseBody []byte, target any) error {
	if err := json.Unmarshal(responseBody, target); err != nil {
		return fmt.Errorf("[scrobble:decodeResponse] parse response: %w", err)
	}

	return nil
}
