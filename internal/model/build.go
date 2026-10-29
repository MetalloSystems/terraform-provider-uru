// Package model derives a resource's attributes from the API spec, merging the
// fields its create and update requests carry with the fields its read returns,
// and converts between those attributes and the API's JSON.
package model

import (
	"maps"
	"slices"
	"strings"

	"github.com/metallosystems/terraform-provider-uru/internal/apispec"
)

// Source is a request body. Renames maps a request field to the attribute it
// sets, where the two names differ. Deprecated is set when the spec
// deprecates the request itself.
type Source struct {
	Schema     *apispec.Schema
	Renames    map[string]string
	Deprecated bool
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
	// ListKeys names, per list of objects, the field its elements are paired
	// by between a plan and what Uru holds, rather than by their index.
	ListKeys map[string]string
	// Required names, as list.field, nested fields a configuration must set.
	Required []string
}

// Attr is one attribute. Type is string, integer, number, boolean, list or
// object. Write is set when a request carries it, Read when the read returns
// it (as ReadName), and Replace when only the create carries it.
type Attr struct {
	Name string
	Type string
	// Key is, for a list of objects, the field its elements are paired by.
	Key string
	// Skipped lists, on the root, the fields the spec gives no shape the
	// provider can hold, which are left out.
	Skipped     []string
	Description string
	ReadName    string
	Elem        *Attr
	Attrs       []*Attr
	Required    bool
	Write       bool
	Read        bool
	Replace     bool
	Sensitive   bool
	// Deprecated is set when the spec marks the field deprecated in the read
	// or in any request that writes it, or when every request that writes it
	// is deprecated.
	Deprecated bool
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
	deprecated  bool
	// live is set when a request the spec does not deprecate writes it.
	live     bool
	readName string
}

func (e *sides) isDeprecated() bool {
	return e.deprecated || (e.write != nil && !e.live)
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
		e.write, e.inCreate, e.required, e.deprecated = s, true, slices.Contains(c.Schema.Required, field), s.Deprecated
		e.live = !c.Deprecated
	}
}

func (all fieldSides) addUpdate(u Source) {
	for field, s := range props(u.Schema) {
		e := all.at(rename(u.Renames, field))
		e.updated = true
		e.deprecated = e.deprecated || s.Deprecated
		e.live = e.live || !u.Deprecated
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
		e.deprecated = e.deprecated || s.Deprecated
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
	m := &merger{sensitive: r.Sensitive}
	root := &Attr{Type: "object"}
	for name, e := range all {
		if a := m.merge(name, name, e.write, e.read); a != nil {
			a.ReadName, a.Required, a.Replace = e.readName, e.required, e.inCreate && !e.updated
			a.Deprecated = e.isDeprecated()
			root.Attrs = append(root.Attrs, a)
		}
	}
	slices.Sort(m.skipped)
	root.Skipped = m.skipped
	root.applyKeys(r.ListKeys)
	root.applyNestedDeprecations(r.Updates)
	root.applyRequired(r.Required)
	return root
}

func (a *Attr) applyKeys(keys map[string]string) {
	for name, key := range keys {
		if c := a.Child(name); c != nil {
			c.Key = key
		}
	}
}

// applyNestedDeprecations marks the nested fields each update deprecates,
// since merge took a field's nested shape from its first writer only.
func (a *Attr) applyNestedDeprecations(updates []Source) {
	for _, u := range updates {
		for field, s := range props(u.Schema) {
			if c := a.Child(rename(u.Renames, field)); c != nil {
				c.markDeprecated(s)
			}
		}
	}
}

func (a *Attr) markDeprecated(s *apispec.Schema) {
	if a.Elem != nil {
		a.Elem.markDeprecated(items(s))
		return
	}
	for name, p := range props(s) {
		if c := a.Child(name); c != nil {
			c.Deprecated = c.Deprecated || p.Deprecated
			c.markDeprecated(p)
		}
	}
}

func (a *Attr) applyRequired(paths []string) {
	for _, p := range paths {
		list, field, _ := strings.Cut(p, ".")
		if c := a.Child(list); c != nil && c.Elem != nil && c.Elem.Child(field) != nil {
			c.Elem.Child(field).Required = true
		}
	}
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

// merger builds attributes, recording at path each field the spec gives no
// shape the provider can hold.
type merger struct {
	sensitive map[string]bool
	skipped   []string
}

// merge is the attribute for a field written as w and read as r, either nil,
// or nil when the field has no shape the provider can hold.
func (m *merger) merge(path, name string, w, r *apispec.Schema) *Attr {
	either := w
	if either == nil {
		either = r
	}
	if either == nil {
		// Only a list whose items have no schema gets here.
		m.skipped = append(m.skipped, path)
		return nil
	}
	a := &Attr{
		Name: name, Type: either.Type, Description: description(w, r), ReadName: name,
		Write: w != nil, Read: r != nil, Sensitive: m.sensitive[name], Deprecated: deprecatedIn(w, r),
	}
	switch either.Type {
	case "string", "integer", "number", "boolean":
		return a
	case "array":
		return m.list(path, a, w, r)
	case "object":
		return m.objectAttr(path, a, w, r)
	}
	m.skipped = append(m.skipped, path)
	return nil
}

func (m *merger) list(path string, a *Attr, w, r *apispec.Schema) *Attr {
	a.Type = "list"
	a.Elem = m.merge(path, "", items(w), items(r))
	return orNil(a, a.Elem != nil)
}

func (m *merger) objectAttr(path string, a *Attr, w, r *apispec.Schema) *Attr {
	a.Attrs = m.object(path, w, r)
	if len(union(props(w), props(r))) == 0 {
		m.skipped = append(m.skipped, path)
	}
	return orNil(a, len(a.Attrs) > 0)
}

func (m *merger) object(path string, w, r *apispec.Schema) []*Attr {
	var out []*Attr
	for name := range union(props(w), props(r)) {
		if c := m.merge(path+"."+name, name, props(w)[name], props(r)[name]); c != nil {
			c.Required = w != nil && slices.Contains(w.Required, name)
			out = append(out, c)
		}
	}
	return out
}

func deprecatedIn(schemas ...*apispec.Schema) bool {
	for _, s := range schemas {
		if s != nil && s.Deprecated {
			return true
		}
	}
	return false
}

func items(s *apispec.Schema) *apispec.Schema {
	if s == nil {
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

func union(a, b map[string]*apispec.Schema) map[string]*apispec.Schema {
	out := map[string]*apispec.Schema{}
	maps.Copy(out, a)
	maps.Copy(out, b)
	return out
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
