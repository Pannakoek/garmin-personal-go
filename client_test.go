package garmin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

// route is a fixed answer of the fake API for one path.
type route struct {
	contentType string
	body        string
}

// fakeAPI answers the token endpoint and serves fixed answers for some paths.
// Any other path gets a 404. It records the query string of the last request.
func fakeAPI(t *testing.T, routes map[string]route, lastQuery *string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == tokenPath {
			w.Header().Set("Content-Type", "text/plain")
			fmt.Fprint(w, fakeJWT(1, time.Now().Add(24*time.Hour)))
			return
		}
		if lastQuery != nil {
			*lastQuery = r.URL.RawQuery
		}
		answer, ok := routes[r.URL.Path]
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", answer.contentType)
		fmt.Fprint(w, answer.body)
	}))
	t.Cleanup(server.Close)
	return server
}

func jsonRoute(body string) route { return route{contentType: "application/json", body: body} }

func TestNewRejectsEmptyKey(t *testing.T) {
	if _, err := New(""); err == nil {
		t.Error("expected an error for an empty key")
	}
}

func TestActivities(t *testing.T) {
	var query string
	server := fakeAPI(t, map[string]route{
		"/activitylist-service/activities/search/activities": jsonRoute(`[{"activityId": 42,
			"activityName": "Morning Run", "startTimeLocal": "2026-11-29 07:15:00",
			"activityType": {"typeKey": "running"}, "distance": 10250.5, "duration": 3120, "averageHR": 151}]`),
	}, &query)
	client, _ := New("test-key", WithBaseURL(server.URL))
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)

	activities, err := client.Activities(context.Background(), from, to, 5)
	if err != nil {
		t.Fatal(err)
	}
	q, _ := url.ParseQuery(query)
	if q.Get("startDate") != "2026-11-01" || q.Get("endDate") != "2026-11-30" || q.Get("limit") != "5" || q.Get("start") != "0" {
		t.Errorf("query = %s", query)
	}
	if len(activities) != 1 {
		t.Fatalf("got %d activities, want 1", len(activities))
	}
	a := activities[0]
	if *a.ActivityId != 42 || *a.ActivityType.TypeKey != "running" || *a.Distance != 10250.5 {
		t.Errorf("decoded activity looks wrong: %+v", a)
	}
}

// workoutsJSON is a real response from the activity workouts endpoint.
const workoutsJSON = `[{"index":0,"workoutName":"Quads, Hamstrings, Glutes & Calv","timeCreated":"2025-04-21T20:36:59.0",
	"sport":"TRAINING","manufacturer":"GARMIN","multisportSet":null,"steps":[{"stepIndex":0,"name":null,
	"intensity":"WARMUP","durationType":"OPEN","durationValue":null,"targetType":"OPEN","targetValue":0.0,
	"targetValueLow":null,"targetValueHigh":null,"notes":null,"equipmentType":null,"exerciseCategory":"WARM_UP",
	"exerciseName":null,"exerciseWeightValue":null,"weightDisplayUnit":"KILOGRAM"}]}]`

func TestActivityWorkouts(t *testing.T) {
	server := fakeAPI(t, map[string]route{
		"/activity-service/activity/25248983640/workouts": jsonRoute(workoutsJSON),
	}, nil)
	client, _ := New("test-key", WithBaseURL(server.URL))

	workouts, err := client.ActivityWorkouts(context.Background(), 25248983640)
	if err != nil {
		t.Fatal(err)
	}
	if len(workouts) != 1 || *workouts[0].WorkoutName != "Quads, Hamstrings, Glutes & Calv" {
		t.Fatalf("got %+v", workouts)
	}
	step := (*workouts[0].Steps)[0]
	if *step.ExerciseCategory != "WARM_UP" || step.ExerciseWeightValue != nil || step.ExerciseName != nil {
		t.Errorf("decoded step looks wrong: %+v", step)
	}
}

func TestWrongJSONShapeGivesAnError(t *testing.T) {
	server := fakeAPI(t, map[string]route{
		"/activity-service/activity/7/workouts": jsonRoute(`[{"steps": 8234}]`),
	}, nil)
	client, _ := New("test-key", WithBaseURL(server.URL))

	if _, err := client.ActivityWorkouts(context.Background(), 7); err == nil {
		t.Error("expected a decoding error when steps is a number")
	}
}

func TestDownloadActivityReturnsRawBytes(t *testing.T) {
	zipBytes := "PK\x03\x04fake zip"
	server := fakeAPI(t, map[string]route{
		"/download-service/files/activity/99": {contentType: "application/x-zip-compressed", body: zipBytes},
	}, nil)
	client, _ := New("test-key", WithBaseURL(server.URL))

	data, err := client.DownloadActivity(context.Background(), 99)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != zipBytes {
		t.Errorf("got %q", data)
	}
}

func TestProfileSettings(t *testing.T) {
	server := fakeAPI(t, map[string]route{
		"/userprofile-service/userprofile/settings": jsonRoute(`{"displayName": "runner42"}`),
	}, nil)
	client, _ := New("test-key", WithBaseURL(server.URL))

	settings, err := client.ProfileSettings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if settings == nil || settings.DisplayName == nil || *settings.DisplayName != "runner42" {
		t.Errorf("got %+v", settings)
	}
}

func TestDailySummaries(t *testing.T) {
	var query string
	server := fakeAPI(t, map[string]route{
		"/usersummary-service/v2/dailysummaries": jsonRoute(`{"data": [{"calendarDate": "2026-12-01"}, {"calendarDate": "2026-12-02"}]}`),
	}, &query)
	client, _ := New("test-key", WithBaseURL(server.URL))
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	days, err := client.DailySummaries(context.Background(), from, from.AddDate(0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	q, _ := url.ParseQuery(query)
	if q.Get("startDate") != "2026-12-01" || q.Get("endDate") != "2026-12-02" {
		t.Errorf("query = %s", query)
	}
	if len(days) != 2 || days[1].CalendarDate.Format("2006-01-02") != "2026-12-02" {
		t.Errorf("got %+v", days)
	}
}

func TestMissingEndpointGivesAPIError(t *testing.T) {
	server := fakeAPI(t, nil, nil)
	client, _ := New("test-key", WithBaseURL(server.URL))

	_, err := client.DailySleep(context.Background(), time.Now())
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound || apiErr.Operation != "getDailySleep" {
		t.Fatalf("expected an *APIError from getDailySleep with 404, got %v", err)
	}
}

func TestGeneratedMethodsAreAvailableOnClient(t *testing.T) {
	server := fakeAPI(t, map[string]route{
		"/activity-service/activity/activityTypes/simple": jsonRoute(`[{"typeKey": "running"}]`),
	}, nil)
	client, _ := New("test-key", WithBaseURL(server.URL))

	// GetActivityTypesWithResponse comes straight from the generated code.
	resp, err := client.GetActivityTypesWithResponse(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if resp.JSON200 == nil || len(*resp.JSON200) != 1 {
		t.Errorf("got status %d, body %s", resp.StatusCode(), resp.Body)
	}
}
