// Package endpoints holds Go code generated from Garmin's OpenAPI spec:
// a method for every endpoint and a struct for every schema.
//
// It stays empty until you generate it. Put Garmin's spec in this folder as
// openapi.yaml, then run these commands from the repository root:
//
//	go get -tool github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest
//	go generate ./...
//	go mod tidy
//
// Never edit endpoints.gen.go by hand: run go generate again instead.
//
// Create a client that gets its access tokens from package garmin:
//
//	api, err := endpoints.NewClientWithResponses(garmin.DefaultBaseURL,
//		endpoints.WithHTTPClient(garmin.NewHTTPClient(apiKey)))
package endpoints

//go:generate go tool oapi-codegen -config oapi-codegen.yaml openapi.yaml
