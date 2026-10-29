// Package model derives a resource's attributes from the API spec, merging the
// fields its create and update requests carry with the fields its read returns,
// and converts between those attributes and the API's JSON.
package model

import (
	"maps"
	"slices"
	"sort"

	"github.com/metallosystems/terraform-provider-uru/internal/apispec"
)

// Source is a request body. Renames maps a request field to the attribute it
// sets, where the two names differ.
type Source struct {
	Schema  *apispec.Schema
	Renames map[string]string
}

// Resource is what the spec says about one kind of resource. ID is the read's
// field holding its id, which becomes the id attribute. ReadRenames maps a
// read field to the attribute it fills, where the two names differ.
type Resource struct {
	ID          string
	Create      Source
	Updates     []Source
	Read        *apispec.Schema
	ReadRenames map[string]string
	Sensitive   map[string]bool
}

// Attr is one attribute. Type is string, integer, number, boolean, list or
// object. Write is set when a request carries it, Read when the read returns
// it (as ReadName), and Replace when only the create carries it.
type Attr struct {
	Name        string
	Type        string
	Description string
	ReadName    string
	Elem        *Attr
	Attrs       []*Attr
	Required    bool
	Write       bool
	Read        bool
	Replace     bool
	Sensitive   bool
}

// Field is a request field and the attribute it is filled from.
type Field struct {
	Field    string
	Attr     *Attr
	Required bool
}

type sides struct {
	write, read *apispec.Schema
	required    bool
	inCreate    bool
	updated     bool
	readName    string
}

// fieldSides gathers, per attribute, how each request writes it and how the
// read returns it.
type fieldSides map[string]*sides

func (all fieldSides) at(name string) *sides {
	if all[name] == nil {
		all[name] = &sides{readName: name}
	}
	return all[name]
}

func (all fieldSides) addCreate(c Source) {
	for field, s := range props(c.Schema) {
		e := all.at(rename(c.Renames, field))
		e.write, e.inCreate, e.required = s, true, slices.Contains(c.Schema.Required, field)
	}
}

func (all fieldSides) addUpdate(u Source) {
	for field, s := range props(u.Schema) {
		e := all.at(rename(u.Renames, field))
		e.updated = true
		if e.write == nil {
			e.write = s
		}
	}
}

func (all fieldSides) addRead(r Resource) {
	renames := map[string]string{r.ID: "id"}
	maps.Copy(renames, r.ReadRenames)
	for field, s := range props(r.Read) {
		e := all.at(rename(renames, field))
		e.read, e.readName = s, field
	}
}

// Build returns the resource's attributes, as the children of an object.
func Build(r Resource) *Attr {
	all := fieldSides{}
	all.addCreate(r.Create)
	for _, u := range r.Updates {
		all.addUpdate(u)
	}
	all.addRead(r)
	root := &Attr{Type: "object"}
	for name, e := range all {
		if a := merge(name, e.write, e.read, e.required, r.Sensitive); a != nil {
			a.ReadName, a.Replace = e.readName, e.inCreate && !e.updated
			root.Attrs = append(root.Attrs, a)
		}
	}
	sortAttrs(root.Attrs)
	return root
}

// Writable is the fields a request sends, each with the attribute it is
// filled from. A field whose attribute the provider leaves out is skipped.
func (a *Attr) Writable(s Source) []Field {
	var out []Field
	for field := range props(s.Schema) {
		if c := a.Child(rename(s.Renames, field)); c != nil {
			out = append(out, Field{Field: field, Attr: c, Required: slices.Contains(s.Schema.Required, field)})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Field < out[j].Field })
	return out
}

// Child is the attribute of an object named name, nil if it has none.
func (a *Attr) Child(name string) *Attr {
	for _, c := range a.Attrs {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func props(s *apispec.Schema) map[string]*apispec.Schema {
	if s == nil {
		return nil
	}
	return s.Properties
}

func rename(renames map[string]string, field string) string {
	if to, ok := renames[field]; ok {
		return to
	}
	return field
}

// merge is the attribute for a field written as w and read as r, either nil,
// or nil itself when the spec gives the field no shape the provider can hold.
func merge(name string, w, r *apispec.Schema, required bool, sensitive map[string]bool) *Attr {
	either := w
	if either == nil {
		either = r
	}
	if either == nil {
		return nil
	}
	a := &Attr{
		Name: name, Type: either.Type, Description: description(w, r), ReadName: name,
		Required: required, Write: w != nil, Read: r != nil, Sensitive: sensitive[name],
	}
	switch either.Type {
	case "string", "integer", "number", "boolean":
		return a
	case "array":
		a.Type = "list"
		a.Elem = merge("", items(w), items(r), false, sensitive)
		return orNil(a, a.Elem != nil)
	case "object":
		a.Attrs = mergeObject(w, r, sensitive)
		return orNil(a, len(a.Attrs) > 0)
	}
	return nil
}

func mergeObject(w, r *apispec.Schema, sensitive map[string]bool) []*Attr {
	var out []*Attr
	for name := range union(props(w), props(r)) {
		var required bool
		if w != nil {
			required = slices.Contains(w.Required, name)
		}
		if c := merge(name, props(w)[name], props(r)[name], required, sensitive); c != nil {
			out = append(out, c)
		}
	}
	sortAttrs(out)
	return out
}

func items(s *apispec.Schema) *apispec.Schema {
	if s == nil || s.Items == nil || s.Items.Type == "" {
		return nil
	}
	return s.Items
}

func orNil(a *Attr, ok bool) *Attr {
	if !ok {
		return nil
	}
	return a
}

func description(w, r *apispec.Schema) string {
	if w != nil && w.Description != "" {
		return w.Description
	}
	if r != nil {
		return r.Description
	}
	return ""
}

func union(a, b map[string]*apispec.Schema) map[string]bool {
	out := map[string]bool{}
	for k := range a {
		out[k] = true
	}
	for k := range b {
		out[k] = true
	}
	return out
}

func sortAttrs(attrs []*Attr) {
	sort.Slice(attrs, func(i, j int) bool { return attrs[i].Name < attrs[j].Name })
}

// Readable is a copy of the tree holding only the attributes the read returns.
func (a *Attr) Readable() *Attr {
	out := *a
	if a.Elem != nil {
		out.Elem = a.Elem.Readable()
	}
	out.Attrs = nil
	for _, c := range a.Attrs {
		if c.Read {
			out.Attrs = append(out.Attrs, c.Readable())
		}
	}
	return &out
}
