package garmin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakeAPI answers the token endpoint and serves fixed bodies for some paths.
// Any other path gets a 404.
func fakeAPI(t *testing.T, routes map[string]string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == tokenPath {
			fmt.Fprint(w, fakeJWT(1, time.Now().Add(24*time.Hour)))
			return
		}
		body, ok := routes[r.URL.Path]
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)
	return server
}

func TestNewRejectsEmptyKey(t *testing.T) {
	if _, err := New(""); err == nil {
		t.Error("expected an error for an empty key")
	}
}

func TestActivities(t *testing.T) {
	var gotQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == tokenPath {
			fmt.Fprint(w, fakeJWT(1, time.Now().Add(24*time.Hour)))
			return
		}
		gotQuery = r.URL.RawQuery
		fmt.Fprint(w, `[{"activityId": 42, "activityName": "Morning Run", "startTimeLocal": "2026-11-29 07:15:00",
			"activityType": {"typeKey": "running"}, "distance": 10250.5, "duration": 3120, "averageHR": 151}]`)
	}))
	defer server.Close()

	client, _ := New("test-key", WithBaseURL(server.URL))
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)

	activities, err := client.Activities(context.Background(), from, to, 5)
	if err != nil {
		t.Fatal(err)
	}
	if gotQuery != "endDate=2026-11-30&limit=5&start=0&startDate=2026-11-01" {
		t.Errorf("query = %s", gotQuery)
	}
	if len(activities) != 1 || activities[0].ID != 42 || activities[0].Type.TypeKey != "running" {
		t.Errorf("got %+v", activities)
	}
}

func TestActivitiesWrappedInObject(t *testing.T) {
	server := fakeAPI(t, map[string]string{
		"/activitylist-service/activities/search/activities": `{"activityList": [{"activityId": 1}, {"activityId": 2}]}`,
	})
	client, _ := New("test-key", WithBaseURL(server.URL))

	activities, err := client.Activities(context.Background(), time.Now(), time.Now(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(activities) != 2 || activities[1].ID != 2 {
		t.Errorf("got %+v", activities)
	}
}

// workoutsJSON is a real response shape from the activity workouts endpoint.
const workoutsJSON = `[{"index":0,"workoutName":"Quads, Hamstrings, Glutes & Calv","timeCreated":"2025-04-21T20:36:59.0",
	"sport":"TRAINING","manufacturer":"GARMIN","multisportSet":null,"steps":[{"stepIndex":0,"name":null,
	"intensity":"WARMUP","durationType":"OPEN","durationValue":null,"targetType":"OPEN","targetValue":0.0,
	"targetValueLow":null,"targetValueHigh":null,"notes":null,"equipmentType":null,"exerciseCategory":"WARM_UP",
	"exerciseName":null,"exerciseWeightValue":null,"weightDisplayUnit":"KILOGRAM"}]}]`

func TestActivityWorkouts(t *testing.T) {
	server := fakeAPI(t, map[string]string{
		"/activity-service/activity/25248983640/workouts": workoutsJSON,
	})
	client, _ := New("test-key", WithBaseURL(server.URL))

	workouts, err := client.ActivityWorkouts(context.Background(), 25248983640)
	if err != nil {
		t.Fatal(err)
	}
	if len(workouts) != 1 || workouts[0].WorkoutName != "Quads, Hamstrings, Glutes & Calv" {
		t.Fatalf("got %+v", workouts)
	}
	step := workouts[0].Steps[0]
	if step.ExerciseCategory != "WARM_UP" || step.ExerciseWeightValue != nil || step.TargetValue == nil {
		t.Errorf("decoded step looks wrong: %+v", step)
	}
}

func TestActivityWorkoutsNamesTheBadWorkout(t *testing.T) {
	server := fakeAPI(t, map[string]string{
		"/activity-service/activity/7/workouts": `[{"steps": []}, {"steps": 8234}]`,
	})
	client, _ := New("test-key", WithBaseURL(server.URL))

	_, err := client.ActivityWorkouts(context.Background(), 7)
	if err == nil || !strings.Contains(err.Error(), "activity 7, workout 1") {
		t.Errorf("error should name workout 1, got: %v", err)
	}
}

func TestDownloadActivityReturnsRawBytes(t *testing.T) {
	zipBytes := "PK\x03\x04fake zip"
	server := fakeAPI(t, map[string]string{
		"/download-service/files/activity/99": zipBytes,
	})
	client, _ := New("test-key", WithBaseURL(server.URL))

	data, err := client.DownloadActivity(context.Background(), 99)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != zipBytes {
		t.Errorf("got %q", data)
	}
}

func TestGetAnyEndpoint(t *testing.T) {
	server := fakeAPI(t, map[string]string{
		"/userprofile-service/userprofile/settings": `{"measurementSystem": "metric"}`,
	})
	client, _ := New("test-key", WithBaseURL(server.URL))

	settings, err := client.ProfileSettings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if settings["measurementSystem"] != "metric" {
		t.Errorf("got %v", settings)
	}
}

func TestMissingEndpointGivesAPIError(t *testing.T) {
	server := fakeAPI(t, nil)
	client, _ := New("test-key", WithBaseURL(server.URL))

	_, err := client.DailySleep(context.Background(), time.Now())
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
		t.Fatalf("expected an *APIError with 404, got %v", err)
	}
}
