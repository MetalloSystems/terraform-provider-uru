// Package apispec reads the request and response schemas of the operations in
// Uru's OpenAPI 3.1 spec, with every $ref resolved.
package apispec

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrNoOperation is a method and path the spec does not describe.
	ErrNoOperation = errors.New("no such operation")
	// ErrUnknownSchema is a $ref to a schema the spec does not hold.
	ErrUnknownSchema = errors.New("unknown schema")
)

// Schema is a JSON schema with its references resolved. Type is one of
// string, integer, number, boolean, array and object, or empty when the spec
// gives none.
type Schema struct {
	Type        string
	Description string
	Properties  map[string]*Schema
	Required    []string
	Items       *Schema
	Deprecated  bool
}

// Spec is a parsed spec.
type Spec struct {
	Paths      map[string]map[string]operation `json:"paths"`
	Components struct {
		Schemas map[string]*raw `json:"schemas"`
	} `json:"components"`
}

type operation struct {
	RequestBody *content            `json:"requestBody"`
	Responses   map[string]*content `json:"responses"`
	Deprecated  bool                `json:"deprecated"`
}

type content struct {
	Content map[string]struct {
		Schema *raw `json:"schema"`
	} `json:"content"`
}

func (c *content) json() *raw {
	if c == nil {
		return nil
	}
	return c.Content["application/json"].Schema
}

type raw struct {
	Ref         string          `json:"$ref"`
	Type        json.RawMessage `json:"type"`
	Description string          `json:"description"`
	Properties  map[string]*raw `json:"properties"`
	Required    []string        `json:"required"`
	Items       *raw            `json:"items"`
	OneOf       []*raw          `json:"oneOf"`
	Deprecated  bool            `json:"deprecated"`
}

// Parse reads a spec.
func Parse(doc []byte) (*Spec, error) {
	var s Spec
	if err := json.Unmarshal(doc, &s); err != nil {
		return nil, fmt.Errorf("parse the API spec: %w", err)
	}
	return &s, nil
}

// Request is the JSON request body of an operation, such as POST /vms.
func (s *Spec) Request(method, path string) (*Schema, error) {
	op, err := s.operation(method, path)
	if err != nil {
		return nil, err
	}
	body := op.RequestBody.json()
	if body == nil {
		return nil, fmt.Errorf("%s %s: no JSON request body", method, path)
	}
	schema, err := s.resolve(body)
	if err != nil {
		return nil, fmt.Errorf("%s %s: request body: %w", method, path, err)
	}
	return schema, nil
}

// Data is the data of the {data, error} envelope an operation answers with
// the given status.
func (s *Spec) Data(method, path, status string) (*Schema, error) {
	op, err := s.operation(method, path)
	if err != nil {
		return nil, err
	}
	body := op.Responses[status].json()
	if body == nil {
		return nil, fmt.Errorf("%s %s: no JSON %s response", method, path, status)
	}
	envelope, err := s.resolve(body)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %s response: %w", method, path, status, err)
	}
	data := envelope.Properties["data"]
	if data == nil {
		return nil, fmt.Errorf("%s %s: the %s response has no data", method, path, status)
	}
	return data, nil
}

// Deprecated reports whether the spec marks an operation deprecated. An
// operation it does not describe is not.
func (s *Spec) Deprecated(method, path string) bool {
	op, _ := s.operation(method, path)
	return op.Deprecated
}

func (s *Spec) operation(method, path string) (operation, error) {
	op, ok := s.Paths[path][strings.ToLower(method)]
	if !ok {
		return operation{}, fmt.Errorf("%s %s: %w", method, path, ErrNoOperation)
	}
	return op, nil
}

// resolve takes deprecated from the field itself, beside its $ref, so a
// deprecated field does not deprecate every other use of the schema it names.
func (s *Spec) resolve(field *raw) (*Schema, error) {
	r, err := s.deref(field)
	if err != nil {
		return nil, err
	}
	out := &Schema{Type: typeOf(r.Type), Description: r.Description, Required: r.Required, Deprecated: field.Deprecated}
	if r.Items != nil {
		if out.Items, err = s.resolve(r.Items); err != nil {
			return nil, err
		}
	}
	out.Properties, err = s.resolveProperties(r.Properties)
	return out, err
}

func (s *Spec) resolveProperties(props map[string]*raw) (map[string]*Schema, error) {
	out := map[string]*Schema{}
	for name, p := range props {
		r, err := s.resolve(p)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		out[name] = r
	}
	return out, nil
}

// deref follows $refs, and takes the one schema of a oneOf whose other
// members are bare objects, which is how the spec's generator writes some
// request bodies.
func (s *Spec) deref(r *raw) (*raw, error) {
	r, err := oneOf(r)
	if err != nil {
		return nil, err
	}
	if r.Ref == "" {
		return r, nil
	}
	target := s.Components.Schemas[strings.TrimPrefix(r.Ref, "#/components/schemas/")]
	if target == nil {
		return nil, fmt.Errorf("%w %s", ErrUnknownSchema, r.Ref)
	}
	return s.deref(target)
}

func oneOf(r *raw) (*raw, error) {
	if len(r.OneOf) == 0 {
		return r, nil
	}
	var refs []*raw
	for _, o := range r.OneOf {
		if o.Ref != "" {
			refs = append(refs, o)
		}
	}
	if len(refs) != 1 {
		return nil, fmt.Errorf("a oneOf of %d schemas", len(refs))
	}
	return refs[0], nil
}

// typeOf is a schema's type, the one that is not null in a list such as
// ["string", "null"].
func typeOf(t json.RawMessage) string {
	var one string
	if json.Unmarshal(t, &one) == nil {
		return one
	}
	var many []string
	_ = json.Unmarshal(t, &many)
	for _, m := range many {
		if m != "null" {
			return m
		}
	}
	return ""
}
