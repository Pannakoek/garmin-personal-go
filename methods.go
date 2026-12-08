package garmin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

const dateLayout = "2006-01-02" // Go's way of writing YYYY-MM-DD

// ProfileSettings returns your Garmin Connect profile settings.
// The fields are not documented here, so they come back as a generic map.
func (c *Client) ProfileSettings(ctx context.Context) (map[string]any, error) {
	var settings map[string]any
	err := c.Get(ctx, "/userprofile-service/userprofile/settings", nil, &settings)
	return settings, err
}

// Activities returns up to limit activities between from and to (both dates included).
func (c *Client) Activities(ctx context.Context, from, to time.Time, limit int) ([]Activity, error) {
	query := url.Values{}
	query.Set("start", "0")
	query.Set("limit", strconv.Itoa(limit))
	query.Set("startDate", from.Format(dateLayout))
	query.Set("endDate", to.Format(dateLayout))

	var raw json.RawMessage
	if err := c.Get(ctx, "/activitylist-service/activities/search/activities", query, &raw); err != nil {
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
		return nil, fmt.Errorf("garmin: unexpected activities response: %w", err)
	}
	if wrapped.Activities != nil {
		return wrapped.Activities, nil
	}
	return wrapped.ActivityList, nil
}

// ActivityWorkouts returns the workouts attached to the activity with the given ID.
func (c *Client) ActivityWorkouts(ctx context.Context, activityID int64) ([]Workout, error) {
	path := "/activity-service/activity/" + strconv.FormatInt(activityID, 10) + "/workouts"

	// Decode the workouts one by one, so an error says which one failed.
	var items []json.RawMessage
	if err := c.Get(ctx, path, nil, &items); err != nil {
		return nil, err
	}
	workouts := make([]Workout, 0, len(items))
	for i, item := range items {
		var w Workout
		if err := json.Unmarshal(item, &w); err != nil {
			return nil, fmt.Errorf("garmin: activity %d, workout %d: %w", activityID, i, err)
		}
		workouts = append(workouts, w)
	}
	return workouts, nil
}

// DownloadActivity returns the original file of an activity, as Garmin stores
// it: usually a ZIP archive holding a FIT file.
func (c *Client) DownloadActivity(ctx context.Context, activityID int64) ([]byte, error) {
	path := "/download-service/files/activity/" + strconv.FormatInt(activityID, 10)
	return c.getBytes(ctx, path, nil, "*/*")
}

// DailySummaries returns the daily summaries between from and to as raw JSON.
// Decode it into your own struct, or into a map[string]any to explore it.
func (c *Client) DailySummaries(ctx context.Context, from, to time.Time) (json.RawMessage, error) {
	query := url.Values{}
	query.Set("startDate", from.Format(dateLayout))
	query.Set("endDate", to.Format(dateLayout))
	var raw json.RawMessage
	err := c.Get(ctx, "/usersummary-service/v2/dailysummaries", query, &raw)
	return raw, err
}

// DailySleep returns the sleep data for one day as raw JSON.
// Decode it into your own struct, or into a map[string]any to explore it.
func (c *Client) DailySleep(ctx context.Context, day time.Time) (json.RawMessage, error) {
	query := url.Values{}
	query.Set("date", day.Format(dateLayout))
	var raw json.RawMessage
	err := c.Get(ctx, "/sleep-service/sleep/dailySleep", query, &raw)
	return raw, err
}
