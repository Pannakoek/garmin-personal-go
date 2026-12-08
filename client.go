package garmin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Client calls the Garmin Connect Personal API. It is safe to use from many
// goroutines at once. Create one with New.
type Client struct {
	baseURL string
	http    *http.Client
}

// Option changes a setting of a Client in New.
type Option func(*Client)

// WithBaseURL sends all requests to baseURL instead of DefaultBaseURL,
// for example to a fake server in tests.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(baseURL, "/") }
}

// New returns a Client that uses apiKey, your Garmin Connect personal API key.
func New(apiKey string, opts ...Option) (*Client, error) {
	if apiKey == "" {
		return nil, errors.New("garmin: API key is empty")
	}
	c := &Client{baseURL: DefaultBaseURL, http: NewHTTPClient(apiKey)}
	for _, opt := range opts {
		opt(c)
	}
	return c, nil
}

// APIError is returned when Garmin answers with a status code outside 200-299.
// Check for it with errors.As.
type APIError struct {
	Method     string
	Path       string
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("garmin: %s %s returned HTTP %d: %s", e.Method, e.Path, e.StatusCode, strings.TrimSpace(e.Body))
}

// Get sends GET path?query and decodes the JSON answer into out, which must be
// a pointer. Use it for any endpoint that has no method of its own, for example:
//
//	var sleep map[string]any
//	err := client.Get(ctx, "/sleep-service/sleep/dailySleep", url.Values{"date": {"2026-12-01"}}, &sleep)
func (c *Client) Get(ctx context.Context, path string, query url.Values, out any) error {
	body, err := c.getBytes(ctx, path, query, "application/json")
	if err != nil {
		return err
	}
	if len(body) == 0 {
		return nil // nothing to decode; out keeps its zero value
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("garmin: decoding JSON from %s: %w", path, err)
	}
	return nil
}

// getBytes sends GET path?query and returns the raw body of a 2xx answer.
func (c *Client) getBytes(ctx context.Context, path string, query url.Values, accept string) ([]byte, error) {
	fullURL := c.baseURL + path
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)

	resp, err := c.http.Do(req)
	if err != nil {
		var apiErr *APIError
		if errors.As(err, &apiErr) {
			return nil, apiErr // the token request failed, for example because of a wrong API key
		}
		return nil, fmt.Errorf("garmin: GET %s: %w", path, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("garmin: reading response from %s: %w", path, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, &APIError{Method: http.MethodGet, Path: path, StatusCode: resp.StatusCode, Body: string(body)}
	}
	return body, nil
}
