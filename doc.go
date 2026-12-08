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
// Methods such as Activities and ActivityWorkouts cover the endpoints Garmin's
// own Python client uses. Get calls any other endpoint by its path. For a
// generated method for every endpoint in Garmin's OpenAPI spec, see the
// endpoints sub-package.
package garmin
