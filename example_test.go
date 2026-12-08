package garmin_test

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	garmin "github.com/Pannakoek/garmin-personal-go"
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
		if a.ActivityName != nil && a.Distance != nil {
			fmt.Printf("%s: %.2f km\n", *a.ActivityName, *a.Distance/1000)
		}
	}
}

// Every endpoint in Garmin's spec is also a generated method on the Client.
func ExampleClient_GetHrvWithResponse() {
	client, err := garmin.New(os.Getenv("GARMIN_PERSONAL_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}

	yesterday := time.Now().AddDate(0, 0, -1)
	resp, err := client.GetHrvWithResponse(context.Background(), openapi_types.Date{Time: yesterday})
	if err != nil {
		log.Fatal(err)
	}
	if resp.JSON200 == nil {
		log.Fatalf("HTTP %d: %s", resp.StatusCode(), resp.Body)
	}
	fmt.Printf("%+v\n", *resp.JSON200)
}
