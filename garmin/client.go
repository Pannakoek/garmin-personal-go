package garmin

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// httpClient is shared by every request. Go's default client never times out,
// so we set a limit ourselves.
var httpClient = &http.Client{Timeout: 30 * time.Second}

// APIError is returned when Garmin answers with a non-2xx status code.
// It satisfies Go's built-in error interface because it has an Error() string method.
type APIError struct {
	Method     string
	Path       string
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s %s returned HTTP %d: %s", e.Method, e.Path, e.StatusCode, strings.TrimSpace(e.Body))
}

// Workout is one saved workout from the list.
type Workout struct {
	Index        int           `json:"index"`
	WorkoutName  string        `json:"workoutName"`
	TimeCreated  string        `json:"timeCreated"` // no time zone in the data, so keep it a string
	Sport        string        `json:"sport"`
	Manufacturer string        `json:"manufacturer"`
	Steps        []WorkoutStep `json:"steps"`
}

// WorkoutStep is one step inside a workout.
// Pointers (*string, *float64) can hold JSON null, like Optional[...] in Python.
type WorkoutStep struct {
	StepIndex           int      `json:"stepIndex"`
	Name                *string  `json:"name"`
	Intensity           string   `json:"intensity"`
	DurationType        string   `json:"durationType"`
	DurationValue       *float64 `json:"durationValue"`
	TargetType          string   `json:"targetType"`
	TargetValue         *float64 `json:"targetValue"`
	Notes               *string  `json:"notes"`
	ExerciseCategory    string   `json:"exerciseCategory"`
	ExerciseName        *string  `json:"exerciseName"`
	ExerciseWeightValue *float64 `json:"exerciseWeightValue"`
	WeightDisplayUnit   string   `json:"weightDisplayUnit"`
}

// Client reads data from the Personal API with an access token.
type Client struct {
	BaseURL     string
	AccessToken string
	HTTP        *http.Client
}

// NewClient is Go's version of __init__: a plain function that builds and returns a Client.
func NewClient(baseURL, accessToken string) *Client {
	return &Client{
		BaseURL:     strings.TrimRight(baseURL, "/"),
		AccessToken: accessToken,
		HTTP:        httpClient,
	}
}

// getJSON sends GET BaseURL+path?query and decodes the JSON answer into out.
// out must be a pointer, so json.Unmarshal can fill in the caller's variable.
func (c *Client) getJSON(path string, query url.Values, out any) error {
	fullURL := c.BaseURL + path
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}

	req, err := http.NewRequest(http.MethodGet, fullURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("GET %s: %w", path, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response from %s: %w", path, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &APIError{Method: "GET", Path: path, StatusCode: resp.StatusCode, Body: string(body)}
	}
	if len(body) == 0 {
		return nil // nothing to decode; out keeps its zero value
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decoding JSON from %s: %w", path, err)
	}
	return nil
}

// ProfileSettings returns your profile settings as a generic map, like a Python dict.
func (c *Client) ProfileSettings() (map[string]any, error) {
	var settings map[string]any
	err := c.getJSON("/userprofile-service/userprofile/settings", nil, &settings)
	return settings, err
}

// Activities returns up to limit activities between from and to (both dates included).
func (c *Client) Activities(from, to time.Time, limit int) ([]Activity, error) {
	query := url.Values{}
	query.Set("start", "0")
	query.Set("limit", strconv.Itoa(limit))
	query.Set("startDate", from.Format("2006-01-02"))
	query.Set("endDate", to.Format("2006-01-02"))

	var raw json.RawMessage
	if err := c.getJSON("/activitylist-service/activities/search/activities", query, &raw); err != nil {
		return nil, err
	}

	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil, nil
	}

	// Garmin's Python client accepts either a bare list or an object that wraps the list.
	if raw[0] == '[' {
		var list []Activity
		err := json.Unmarshal(raw, &list)
		return list, err
	}
	var wrapped struct {
		Activities   []Activity `json:"activities"`
		ActivityList []Activity `json:"activityList"`
	}
	if err := json.Unmarshal(raw, &wrapped); err != nil {
		return nil, fmt.Errorf("unexpected activities response: %w", err)
	}
	if wrapped.Activities != nil {
		return wrapped.Activities, nil
	}
	return wrapped.ActivityList, nil
}

func (c *Client) ActivityTypes() ([]ActivityType, error) {
	var raw json.RawMessage
	if err := c.getJSON("/activity-service/activity/activityTypes/simple", nil, &raw); err != nil {
		return nil, err
	}

	fmt.Println(raw)

	var types []ActivityType
	if err := json.Unmarshal(raw, &types); err != nil {
		return nil, fmt.Errorf("unexpected activities response: %w", err)
	}

	return types, nil
}

// ActivityWorkouts returns the workouts attached to the activity with the given ID.
func (c *Client) ActivityWorkouts(activityID int64) ([]Workout, error) {
	path := "/activity-service/activity/" + strconv.FormatInt(activityID, 10) + "/workouts"

	// getJSON has already read the body; here it splits the top-level list
	// into one raw chunk per workout, without decoding them yet.
	var items []json.RawMessage
	if err := c.getJSON(path, nil, &items); err != nil {
		return nil, err
	}

	// Decode the workouts one by one, so an error says which one failed.
	workouts := make([]Workout, 0, len(items))
	for i, item := range items {
		var w Workout
		if err := json.Unmarshal(item, &w); err != nil {
			return nil, fmt.Errorf("activity %d, workout %d: %w\n%s", activityID, i, err, item)
		}
		workouts = append(workouts, w)
	}
	return workouts, nil
}
