package main

import (
	"Project-Sonoran/garmin"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// run holds the real program. Returning an error (instead of calling os.Exit everywhere)
// keeps the error handling in one place: main.
func run() error {
	//days := flag.Int("days", 30, "how many days back to look for activities")
	//limit := flag.Int("limit", 10, "maximum number of activities to show")
	//endFlag := flag.String("end", "", "last date to include, as YYYY-MM-DD (default: today)")
	showProfile := flag.Bool("profile", false, "print your profile settings as JSON instead of activities")
	flag.Parse()

	apiKey := os.Getenv("GARMIN_PERSONAL_API_KEY")
	if apiKey == "" {
		return errors.New("set GARMIN_PERSONAL_API_KEY to your Garmin personal API key")
	}
	baseURL := os.Getenv("GARMIN_PERSONAL_API_BASE_URL")
	if baseURL == "" {
		baseURL = garmin.DefaultBaseURL
	}

	//end := time.Now()
	//if *endFlag != "" {
	//	parsed, err := time.Parse("2006-01-02", *endFlag)
	//	if err != nil {
	//		return fmt.Errorf("-end must look like 2026-12-01: %w", err)
	//	}
	//	end = parsed
	//}
	//start := end.AddDate(0, 0, -*days)

	cachePath, err := garmin.DefaultCachePath()
	if err != nil {
		return err
	}
	token, err := garmin.GetToken(baseURL, apiKey, cachePath)
	if err != nil {
		return err
	}
	client := garmin.NewClient(baseURL, token.AccessToken)

	if *showProfile {
		settings, err := client.ProfileSettings()
		if err != nil {
			return err
		}
		pretty, err := json.MarshalIndent(settings, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(pretty))
		return nil
	}

	client.ActivityTypes()
	//fmt.Println(activityTypes)

	//activities, err := client.Activities(start, end, *limit)
	//if err != nil {
	//	return err
	//}
	//if len(activities) == 0 {
	//	fmt.Println("No activities between", start.Format("2006-01-02"), "and", end.Format("2006-01-02"))
	//	return nil
	//}
	//for _, a := range activities {
	//	fmt.Printf("%d %-19s  %-18s %8.2f km %7.1f min  %s\n",
	//		a.ID, a.StartTimeLocal, a.Type.TypeKey, a.DistanceMeters/1000, a.DurationSeconds/60, a.Name)
	//	workouts, err := client.ActivityWorkouts(a.ID)
	//	if err != nil {
	//		return err
	//	}
	//	for _, w := range workouts {
	//		if len(w.Steps) > 0 {
	//			fmt.Printf("%s: %d steps\n", w.WorkoutName, len(w.Steps))
	//			for _, step := range w.Steps {
	//				fmt.Println(step.ExerciseName)
	//			}
	//		}
	//	}
	//}

	return nil
}
