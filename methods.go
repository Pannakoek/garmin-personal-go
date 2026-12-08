package garmin

import (
	"context"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/Pannakoek/garmin-personal-go/endpoints"
)

// The shortcuts below never build a URL themselves: each one calls a generated
// method from the endpoints package and returns its data, or an error.
// Optional fields in the returned types are pointers and are nil when Garmin
// leaves them out.

// ProfileSettings returns your Garmin Connect profile settings.
func (c *Client) ProfileSettings(ctx context.Context) (*endpoints.UserSettingsDTO, error) {
	resp, err := c.GetUserSettingsWithResponse(ctx)
	if err != nil {
		return nil, requestError(err)
	}
	if err := checkStatus("getUserSettings", resp); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}

// Activity returns the summary of one activity: averages, totals, laps and more.
func (c *Client) Activity(ctx context.Context, activityID int64) (*endpoints.ActivitySummaryDTO, error) {
	resp, err := c.GetActivityWithResponse(ctx, activityID)
	if err != nil {
		return nil, requestError(err)
	}
	if err := checkStatus("getActivity", resp); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}

// Activities returns up to limit activities between from and to (both dates included).
func (c *Client) Activities(ctx context.Context, from, to time.Time, limit int) ([]endpoints.SummarizedActivityDTO, error) {
	start, max := int32(0), int32(limit)
	resp, err := c.SearchActivitiesWithResponse(ctx, &endpoints.SearchActivitiesParams{
		Start:     &start,
		Limit:     &max,
		StartDate: &openapi_types.Date{Time: from},
		EndDate:   &openapi_types.Date{Time: to},
	})
	if err != nil {
		return nil, requestError(err)
	}
	if err := checkStatus("searchActivities", resp); err != nil {
		return nil, err
	}
	if resp.JSON200 == nil {
		return nil, nil
	}
	return *resp.JSON200, nil
}

// ActivityWorkouts returns the workouts attached to the activity with the given ID.
func (c *Client) ActivityWorkouts(ctx context.Context, activityID int64) ([]endpoints.ActivityWorkoutDTO, error) {
	resp, err := c.GetActivityWorkoutsWithResponse(ctx, activityID)
	if err != nil {
		return nil, requestError(err)
	}
	if err := checkStatus("getActivityWorkouts", resp); err != nil {
		return nil, err
	}
	if resp.JSON200 == nil {
		return nil, nil
	}
	return *resp.JSON200, nil
}

// DownloadActivity returns the original file of an activity, as Garmin stores
// it: a ZIP archive, usually holding a FIT file.
func (c *Client) DownloadActivity(ctx context.Context, activityID int64) ([]byte, error) {
	resp, err := c.DownloadActivityFileWithResponse(ctx, activityID)
	if err != nil {
		return nil, requestError(err)
	}
	if err := checkStatus("downloadActivityFile", resp); err != nil {
		return nil, err
	}
	return resp.Body, nil
}

// DailySummaries returns one summary per day between from and to (at most 1 year).
func (c *Client) DailySummaries(ctx context.Context, from, to time.Time) ([]endpoints.UserDailySummaryV2DTO, error) {
	resp, err := c.GetDailySummariesWithResponse(ctx, &endpoints.GetDailySummariesParams{
		StartDate: &openapi_types.Date{Time: from},
		EndDate:   &openapi_types.Date{Time: to},
	})
	if err != nil {
		return nil, requestError(err)
	}
	if err := checkStatus("getDailySummaries", resp); err != nil {
		return nil, err
	}
	if resp.JSON200 == nil || resp.JSON200.Data == nil {
		return nil, nil
	}
	return *resp.JSON200.Data, nil
}

// DailySleep returns the sleep data for one day, or nil when there is none.
func (c *Client) DailySleep(ctx context.Context, day time.Time) (*endpoints.DailySleepDTO, error) {
	resp, err := c.GetDailySleepWithResponse(ctx, &endpoints.GetDailySleepParams{
		Date: &openapi_types.Date{Time: day},
	})
	if err != nil {
		return nil, requestError(err)
	}
	if err := checkStatus("getDailySleep", resp); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}
