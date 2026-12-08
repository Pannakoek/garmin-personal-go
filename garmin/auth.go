package garmin

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultBaseURL is where every Personal API request goes.
const DefaultBaseURL = "https://personal.connectapi.garmin.com"

// tokenPath starts with a lowercase letter, so only code inside package garmin can see it.
const tokenPath = "/personalapitoken-service/personal-api/personal-api-key/token"

// Token is a short-lived access token plus the moment it stops working.
// The `json:"..."` tags say which JSON names to use when the token is saved to disk.
type Token struct {
	AccessToken string    `json:"access_token"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// ObtainToken swaps a personal API key for a fresh access token.
func ObtainToken(baseURL, apiKey string) (Token, error) {
	req, err := http.NewRequest(http.MethodPost, baseURL+tokenPath, nil)
	if err != nil {
		return Token{}, err
	}
	req.Header.Set("Authorization", "ApiKey "+apiKey)
	req.Header.Set("Accept", "*/*")

	resp, err := httpClient.Do(req)
	if err != nil {
		return Token{}, fmt.Errorf("token request failed: %w", err)
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {

		}
	}(resp.Body)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Token{}, fmt.Errorf("reading token response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return Token{}, &APIError{Method: "POST", Path: tokenPath, StatusCode: resp.StatusCode, Body: string(body)}
	}

	accessToken := strings.TrimSpace(string(body))
	expiresAt, err := tokenExpiry(accessToken)
	if err != nil {
		return Token{}, err
	}
	return Token{AccessToken: accessToken, ExpiresAt: expiresAt}, nil
}

// tokenExpiry reads the "exp" field from the middle part of a JWT.
func tokenExpiry(jwt string) (time.Time, error) {
	parts := strings.Split(jwt, ".")

	if len(parts) != 3 {
		return time.Time{}, errors.New("access token is not a JWT: expected 3 parts separated by dots")
	}

	payload, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return time.Time{}, fmt.Errorf("decoding JWT payload: %w", err)
	}

	var claims struct {
		Exp float64 `json:"exp"`
	}

	if err := json.Unmarshal(payload, &claims); err != nil {
		return time.Time{}, fmt.Errorf("reading JWT payload: %w", err)
	}

	if claims.Exp == 0 {
		return time.Time{}, errors.New("JWT payload has no exp field")
	}

	return time.Unix(int64(claims.Exp), 0), nil
}
