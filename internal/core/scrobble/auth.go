package scrobble

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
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
	requestParams := client.signedParams(method, params)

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

	return client.doRequest("signedGet", request)
}

// signedPost performs a signed last.fm write API POST and returns the raw response body.
func (client *Client) signedPost(
	requestContext context.Context,
	method string,
	params map[string]string,
) ([]byte, error) {
	form := url.Values{}
	for name, value := range client.signedParams(method, params) {
		form.Set(name, value)
	}

	request, err := http.NewRequestWithContext(
		requestContext,
		http.MethodPost,
		client.baseURL,
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return nil, fmt.Errorf("[scrobble:signedPost] build request: %w", err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("User-Agent", userAgent)

	return client.doRequest("signedPost", request)
}

// signedParams builds the signed parameter set of an API call.
//
// Reference: https://www.last.fm/api/desktopauth
func (client *Client) signedParams(method string, params map[string]string) map[string]string {
	requestParams := map[string]string{
		"method":  method,
		"api_key": apiKey,
		"format":  "json",
	}
	for name, value := range params {
		requestParams[name] = value
	}
	requestParams["api_sig"] = sign(requestParams)

	return requestParams
}

// doRequest sends the given request and returns the raw response body, bounded by maxResponseBytes.
func (client *Client) doRequest(funcName string, request *http.Request) ([]byte, error) {
	response, err := client.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("[scrobble:%s] do request: %w", funcName, err)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes))
	if err != nil {
		return nil, fmt.Errorf("[scrobble:%s] read response: %w", funcName, err)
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
