package apispec

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"testing"
)

const doc = `{
  "paths": {
    "/vms": {
      "post": {
        "requestBody": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/createVM"}}}},
        "responses": {"202": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/TaskRefEnvelope"}}}}}
      }
    },
    "/vms/{id}": {
      "get": {"responses": {"200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/VMEnvelope"}}}}}},
      "delete": {"responses": {"202": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/TaskRefEnvelope"}}}}}}
    },
    "/vms/{id}/ha": {
      "put": {"requestBody": {"content": {"application/json": {"schema": {"oneOf": [{"type": "object"}, {"$ref": "#/components/schemas/setHA"}]}}}}}
    },
    "/odd": {
      "put": {"requestBody": {"content": {"application/json": {"schema": {"oneOf": [{"$ref": "#/components/schemas/setHA"}, {"$ref": "#/components/schemas/createVM"}]}}}}}
    }
  },
  "components": {"schemas": {
    "createVM": {
      "type": "object", "required": ["name"],
      "properties": {
        "name": {"type": "string", "description": "The VM's name."},
        "vcpus": {"type": "integer"},
        "disks": {"type": "array", "items": {"$ref": "#/components/schemas/Disk"}},
        "tags": {"type": "array", "items": {"type": "string"}}
      }
    },
    "Disk": {"type": "object", "properties": {"size_gb": {"type": "integer"}, "shared": {"type": ["boolean", "null"]}}},
    "VMEnvelope": {"type": "object", "properties": {"data": {"$ref": "#/components/schemas/VM"}}},
    "VM": {"type": "object", "properties": {"uuid": {"type": "string"}, "load": {"type": "number"}, "ha": {"$ref": "#/components/schemas/HA"}}},
    "HA": {"type": "object", "properties": {"protected": {"type": "boolean"}}},
    "TaskRefEnvelope": {"type": "object", "properties": {"data": {"$ref": "#/components/schemas/TaskRef"}}},
    "TaskRef": {"type": "object", "properties": {"task_id": {"type": "string"}}},
    "setHA": {"type": "object", "properties": {"restart_priority": {"type": "string"}}}
  }}
}`

func parse(t *testing.T) *Spec {
	t.Helper()
	s, err := Parse([]byte(doc))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return s
}

func TestRequestResolvesTheBodySchema(t *testing.T) {
	got, err := parse(t).Request("POST", "/vms")
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	if got.Type != "object" || !reflect.DeepEqual(got.Required, []string{"name"}) {
		t.Fatalf("schema = %+v", got)
	}
	if n := got.Properties["name"]; n.Type != "string" || n.Description != "The VM's name." {
		t.Fatalf("name = %+v", n)
	}
	disks := got.Properties["disks"]
	if disks.Type != "array" || disks.Items.Type != "object" || disks.Items.Properties["size_gb"].Type != "integer" {
		t.Fatalf("disks = %+v", disks)
	}
	if shared := disks.Items.Properties["shared"]; shared.Type != "boolean" {
		t.Fatalf("a nullable boolean is a boolean, got %+v", shared)
	}
	if tags := got.Properties["tags"]; tags.Items.Type != "string" {
		t.Fatalf("tags = %+v", tags)
	}
}

func TestRequestTakesTheOneSchemaOfAOneOfBesideABareObject(t *testing.T) {
	got, err := parse(t).Request("PUT", "/vms/{id}/ha")
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	if got.Properties["restart_priority"].Type != "string" {
		t.Fatalf("schema = %+v", got)
	}
}

func TestRequestRefusesAOneOfOfTwoSchemas(t *testing.T) {
	_, err := parse(t).Request("PUT", "/odd")
	if err == nil || err.Error() != "PUT /odd: request body: a oneOf of 2 schemas" {
		t.Fatalf("err = %v", err)
	}
}

func TestRequestNamesAMissingOperation(t *testing.T) {
	_, err := parse(t).Request("PATCH", "/vms/{id}")
	if !errors.Is(err, ErrNoOperation) || err.Error() != "PATCH /vms/{id}: no such operation" {
		t.Fatalf("err = %v", err)
	}
	if _, err := parse(t).Request("GET", "/nowhere"); !errors.Is(err, ErrNoOperation) {
		t.Fatalf("err = %v", err)
	}
}

func TestRequestRefusesAnOperationWithoutABody(t *testing.T) {
	_, err := parse(t).Request("GET", "/vms/{id}")
	if err == nil || err.Error() != "GET /vms/{id}: no JSON request body" {
		t.Fatalf("err = %v", err)
	}
}

func TestDataUnwrapsTheEnvelope(t *testing.T) {
	got, err := parse(t).Data("GET", "/vms/{id}", "200")
	if err != nil {
		t.Fatalf("Data: %v", err)
	}
	if got.Properties["uuid"].Type != "string" || got.Properties["load"].Type != "number" ||
		got.Properties["ha"].Properties["protected"].Type != "boolean" {
		t.Fatalf("schema = %+v", got)
	}
}

