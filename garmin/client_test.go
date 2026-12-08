package garmin

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

// fakeJWT builds a token shaped like Garmin's: header.payload.signature.
func fakeJWT(exp int64) string {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf(`{"exp":%d}`, exp)))
	return header + "." + payload + ".fake-signature"
}

func TestTokenExpiry(t *testing.T) {
	got, err := tokenExpiry(fakeJWT(1_800_000_000))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Unix() != 1_800_000_000 {
		t.Errorf("got %d, want 1800000000", got.Unix())
	}
}

func TestTokenExpiryRejectsGarbage(t *testing.T) {
	if _, err := tokenExpiry("not-a-jwt"); err == nil {
		t.Error("expected an error for a string without dots")
	}
}

func TestObtainToken(t *testing.T) {
	exp := time.Now().Add(24 * time.Hour).Unix()

	// httptest.NewServer starts a real web server on localhost that runs this function.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != tokenPath {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "ApiKey test-key" {
			t.Errorf("Authorization header = %q", got)
		}
		fmt.Fprintln(w, fakeJWT(exp)) // plain text body, with a trailing newline like many servers send
	}))
	defer server.Close()

	token, err := ObtainToken(server.URL, "test-key")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token.AccessToken != fakeJWT(exp) {
		t.Errorf("token was not trimmed: %q", token.AccessToken)
	}
	if token.ExpiresAt.Unix() != exp {
		t.Errorf("ExpiresAt = %v", token.ExpiresAt)
	}
}

func TestActivities(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer abc" {
			t.Errorf("Authorization header = %q", got)
		}
		q := r.URL.Query()
		if q.Get("startDate") != "2026-11-01" || q.Get("endDate") != "2026-11-30" || q.Get("limit") != "5" {
			t.Errorf("unexpected query %s", r.URL.RawQuery)
		}
		fmt.Fprint(w, `[{"activityId": 42, "activityName": "Morning Run",
			"startTimeLocal": "2026-11-29 07:15:00", "activityType": {"typeKey": "running"},
			"distance": 10250.5, "duration": 3120, "averageHR": 151, "someFieldWeIgnore": true}]`)
	}))
	defer server.Close()

	client := NewClient(server.URL, "abc")
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)

	activities, err := client.Activities(from, to, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(activities) != 1 {
		t.Fatalf("got %d activities, want 1", len(activities))
	}
	a := activities[0]
	if a.ID != 42 || a.Name != "Morning Run" || a.Type.TypeKey != "running" || a.DistanceMeters != 10250.5 {
		t.Errorf("decoded activity looks wrong: %+v", a)
	}
}

func TestActivitiesWrappedInObject(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"activityList": [{"activityId": 1}, {"activityId": 2}]}`)
	}))
	defer server.Close()

	activities, err := NewClient(server.URL, "abc").Activities(time.Now(), time.Now(), 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(activities) != 2 || activities[1].ID != 2 {
		t.Errorf("got %+v", activities)
	}
}

func TestErrorStatusBecomesAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "token expired", http.StatusUnauthorized)
	}))
	defer server.Close()

	_, err := NewClient(server.URL, "old").ProfileSettings()

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected an *APIError, got %v", err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized {
		t.Errorf("StatusCode = %d, want 401", apiErr.StatusCode)
	}
}

func TestGetTokenUsesCache(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		fmt.Fprint(w, fakeJWT(time.Now().Add(24*time.Hour).Unix()))
	}))
	defer server.Close()

	cachePath := filepath.Join(t.TempDir(), "token.json") // t.TempDir is deleted after the test

	first, err := GetToken(server.URL, "key", cachePath)
	if err != nil {
		t.Fatalf("first call: %v", err)
	}
	second, err := GetToken(server.URL, "key", cachePath)
	if err != nil {
		t.Fatalf("second call: %v", err)
	}
	if calls != 1 {
		t.Errorf("token endpoint called %d times, want 1", calls)
	}
	if first.AccessToken != second.AccessToken {
		t.Error("second call did not return the cached token")
	}
}

func TestGetTokenReplacesNearlyExpiredToken(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		fmt.Fprint(w, fakeJWT(time.Now().Add(24*time.Hour).Unix()))
	}))
	defer server.Close()

	cachePath := filepath.Join(t.TempDir(), "token.json")
	almostExpired := Token{AccessToken: "old", ExpiresAt: time.Now().Add(10 * time.Minute)}
	if err := SaveToken(cachePath, almostExpired); err != nil {
		t.Fatal(err)
	}

	token, err := GetToken(server.URL, "key", cachePath)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || token.AccessToken == "old" {
		t.Errorf("expected a fresh token; calls=%d token=%q", calls, token.AccessToken)
	}
}
