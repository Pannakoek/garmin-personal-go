package garmin

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Pannakoek/garmin-personal-go/endpoints"
)

// DefaultBaseURL is where every Personal API request goes.
const DefaultBaseURL = "https://personal.connectapi.garmin.com"

// renewMargin: a token with less time than this left is replaced before use.
const renewMargin = 5 * time.Minute

// NewHTTPClient returns an *http.Client that adds a valid access token to every
// request it sends. It swaps apiKey for tokens by itself and shares one token
// between all requests, also when they run in many goroutines at once.
//
// New uses it for the Client. Use it directly only to build your own client
// from the endpoints package.
func NewHTTPClient(apiKey string) *http.Client {
	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: &tokenTransport{apiKey: apiKey, base: http.DefaultTransport},
	}
}

// token is a short-lived access token plus the moment it stops working.
type token struct {
	value     string
	expiresAt time.Time
}

// tokenTransport is an http.RoundTripper: the part of an http.Client that
// actually sends a request. It wraps the normal transport and adds the
// Authorization header on the way out.
type tokenTransport struct {
	apiKey string
	base   http.RoundTripper // does the real network work

	mu      sync.Mutex // only one goroutine at a time may read or replace current
	current token
}

// RoundTrip is the one method of the http.RoundTripper interface.
func (t *tokenTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.sendWithToken(req, false)
	if err != nil {
		return nil, err
	}

	// Garmin can revoke a token before it expires. Then it answers 401:
	// fetch a fresh token and try once more, if the request can be resent.
	if resp.StatusCode == http.StatusUnauthorized && req.Body == nil {
		resp.Body.Close()
		return t.sendWithToken(req, true)
	}
	return resp, nil
}

func (t *tokenTransport) sendWithToken(req *http.Request, forceNew bool) (*http.Response, error) {
	baseURL := req.URL.Scheme + "://" + req.URL.Host // the token endpoint lives on the same host
	tok, err := t.token(req.Context(), baseURL, forceNew)
	if err != nil {
		if req.Body != nil {
			req.Body.Close() // a RoundTripper must always close the request body
		}
		return nil, err
	}

	// A RoundTripper must not change the request it was given, so it edits a copy.
	withToken := req.Clone(req.Context())
	withToken.Header.Set("Authorization", "Bearer "+tok.value)
	return t.base.RoundTrip(withToken)
}

// token returns the current token, or fetches a new one when there is none,
// it is about to expire, or forceNew is set.
func (t *tokenTransport) token(ctx context.Context, baseURL string, forceNew bool) (token, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !forceNew && t.current.value != "" && time.Until(t.current.expiresAt) > renewMargin {
		return t.current, nil
	}
	fresh, err := obtainToken(ctx, t.base, baseURL, t.apiKey)
	if err != nil {
		return token{}, err
	}
	t.current = fresh
	return fresh, nil
}

// obtainToken swaps the API key for a fresh access token, through the
// generated ObtainAccessToken endpoint. Its client sends requests through base
// directly, so no bearer token is added to them.
func obtainToken(ctx context.Context, base http.RoundTripper, baseURL, apiKey string) (token, error) {
	sendAPIKey := func(ctx context.Context, req *http.Request) error {
		req.Header.Set("Authorization", "ApiKey "+apiKey)
		return nil
	}
	api, err := endpoints.NewClientWithResponses(baseURL,
		endpoints.WithHTTPClient(&http.Client{Transport: base, Timeout: 30 * time.Second}),
		endpoints.WithRequestEditorFn(sendAPIKey),
	)
	if err != nil {
		return token{}, err
	}

	resp, err := api.ObtainAccessTokenWithResponse(ctx)
	if err != nil {
		return token{}, fmt.Errorf("garmin: token request: %w", err)
	}
	if err := checkStatus("obtainAccessToken", resp); err != nil {
		return token{}, err
	}

	value := strings.TrimSpace(string(resp.Body))
	expiresAt, err := tokenExpiry(value)
	if err != nil {
		return token{}, err
	}
	return token{value: value, expiresAt: expiresAt}, nil
}

// tokenExpiry reads the "exp" field from the middle part of a JWT.
// It does not check the signature: it only needs to know when to renew.
func tokenExpiry(jwt string) (time.Time, error) {
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		return time.Time{}, errors.New("garmin: access token is not a JWT")
	}
	payload, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return time.Time{}, fmt.Errorf("garmin: decoding JWT payload: %w", err)
	}
	var claims struct {
		Exp float64 `json:"exp"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return time.Time{}, fmt.Errorf("garmin: reading JWT payload: %w", err)
	}
	if claims.Exp == 0 {
		return time.Time{}, errors.New("garmin: JWT has no exp field")
	}
	return time.Unix(int64(claims.Exp), 0), nil
}