func TestDataNamesAMissingResponse(t *testing.T) {
	_, err := parse(t).Data("GET", "/vms/{id}", "202")
	if err == nil || err.Error() != "GET /vms/{id}: no JSON 202 response" {
		t.Fatalf("err = %v", err)
	}
	if _, err := parse(t).Data("PUT", "/nowhere", "200"); !errors.Is(err, ErrNoOperation) {
		t.Fatalf("err = %v", err)
	}
}

func TestDataRefusesAResponseWithoutData(t *testing.T) {
	s, err := Parse([]byte(`{"paths": {"/x": {"get": {"responses": {"200": {"content": {"application/json": {"schema": {"type": "object"}}}}}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Data("GET", "/x", "200"); err == nil || err.Error() != "GET /x: the 200 response has no data" {
		t.Fatalf("err = %v", err)
	}
}

func TestParseRefusesWhatIsNotJSON(t *testing.T) {
	var syntax *json.SyntaxError
	if _, err := Parse([]byte("{x")); !errors.As(err, &syntax) {
		t.Fatalf("err = %v, want the *json.SyntaxError", err)
	}
}

func TestANullableTypeIsTheOtherType(t *testing.T) {
	s, err := Parse([]byte(`{"paths": {"/x": {"post": {"requestBody": {"content": {"application/json": {"schema": {
		"type": "object", "properties": {"a": {"type": ["null", "integer"]}}}}}}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Request("POST", "/x")
	if err != nil || got.Properties["a"].Type != "integer" {
		t.Fatalf("a = %+v, %v", got.Properties["a"], err)
	}
}

func TestAnUnknownReferenceInAResponseIsAnError(t *testing.T) {
	s, err := Parse([]byte(`{"paths": {"/x": {"get": {"responses": {"200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Gone"}}}}}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.Data("GET", "/x", "200")
	if !errors.Is(err, ErrUnknownSchema) || err.Error() != "GET /x: 200 response: unknown schema #/components/schemas/Gone" {
		t.Fatalf("err = %v", err)
	}
}

func TestAnUnknownReferenceIsAnError(t *testing.T) {
	s, err := Parse([]byte(`{"paths": {"/x": {"post": {"requestBody": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Gone"}}}}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Request("POST", "/x"); !errors.Is(err, ErrUnknownSchema) || err.Error() != "POST /x: request body: unknown schema #/components/schemas/Gone" {
		t.Fatalf("err = %v", err)
	}
}

func TestAnUnknownReferenceDeeperDownIsAnError(t *testing.T) {
	s, err := Parse([]byte(`{"paths": {"/x": {"post": {"requestBody": {"content": {"application/json": {"schema": {
		"type": "object", "properties": {"a": {"type": "array", "items": {"$ref": "#/components/schemas/Gone"}}}}}}}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Request("POST", "/x"); !errors.Is(err, ErrUnknownSchema) || err.Error() != "POST /x: request body: a: unknown schema #/components/schemas/Gone" {
		t.Fatalf("err = %v", err)
	}
}

// The committed spec is what the provider is built from, so every schema it
// holds must resolve.
func TestTheCommittedSpecParses(t *testing.T) {
	b, err := os.ReadFile("../../spec/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := Parse(b)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if _, err := s.Data("GET", "/vms/{id}", "200"); err != nil {
		t.Fatal(err)
	}
}

func TestAFieldMarkedDeprecatedIsDeprecated(t *testing.T) {
	s, err := Parse([]byte(`{"paths": {"/x": {"post": {"requestBody": {"content": {"application/json": {"schema": {
		"type": "object", "properties": {
			"old": {"type": "string", "deprecated": true},
			"ref": {"$ref": "#/components/schemas/Thing", "deprecated": true},
			"inner": {"$ref": "#/components/schemas/Thing"},
			"new": {"type": "string"}}}}}}}}},
		"components": {"schemas": {"Thing": {"type": "object", "properties": {"gone": {"type": "integer", "deprecated": true}}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Request("POST", "/x")
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	p := got.Properties
	if !p["old"].Deprecated || !p["ref"].Deprecated || p["new"].Deprecated || p["inner"].Deprecated || got.Deprecated {
		t.Fatalf("old %v, ref %v, new %v, inner %v, body %v", p["old"].Deprecated, p["ref"].Deprecated, p["new"].Deprecated, p["inner"].Deprecated, got.Deprecated)
	}
	if !p["inner"].Properties["gone"].Deprecated {
		t.Fatal("a deprecated field of a referenced schema is not deprecated")
	}
}

func TestAnOperationMarkedDeprecatedIsDeprecated(t *testing.T) {
	s, err := Parse([]byte(`{"paths": {"/x": {"get": {"deprecated": true}, "post": {}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if !s.Deprecated("GET", "/x") || s.Deprecated("POST", "/x") || s.Deprecated("DELETE", "/x") {
		t.Fatalf("GET %v, POST %v, DELETE %v", s.Deprecated("GET", "/x"), s.Deprecated("POST", "/x"), s.Deprecated("DELETE", "/x"))
	}
}
