package garmin

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Pannakoek/garmin-personal-go/endpoints"
)

// Client calls the Garmin Connect Personal API. It is safe to use from many
// goroutines at once. Create one with New.
//
// Client embeds the generated *endpoints.ClientWithResponses, so every
// endpoint in Garmin's spec is a method on it, for example
// client.GetHrvWithResponse. The shortcut methods in this package, such as
// Activities, call those generated methods and return the data directly.
type Client struct {
	*endpoints.ClientWithResponses
}

// settings collects what the options passed to New change.
type settings struct {
	baseURL string
}

// Option changes a setting of a Client in New.
type Option func(*settings)

// WithBaseURL sends all requests to baseURL instead of DefaultBaseURL,
// for example to a fake server in tests.
func WithBaseURL(baseURL string) Option {
	return func(s *settings) { s.baseURL = baseURL }
}

// New returns a Client that uses apiKey, your Garmin Connect personal API key.
func New(apiKey string, opts ...Option) (*Client, error) {
	if apiKey == "" {
		return nil, errors.New("garmin: API key is empty")
	}
	s := settings{baseURL: DefaultBaseURL}
	for _, opt := range opts {
		opt(&s)
	}

	api, err := endpoints.NewClientWithResponses(s.baseURL, endpoints.WithHTTPClient(NewHTTPClient(apiKey)))
	if err != nil {
		return nil, err
	}
	return &Client{ClientWithResponses: api}, nil
}

// APIError is returned when Garmin answers with a status code outside 200-299.
// Check for it with errors.As.
type APIError struct {
	Operation  string // the operationId in the spec, such as "searchActivities"
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("garmin: %s returned HTTP %d: %s", e.Operation, e.StatusCode, strings.TrimSpace(e.Body))
}

// response is what every generated ...Response type has in common.
// The generated types satisfy it without knowing it exists.
type response interface {
	StatusCode() int
	GetBody() []byte
}

// requestError returns err, or only the *APIError inside it when getting a
// token failed. That turns `Get "https://...": garmin: obtainAccessToken
// returned HTTP 401: ...` into the shorter `garmin: obtainAccessToken returned
// HTTP 401: ...`.
func requestError(err error) error {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr
	}
	return err
}

// checkStatus returns an *APIError when resp's status code is outside 200-299.
func checkStatus(operation string, resp response) error {
	if code := resp.StatusCode(); code < 200 || code > 299 {
		return &APIError{Operation: operation, StatusCode: code, Body: string(resp.GetBody())}
	}
	return nil
}
