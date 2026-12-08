package garmin

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const tokenPath = "/personalapitoken-service/personal-api/personal-api-key/token"

// fakeJWT builds a token shaped like Garmin's: header.payload.signature.
func fakeJWT(id int32, exp time.Time) string {
	enc := base64.RawURLEncoding.EncodeToString
	payload := fmt.Sprintf(`{"exp":%d,"jti":"token-%d"}`, exp.Unix(), id)
	return enc([]byte(`{"alg":"none"}`)) + "." + enc([]byte(payload)) + ".fake-signature"
}

// fakeGarmin is a test server that hands out numbered tokens and answers
// every other path with "{}", as long as the request carries a valid token.
type fakeGarmin struct {
	*httptest.Server
	tokenCalls    atomic.Int32
	tokenLifetime time.Duration
	validFrom     atomic.Int32 // tokens with a lower number count as revoked
}

func newFakeGarmin(t *testing.T, tokenLifetime time.Duration) *fakeGarmin {
	t.Helper()
	f := &fakeGarmin{tokenLifetime: tokenLifetime}
	f.validFrom.Store(1)
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == tokenPath {
			if r.Method != http.MethodPost || r.Header.Get("Authorization") != "ApiKey test-key" {
				http.Error(w, "invalid API key", http.StatusUnauthorized)
				return
			}
			n := f.tokenCalls.Add(1)
			time.Sleep(20 * time.Millisecond) // a slow token endpoint makes races more likely
			w.Header().Set("Content-Type", "text/plain")
			fmt.Fprint(w, fakeJWT(n, time.Now().Add(f.tokenLifetime)))
			return
		}
		if !hasValidTokenNumber(r.Header.Get("Authorization"), f.validFrom.Load(), f.tokenCalls.Load()) {
			http.Error(w, "token expired or revoked", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{}`)
	}))
	t.Cleanup(f.Close)
	return f
}

// hasValidTokenNumber decodes the "jti" of a bearer token and checks its number.
func hasValidTokenNumber(auth string, from, to int32) bool {
	jwt, ok := strings.CutPrefix(auth, "Bearer ")
	if !ok {
		return false
	}
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		return false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	for n := from; n <= to; n++ {
		if strings.Contains(string(payload), fmt.Sprintf(`"jti":"token-%d"`, n)) {
			return true
		}
	}
	return false
}

func TestManyGoroutinesShareOneToken(t *testing.T) {
	f := newFakeGarmin(t, 24*time.Hour)
	client, err := New("test-key", WithBaseURL(f.URL))
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := client.ProfileSettings(context.Background()); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()

	if n := f.tokenCalls.Load(); n != 1 {
		t.Errorf("token endpoint called %d times, want 1", n)
	}
}

func TestTokenIsRenewedWhenNearlyExpired(t *testing.T) {
	f := newFakeGarmin(t, time.Minute) // every token is already inside the 5-minute margin
	client, _ := New("test-key", WithBaseURL(f.URL))

	for i := 0; i < 3; i++ {
		if _, err := client.ProfileSettings(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if n := f.tokenCalls.Load(); n != 3 {
		t.Errorf("token endpoint called %d times, want 3", n)
	}
}

func TestRevokedTokenIsReplacedAfter401(t *testing.T) {
	f := newFakeGarmin(t, 24*time.Hour)
	client, _ := New("test-key", WithBaseURL(f.URL))
	ctx := context.Background()

	if _, err := client.ProfileSettings(ctx); err != nil {
		t.Fatal(err)
	}
	f.validFrom.Store(2) // Garmin revokes token 1

	if _, err := client.ProfileSettings(ctx); err != nil {
		t.Fatalf("request after revocation failed: %v", err)
	}
	if n := f.tokenCalls.Load(); n != 2 {
		t.Errorf("token endpoint called %d times, want 2", n)
	}
}

func TestWrongKeyGivesAPIError(t *testing.T) {
	f := newFakeGarmin(t, 24*time.Hour)
	client, _ := New("wrong-key", WithBaseURL(f.URL))

	_, err := client.ProfileSettings(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnauthorized || apiErr.Operation != "obtainAccessToken" {
		t.Fatalf("expected an *APIError from obtainAccessToken, got %v", err)
	}
}

func TestOriginalRequestIsNotChanged(t *testing.T) {
	f := newFakeGarmin(t, 24*time.Hour)
	httpClient := NewHTTPClient("test-key")

	req, _ := http.NewRequest(http.MethodGet, f.URL+"/anything", nil)
	resp, err := httpClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status %d", resp.StatusCode)
	}
	if req.Header.Get("Authorization") != "" {
		t.Error("RoundTrip changed the caller's request")
	}
}

func TestTokenExpiry(t *testing.T) {
	exp := time.Unix(1_800_000_000, 0)
	got, err := tokenExpiry(fakeJWT(1, exp))
	if err != nil || !got.Equal(exp) {
		t.Fatalf("got %v, %v", got, err)
	}
	if _, err := tokenExpiry("not-a-jwt"); err == nil {
		t.Error("expected an error for a string without dots")
	}
}
