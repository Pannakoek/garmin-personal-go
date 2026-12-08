package garmin_test

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Pannakoek/garmin-personal-go"
)

// These examples have no "Output:" comment, so go test compiles them but never
// runs them: they need a real API key and the network.

func ExampleNew() {
	client, err := garmin.New(os.Getenv("GARMIN_PERSONAL_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}

	end := time.Now()
	activities, err := client.Activities(context.Background(), end.AddDate(0, 0, -7), end, 10)
	if err != nil {
		log.Fatal(err)
	}
	for _, a := range activities {
		fmt.Printf("%s  %-10s %6.2f km  %s\n", a.StartTimeLocal, a.Type.TypeKey, a.DistanceMeters/1000, a.Name)
	}
}

func ExampleClient_ActivityWorkouts() {
	client, err := garmin.New(os.Getenv("GARMIN_PERSONAL_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}

	workouts, err := client.ActivityWorkouts(context.Background(), 25248983640)
	if err != nil {
		log.Fatal(err)
	}
	for _, w := range workouts {
		fmt.Printf("%s: %d steps\n", w.WorkoutName, len(w.Steps))
	}
}
