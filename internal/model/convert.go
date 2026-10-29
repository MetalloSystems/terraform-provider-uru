package model

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// Decode reads JSON keeping numbers as json.Number, so an integer past 2^53
// keeps its last digits.
func Decode(data json.RawMessage) (any, error) {
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	var v any
	err := d.Decode(&v)
	return v, err
}

// Type is the attribute's Terraform type.
func (a *Attr) TFType() tftypes.Type {
	switch a.Type {
	case "string":
		return tftypes.String
	case "boolean":
		return tftypes.Bool
	case "list":
		return tftypes.List{ElementType: a.Elem.TFType()}
	case "object":
		types := map[string]tftypes.Type{}
		for _, c := range a.Attrs {
			types[c.Name] = c.TFType()
		}
		return tftypes.Object{AttributeTypes: types}
	}
	return tftypes.Number
}

// FromJSON is the value of v, as the read returned it. An attribute the read
// does not return keeps its value in prior, the plan or the state, since the
// API never tells it back.
func (a *Attr) FromJSON(v any, prior tftypes.Value) (tftypes.Value, error) {
	if v == nil {
		return a.null(prior), nil
	}
	out, err := a.fromJSON(v, prior)
	return tftypes.NewValue(a.TFType(), out), a.wrap(err)
}

// null is the value of a field the read left out. Uru leaves out an empty
// list, so a list prior holds empty stays empty rather than turning null.
func (a *Attr) null(prior tftypes.Value) tftypes.Value {
	if isEmptyList(prior) {
		return prior
	}
	return tftypes.NewValue(a.TFType(), nil)
}

// wrap names the attribute in err.
func (a *Attr) wrap(err error) error {
	if err != nil && a.Name != "" {
		return fmt.Errorf("%s: %w", a.Name, err)
	}
	return err
}

func (a *Attr) fromJSON(v any, prior tftypes.Value) (any, error) {
	switch a.Type {
	case "string":
		return want[string](v, "a string")
	case "boolean":
		return want[bool](v, "a boolean")
	case "list":
		return a.listFromJSON(v, prior)
	case "object":
		return a.objectFromJSON(v, prior)
	}
	return numberFromJSON(v)
}

func numberFromJSON(v any) (any, error) {
	num, err := want[json.Number](v, "a number")
	if err != nil {
		return nil, err
	}
	f, ok := new(big.Float).SetString(string(num))
	if !ok {
		return nil, fmt.Errorf("%s is not a number", num)
	}
	return f, nil
}

func want[T any](v any, what string) (T, error) {
	t, ok := v.(T)
	if !ok {
		return t, fmt.Errorf("want %s, got %T", what, v)
	}
	return t, nil
}

