// Command garmin prints your Garmin Connect data in the terminal.
//
// Set GARMIN_PERSONAL_API_KEY first, then for example:
//
//	garmin                       recent activities (last 30 days)
//	garmin -days 7 -limit 3      fewer, more recent activities
//	garmin -profile              profile settings as JSON
//	garmin -workouts 123456789   workouts attached to an activity
//	garmin -download 123456789   save the original activity file as a ZIP
//	garmin -get /some/path       any endpoint, printed as JSON
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/Pannakoek/garmin-personal-go"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	days := flag.Int("days", 30, "how many days back to look for activities")
	limit := flag.Int("limit", 10, "maximum number of activities to show")
	endFlag := flag.String("end", "", "last date to include, as YYYY-MM-DD (default: today)")
	profile := flag.Bool("profile", false, "print your profile settings as JSON")
	workoutsOf := flag.Int64("workouts", 0, "print the workouts attached to the activity with this ID")
	downloadID := flag.Int64("download", 0, "save the original file of the activity with this ID")
	rawPath := flag.String("get", "", "GET any endpoint path and print the JSON")
	flag.Parse()

	apiKey := os.Getenv("GARMIN_PERSONAL_API_KEY")
	if apiKey == "" {
		return errors.New("set GARMIN_PERSONAL_API_KEY to your Garmin personal API key")
	}
	var opts []garmin.Option
	if baseURL := os.Getenv("GARMIN_PERSONAL_API_BASE_URL"); baseURL != "" {
		opts = append(opts, garmin.WithBaseURL(baseURL))
	}
	client, err := garmin.New(apiKey, opts...)
	if err != nil {
		return err
	}

	ctx := context.Background()
	switch {
	case *profile:
		settings, err := client.ProfileSettings(ctx)
		if err != nil {
			return err
		}
		return printJSON(settings)

	case *rawPath != "":
		var data any
		if err := client.Get(ctx, *rawPath, nil, &data); err != nil {
			return err
		}
		return printJSON(data)

	case *workoutsOf != 0:
		return printWorkouts(ctx, client, *workoutsOf)

	case *downloadID != 0:
		return download(ctx, client, *downloadID)

	default:
		return printActivities(ctx, client, *days, *limit, *endFlag)
	}
}

func printActivities(ctx context.Context, client *garmin.Client, days, limit int, endFlag string) error {
	end := time.Now()
	if endFlag != "" {
		parsed, err := time.Parse("2006-01-02", endFlag)
		if err != nil {
			return fmt.Errorf("-end must look like 2026-12-01: %w", err)
		}
		end = parsed
	}
	start := end.AddDate(0, 0, -days)

	activities, err := client.Activities(ctx, start, end, limit)
	if err != nil {
		return err
	}
	if len(activities) == 0 {
		fmt.Println("No activities between", start.Format("2006-01-02"), "and", end.Format("2006-01-02"))
		return nil
	}
	for _, a := range activities {
		fmt.Printf("%d %-19s  %-18s %8.2f km %7.1f min  %s\n",
			a.ID, a.StartTimeLocal, a.Type.TypeKey, a.DistanceMeters/1000, a.DurationSeconds/60, a.Name)
	}
	return nil
}

func printWorkouts(ctx context.Context, client *garmin.Client, activityID int64) error {
	workouts, err := client.ActivityWorkouts(ctx, activityID)
	if err != nil {
		return err
	}
	for _, w := range workouts {
		fmt.Printf("%s (%s, %d steps)\n", w.WorkoutName, w.Sport, len(w.Steps))
		for _, s := range w.Steps {
			name := s.ExerciseCategory
			if s.ExerciseName != nil {
				name = *s.ExerciseName
			}
			weight := ""
			if s.ExerciseWeightValue != nil {
				weight = fmt.Sprintf("%.1f %s", *s.ExerciseWeightValue, s.WeightDisplayUnit)
			}
			fmt.Printf("  %2d. %-8s %-28s %s\n", s.StepIndex+1, s.Intensity, name, weight)
		}
	}
	return nil
}

func download(ctx context.Context, client *garmin.Client, activityID int64) error {
	data, err := client.DownloadActivity(ctx, activityID)
	if err != nil {
		return err
	}
	name := fmt.Sprintf("activity-%d.zip", activityID)
	// O_EXCL makes OpenFile fail if the file already exists, so nothing is overwritten.
	f, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Printf("Saved %s (%d bytes)\n", name, len(data))
	return nil
}

func printJSON(v any) error {
	pretty, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(pretty))
	return nil
}
