package garmin

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// refreshMargin: a cached token with less than this left is replaced, so it cannot expire mid-run.
const refreshMargin = time.Hour

// DefaultCachePath returns ~/.config/garmin/go-access-token.json.
func DefaultCachePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "garmin", "go-access-token.json"), nil
}

// LoadToken reads a token saved by SaveToken.
func LoadToken(path string) (Token, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Token{}, err
	}
	var t Token
	if err := json.Unmarshal(data, &t); err != nil {
		return Token{}, err
	}
	return t, nil
}

// SaveToken writes the token to path, readable only by you (permissions 0600).
func SaveToken(path string, t Token) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// StillValid reports whether the token exists and has more than margin left.
// (t Token) without a * is a value receiver: the method gets a copy, which is fine for reading.
func (t Token) StillValid(margin time.Duration) bool {
	return t.AccessToken != "" && time.Until(t.ExpiresAt) > margin
}

// GetToken returns the cached token if it is still good, otherwise fetches and caches a new one.
func GetToken(baseURL, apiKey, cachePath string) (Token, error) {
	cached, err := LoadToken(cachePath)
	if err == nil && cached.StillValid(refreshMargin) {
		return cached, nil
	}

	// Anything else (no file yet, broken JSON, token about to expire)
	// just means we fetch a new token and overwrite the file.

	fresh, err := ObtainToken(baseURL, apiKey)
	if err != nil {
		return Token{}, err
	}
	if err := SaveToken(cachePath, fresh); err != nil {
		return Token{}, err
	}
	return fresh, nil
}