func (a *Attr) listFromJSON(v any, prior tftypes.Value) (any, error) {
	items, err := want[[]any](v, "a list")
	if err != nil {
		return nil, err
	}
	priors := a.pairer(elems(prior))
	out := make([]tftypes.Value, len(items))
	for i, item := range items {
		if out[i], err = a.Elem.FromJSON(item, priors.take(i, a.jsonKey(item))); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// pairer hands out the prior element each element is paired with: the first
// one not yet taken with the same key in a keyed list, else the one at the
// same index. No match is the zero Value, which reads as null.
type pairer struct {
	keyed bool
	keys  []string
	vals  []tftypes.Value
	taken []bool
}

func (a *Attr) pairer(priors []tftypes.Value) *pairer {
	p := &pairer{keyed: a.Key != "", vals: priors, taken: make([]bool, len(priors))}
	for _, v := range priors {
		p.keys = append(p.keys, a.valueKey(v))
	}
	return p
}

func (p *pairer) take(i int, key string) tftypes.Value {
	if !p.keyed {
		return p.at(i)
	}
	return p.byKey(key)
}

func (p *pairer) at(i int) tftypes.Value {
	if i < len(p.vals) {
		return p.vals[i]
	}
	return tftypes.Value{}
}

func (p *pairer) byKey(key string) tftypes.Value {
	for j, k := range p.keys {
		if !p.taken[j] && key != "" && k == key {
			p.taken[j] = true
			return p.vals[j]
		}
	}
	return tftypes.Value{}
}

func (a *Attr) jsonKey(item any) string {
	if a.Key == "" {
		return ""
	}
	m, _ := item.(map[string]any)
	k, _ := m[a.Elem.Child(a.Key).ReadName].(string)
	return k
}

func (a *Attr) valueKey(v tftypes.Value) string {
	var k string
	_ = Get(v, a.Key).As(&k)
	return k
}

// Fill is plan with what it does not know yet taken from cur: an unknown
// value whole, and in a keyed list each element's unknown fields from the
// element of cur with the same key. An element with no match keeps its
// unknowns, which a request then leaves out.
func (a *Attr) Fill(plan, cur tftypes.Value) tftypes.Value {
	if !plan.IsKnown() {
		return cur
	}
	if a.Key == "" || plan.IsNull() {
		return plan
	}
	curs := a.pairer(elems(cur))
	var out []tftypes.Value
	for i, p := range elems(plan) {
		out = append(out, fillFields(p, curs.take(i, a.valueKey(p))))
	}
	return tftypes.NewValue(plan.Type(), out)
}

func fillFields(plan, cur tftypes.Value) tftypes.Value {
	have := fields(cur)
	out := map[string]tftypes.Value{}
	for k, v := range fields(plan) {
		if c, ok := have[k]; ok && !v.IsKnown() {
			v = c
		}
		out[k] = v
	}
	return tftypes.NewValue(plan.Type(), out)
}

func (a *Attr) objectFromJSON(v any, prior tftypes.Value) (any, error) {
	m, err := want[map[string]any](v, "an object")
	if err != nil {
		return nil, err
	}
	priors := fields(prior)
	out := map[string]tftypes.Value{}
	for _, c := range a.Attrs {
		if !c.Read {
			out[c.Name] = known(priors[c.Name], c.TFType())
			continue
		}
		if out[c.Name], err = c.FromJSON(m[c.ReadName], priors[c.Name]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Get is the attribute name of an object value, or no value at all when the
// object is null or unknown.
func Get(v tftypes.Value, name string) tftypes.Value {
	return fields(v)[name]
}

func isEmptyList(v tftypes.Value) bool {
	return !v.IsNull() && v.IsKnown() && v.Type().Is(tftypes.List{}) && len(elems(v)) == 0
}

// known is v, or a null of type t when v is missing or unknown.
func known(v tftypes.Value, t tftypes.Type) tftypes.Value {
	if v.Type() == nil || !v.IsKnown() {
		return tftypes.NewValue(t, nil)
	}
	return v
}

// elems is a list's elements, none when it is unknown or not a list.
func elems(v tftypes.Value) []tftypes.Value {
	var out []tftypes.Value
	_ = v.As(&out)
	return out
}

// fields is an object's attributes, none when it is unknown or not an object.
func fields(v tftypes.Value) map[string]tftypes.Value {
	var out map[string]tftypes.Value
	_ = v.As(&out)
	return out
}

// ToJSON is v as a request carries it: for an object only the attributes a
// request writes, and nothing for a value that is null or not yet known.
func (a *Attr) ToJSON(v tftypes.Value) (any, bool, error) {
	if !v.IsKnown() || v.IsNull() {
		return nil, false, nil
	}
	out, err := a.toJSON(v)
	if err != nil {
		return nil, false, a.wrap(err)
	}
	return out, true, nil
}

func (a *Attr) toJSON(v tftypes.Value) (any, error) {
	switch a.Type {
	case "string":
		var s string
		err := v.As(&s)
		return s, err
	case "boolean":
		var b bool
		err := v.As(&b)
		return b, err
	case "list":
		return a.listToJSON(v)
	case "object":
		return a.objectToJSON(v)
	}
	return numberToJSON(v, a.Type == "integer")
}

func numberToJSON(v tftypes.Value, integer bool) (any, error) {
	var f big.Float
	if err := v.As(&f); err != nil {
		return nil, err
	}
	if integer {
		i, _ := f.Int64()
		return i, nil
	}
	x, _ := f.Float64()
	return x, nil
}

func (a *Attr) listToJSON(v tftypes.Value) (any, error) {
	var items []tftypes.Value
	if err := v.As(&items); err != nil {
		return nil, err
	}
	out := make([]any, len(items))
	for i, item := range items {
		x, _, err := a.Elem.ToJSON(item)
		if err != nil {
			return nil, err
		}
		out[i] = x
	}
	return out, nil
}

func (a *Attr) objectToJSON(v tftypes.Value) (any, error) {
	var m map[string]tftypes.Value
	if err := v.As(&m); err != nil {
		return nil, err
	}
	out := map[string]any{}
	for _, c := range a.Attrs {
		if !c.Write {
			continue
		}
		x, ok, err := c.ToJSON(m[c.Name])
		if err != nil {
			return nil, err
		}
		if ok {
			out[c.Name] = x
		}
	}
	return out, nil
}

// Differs reports whether plan asks for something cur does not have. A value
// the plan does not know yet, such as a computed one, matches anything.
func Differs(plan, cur tftypes.Value) bool {
	switch {
	case !plan.IsKnown():
		return false
	case plan.IsNull() || cur.IsNull() || !cur.IsKnown():
		return !plan.Equal(cur)
	}
	return knownDiffers(plan, cur)
}

func knownDiffers(plan, cur tftypes.Value) bool {
	switch {
	case plan.Type().Is(tftypes.List{}):
		return listDiffers(elems(plan), elems(cur))
	case plan.Type().Is(tftypes.Object{}):
		return fieldsDiffer(fields(plan), fields(cur))
	}
	return !plan.Equal(cur)
}

func fieldsDiffer(plan, cur map[string]tftypes.Value) bool {
	for k, p := range plan {
		if Differs(p, cur[k]) {
			return true
		}
	}
	return false
}

func listDiffers(plan, cur []tftypes.Value) bool {
	if len(plan) != len(cur) {
		return true
	}
	for i := range plan {
		if Differs(plan[i], cur[i]) {
			return true
		}
	}
	return false
}
