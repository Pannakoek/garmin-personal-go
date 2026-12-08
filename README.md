# garmin-personal-go

Unofficial Go client for the [Garmin Connect Personal API](https://developer.garmin.com/gc-developer-program/personal/personal-api).
Not made or endorsed by Garmin.

## Install

    go get github.com/Pannakoek/garmin-personal-go@latest

## Use

Create a personal API key at
<https://connect.garmin.com/app/settings/personalApiToken>, then:

```go
client, err := garmin.New(os.Getenv("GARMIN_PERSONAL_API_KEY"))
if err != nil {
	log.Fatal(err)
}

end := time.Now()
activities, err := client.Activities(ctx, end.AddDate(0, 0, -7), end, 10)
```

The client swaps your API key for access tokens by itself. It fetches one on the
first request, shares it between all requests (also across goroutines), renews
it shortly before it expires, and replaces it once if Garmin answers `401`.

### Every endpoint is a method

All 29 operations in `endpoints/openapi.yaml` are generated methods on the
client, named after their `operationId`:

```go
resp, err := client.GetHrvWithResponse(ctx, openapi_types.Date{Time: day})
if err != nil {
	log.Fatal(err)
}
if resp.JSON200 != nil {
	fmt.Printf("%+v\n", *resp.JSON200)
}
```

`go doc ./endpoints ClientWithResponses` lists them all. Dates are
`openapi_types.Date` from `github.com/oapi-codegen/runtime/types`, and optional
fields in the returned types are pointers that are `nil` when Garmin leaves them out.

### Shortcuts

For the most used endpoints there are shortcuts that return the data directly,
or an error:

| Shortcut | Generated method it calls |
| --- | --- |
| `ProfileSettings` | `GetUserSettingsWithResponse` |
| `Activity` | `GetActivityWithResponse` |
| `Activities` | `SearchActivitiesWithResponse` |
| `ActivityWorkouts` | `GetActivityWorkoutsWithResponse` |
| `DownloadActivity` | `DownloadActivityFileWithResponse` |
| `DailySummaries` | `GetDailySummariesWithResponse` |
| `DailySleep` | `GetDailySleepWithResponse` |
| `HeartRateSamples` | `DownloadActivityFileWithResponse`, then reads the FIT file inside |

`HeartRateSamples` returns every heart rate reading of an activity (about one per
second). Garmin's JSON endpoints only have averages, so it reads the activity's
original FIT file with [github.com/muktihari/fit](https://github.com/muktihari/fit).

Errors from Garmin come back as `*garmin.APIError`, with the operation, the
status code and the body:

```go
var apiErr *garmin.APIError
if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
	// ...
}
```

## How the code is organised

Only the `endpoints` package knows Garmin's URLs. It is generated from
`endpoints/openapi.yaml` and is never edited by hand. Everything else, the token
handling included, calls generated methods and never builds a URL itself.

`endpoints/openapi.yaml` is Garmin's spec from their Swagger docs page, plus an
`operationId` for every operation and the token endpoint, which the Swagger spec
leaves out. The changes are listed at the top of the file.

After changing `endpoints/openapi.yaml`, regenerate from the repository root:

    go generate ./...
    go mod tidy

Commit `endpoints/endpoints.gen.go`: `go get` never runs `go generate`, so users
only get the generated code if it is in the repository.

## Command-line tool

    go install github.com/Pannakoek/garmin-personal-go/cmd/garmin@latest
    export GARMIN_PERSONAL_API_KEY=...

    garmin                       # activities from the last 30 days
    garmin -days 7 -limit 3
    garmin -profile              # profile settings as JSON
    garmin -sleep 2026-12-07     # sleep data for one night, as JSON
    garmin -hr 123456789         # average heart rate and every reading
    garmin -workouts 123456789   # workouts attached to an activity
    garmin -download 123456789   # saves activity-123456789.zip

## Development

    go test -race ./...

`GARMIN_PERSONAL_API_BASE_URL` points the command-line tool at another server,
for example a fake one on your own machine.

## License

MIT, see `LICENSE`.
