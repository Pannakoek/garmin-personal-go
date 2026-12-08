// Package garmin is an unofficial Go client for the Garmin Connect Personal API.
// It is not made or endorsed by Garmin.
//
// Create a personal API key in Garmin Connect, then:
//
//	client, err := garmin.New(os.Getenv("GARMIN_PERSONAL_API_KEY"))
//	if err != nil {
//		log.Fatal(err)
//	}
//	activities, err := client.Activities(ctx, time.Now().AddDate(0, 0, -7), time.Now(), 10)
//
// The client swaps the API key for access tokens by itself: it fetches one on
// the first request, reuses it, and renews it shortly before it expires.
//
// Every endpoint in Garmin's OpenAPI spec is a generated method on the client,
// such as GetHrvWithResponse. Methods such as Activities and ActivityWorkouts
// are shortcuts that call a generated method and return its data directly.
// No code in this package builds a URL itself: every request goes through the
// endpoints sub-package, which is generated from endpoints/openapi.yaml.
package garmin
