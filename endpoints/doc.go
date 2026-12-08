// Package endpoints holds Go code generated from Garmin's OpenAPI spec,
// openapi.yaml in this folder: a method for every endpoint and a struct for
// every schema. It is the only package that knows the API's URLs.
//
// Never edit endpoints.gen.go by hand. After changing openapi.yaml, run this
// from the repository root:
//
//	go generate ./...
//
// You rarely need this package directly: garmin.New returns a client that has
// every generated method, with access tokens handled for you. Use the types
// from here, such as endpoints.SummarizedActivityDTO, to name the data.
package endpoints

//go:generate go tool oapi-codegen -config oapi-codegen.yaml openapi.yaml
