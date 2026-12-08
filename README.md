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

| Method | Endpoint |
| --- | --- |
| `ProfileSettings` | `GET /userprofile-service/userprofile/settings` |
| `Activities` | `GET /activitylist-service/activities/search/activities` |
| `ActivityWorkouts` | `GET /activity-service/activity/{id}/workouts` |
| `DownloadActivity` | `GET /download-service/files/activity/{id}` |
| `DailySummaries` | `GET /usersummary-service/v2/dailysummaries` |
| `DailySleep` | `GET /sleep-service/sleep/dailySleep` |
| `Get` | any other path, decoded into a value you pass |

Errors from Garmin come back as `*garmin.APIError`, with the status code and body:

```go
var apiErr *garmin.APIError
if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
	// ...
}
```

## Every endpoint: generate them from Garmin's OpenAPI spec

The `endpoints` package gets a generated method for every endpoint in Garmin's
spec. It is empty until you generate it. You need Go 1.25 or newer for this step.

1. Save Garmin's spec as `endpoints/openapi.yaml`.
2. From the repository root:

       go get -tool github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest
       go generate ./...
       go mod tidy
       go build ./...

3. Commit `endpoints/endpoints.gen.go`. `go get` never runs `go generate`, so
   users only get the generated code if it is in the repository.

Then:

```go
api, err := endpoints.NewClientWithResponses(garmin.DefaultBaseURL,
	endpoints.WithHTTPClient(garmin.NewHTTPClient(apiKey)))
```

`garmin.NewHTTPClient` handles the tokens, exactly as for `garmin.New`. Method
names come from the spec's `operationId` values; `go doc ./endpoints` lists them.
After Garmin changes the spec, replace the file and run `go generate ./...` again.

## Command-line tool

    go install github.com/Pannakoek/garmin-personal-go/cmd/garmin@latest
    export GARMIN_PERSONAL_API_KEY=...

    garmin                       # activities from the last 30 days
    garmin -days 7 -limit 3
    garmin -profile              # profile settings as JSON
    garmin -workouts 123456789   # workouts attached to an activity
    garmin -download 123456789   # saves activity-123456789.zip
    garmin -get /some/path       # any endpoint, as JSON

## Development

    go test -race ./...

`GARMIN_PERSONAL_API_BASE_URL` points the command-line tool at another server,
for example a fake one on your own machine.

## License

MIT, see `LICENSE`.
