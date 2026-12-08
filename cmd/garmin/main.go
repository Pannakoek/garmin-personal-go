// Command garmin prints your Garmin Connect data in the terminal.
//
// Set GARMIN_PERSONAL_API_KEY first, then for example:
//
//	garmin                       recent activities (last 30 days)
//	garmin -days 7 -limit 3      fewer, more recent activities
//	garmin -profile              profile settings as JSON
//	garmin -sleep 2026-12-07     sleep data for one night as JSON
//	garmin -hr 123456789         average heart rate and every reading of an activity
//	garmin -workouts 123456789   workouts attached to an activity
//	garmin -download 123456789   save the original activity file as a ZIP
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	garmin "github.com/Pannakoek/garmin-personal-go"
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
	sleepDay := flag.String("sleep", "", "print the sleep data for this date (YYYY-MM-DD) as JSON")
	heartRateOf := flag.Int64("hr", 0, "print the average heart rate and every reading of the activity with this ID")
	workoutsOf := flag.Int64("workouts", 0, "print the workouts attached to the activity with this ID")
	downloadID := flag.Int64("download", 0, "save the original file of the activity with this ID")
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

	case *sleepDay != "":
		day, err := time.Parse("2006-01-02", *sleepDay)
		if err != nil {
			return fmt.Errorf("-sleep must look like 2026-12-01: %w", err)
		}
		sleep, err := client.DailySleep(ctx, day)
		if err != nil {
			return err
		}
		return printJSON(sleep)

	case *heartRateOf != 0:
		return printHeartRate(ctx, client, *heartRateOf)

	case *workoutsOf != 0:
		return printWorkouts(ctx, client, *workoutsOf)

	case *downloadID != 0:
		return download(ctx, client, *downloadID)

	default:
		return printActivities(ctx, client, *days, *limit, *endFlag)
	}
}

// value returns what p points to, or the zero value of its type when p is nil.
// The generated types use pointers for every optional field, so this saves a
// nil check per field. [T any] makes it a generic function: it works for
// *string, *float64, *int64 and any other pointer type.
func value[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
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
		sport := ""
		if a.ActivityType != nil {
			sport = value(a.ActivityType.TypeKey)
		}
		fmt.Printf("%d %-19s  %-18s %8.2f km %7.1f min  %s\n",
			value(a.ActivityId), value(a.StartTimeLocal), sport,
			value(a.Distance)/1000, value(a.Duration)/60, value(a.ActivityName))
	}
	return nil
}

func printHeartRate(ctx context.Context, client *garmin.Client, activityID int64) error {
	// The average comes from Garmin's activity summary (a JSON endpoint).
	summary, err := client.Activity(ctx, activityID)
	if err != nil {
		return err
	}
	if summary != nil && summary.SummaryDTO != nil && summary.SummaryDTO.AverageHR != nil {
		fmt.Printf("Average heart rate: %.0f bpm (max %.0f bpm)\n",
			*summary.SummaryDTO.AverageHR, value(summary.SummaryDTO.MaxHR))
	}

	// Every reading comes from the activity's FIT file.
	samples, err := client.HeartRateSamples(ctx, activityID)
	if err != nil {
		return err
	}
	if len(samples) == 0 {
		fmt.Println("This activity has no heart rate readings.")
		return nil
	}
	fmt.Printf("%d readings:\n", len(samples))
	start := samples[0].Time
	for _, s := range samples {
		elapsed := s.Time.Sub(start)
		fmt.Printf("%02d:%02d:%02d  %s  %3d bpm\n",
			int(elapsed.Hours()), int(elapsed.Minutes())%60, int(elapsed.Seconds())%60,
			s.Time.Local().Format("15:04:05"), s.BPM)
	}
	return nil
}

func printWorkouts(ctx context.Context, client *garmin.Client, activityID int64) error {
	workouts, err := client.ActivityWorkouts(ctx, activityID)
	if err != nil {
		return err
	}
	for _, w := range workouts {
		steps := value(w.Steps)
		fmt.Printf("%s (%s, %d steps)\n", value(w.WorkoutName), value(w.Sport), len(steps))
		for _, s := range steps {
			name := value(s.ExerciseCategory)
			if s.ExerciseName != nil {
				name = *s.ExerciseName
			}
			weight := ""
			if s.ExerciseWeightValue != nil {
				weight = fmt.Sprintf("%.1f %s", *s.ExerciseWeightValue, value(s.WeightDisplayUnit))
			}
			fmt.Printf("  %2d. %-8s %-28s %s\n", value(s.StepIndex)+1, value(s.Intensity), name, weight)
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
