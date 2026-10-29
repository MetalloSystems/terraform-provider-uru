// Package spec is the Uru API spec the provider is built from. Uru pushes
// openapi.json and VERSION on every release.
package spec

import _ "embed"

// OpenAPI is openapi.json.
//
//go:embed openapi.json
var OpenAPI []byte
