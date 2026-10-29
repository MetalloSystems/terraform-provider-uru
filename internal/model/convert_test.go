package model

import (
	"encoding/json"
	"errors"
	"math/big"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func diskType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"bus": tftypes.String, "format": tftypes.String, "id": tftypes.String, "size_gb": tftypes.Number,
	}}
}

func vmType() tftypes.Object {
	return tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"cluster_id": tftypes.String, "disks": tftypes.List{ElementType: diskType()}, "ha_priority": tftypes.String,
		"id": tftypes.String, "name": tftypes.String, "nested": tftypes.String, "secret": tftypes.String,
		"status": tftypes.String, "tags": tftypes.List{ElementType: tftypes.String}, "vcpus": tftypes.Number,
	}}
}

func s(v string) tftypes.Value             { return tftypes.NewValue(tftypes.String, v) }
func n(v int64) tftypes.Value              { return tftypes.NewValue(tftypes.Number, big.NewFloat(float64(v))) }
func nullOf(t tftypes.Type) tftypes.Value  { return tftypes.NewValue(t, nil) }
func unknown(t tftypes.Type) tftypes.Value { return tftypes.NewValue(t, tftypes.UnknownValue) }

func disk(id, bus, format string, size int64) tftypes.Value {
	v := map[string]tftypes.Value{"id": s(id), "bus": s(bus), "format": s(format), "size_gb": n(size)}
	for k, x := range map[string]string{"id": id, "bus": bus, "format": format} {
		if x == "" {
			v[k] = nullOf(tftypes.String)
		}
	}
	return tftypes.NewValue(diskType(), v)
}

func vmValue(over map[string]tftypes.Value) tftypes.Value {
	v := map[string]tftypes.Value{}
	for name, typ := range vmType().AttributeTypes {
		v[name] = nullOf(typ)
	}
	for k, x := range over {
		v[k] = x
	}
	return tftypes.NewValue(vmType(), v)
}

func decode(t *testing.T, doc string) any {
	t.Helper()
	v, err := Decode(json.RawMessage(doc))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	return v
}

func TestTypeIsTheTerraformType(t *testing.T) {
	if got := Build(vm()).TFType(); !got.Equal(vmType()) {
		t.Fatalf("type = %s, want %s", got, vmType())
	}
	if got := (&Attr{Type: "boolean"}).TFType(); !got.Equal(tftypes.Bool) {
		t.Fatalf("boolean = %s", got)
	}
}

func TestFromJSONFillsWhatTheReadReturns(t *testing.T) {
	root := Build(vm())
	prior := vmValue(map[string]tftypes.Value{
		"secret":     s("hunter2"),
		"cluster_id": s("c1"),
		"disks":      tftypes.NewValue(tftypes.List{ElementType: diskType()}, []tftypes.Value{disk("d1", "", "qcow2", 10)}),
	})
	got, err := root.FromJSON(decode(t, `{
		"uuid": "vm-1", "name": "web", "vcpus": 2, "nested_v": "on", "status": "running", "ha_priority": null,
		"disks": [{"id": "d1", "size_gb": 10, "bus": "virtio"}, {"id": "d2", "size_gb": 5, "bus": "sata"}],
		"tags": ["a", "b"], "ignored": true
	}`), prior)
	if err != nil {
		t.Fatalf("FromJSON: %v", err)
	}
	want := vmValue(map[string]tftypes.Value{
		"id": s("vm-1"), "name": s("web"), "vcpus": n(2), "nested": s("on"), "status": s("running"),
		"secret": s("hunter2"), "cluster_id": s("c1"),
		"disks": tftypes.NewValue(tftypes.List{ElementType: diskType()}, []tftypes.Value{disk("d1", "virtio", "qcow2", 10), disk("d2", "sata", "", 5)}),
		"tags":  tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{s("a"), s("b")}),
	})
	if !got.Equal(want) {
		t.Fatalf("FromJSON =\n%s\nwant\n%s", got, want)
	}
}

func TestFromJSONWithoutAPriorLeavesWriteOnlyAttributesNull(t *testing.T) {
	root := Build(vm())
	for _, prior := range []tftypes.Value{nullOf(vmType()), unknown(vmType()), vmValue(map[string]tftypes.Value{"secret": unknown(tftypes.String)})} {
		got, err := root.FromJSON(decode(t, `{"uuid": "vm-1", "disks": [{"id": "d1"}]}`), prior)
		if err != nil {
			t.Fatalf("FromJSON: %v", err)
		}
		var m map[string]tftypes.Value
		if err := got.As(&m); err != nil {
			t.Fatal(err)
		}
		if !m["secret"].IsNull() || !m["cluster_id"].IsNull() {
			t.Fatalf("secret %s, cluster_id %s, want null", m["secret"], m["cluster_id"])
		}
	}
}

func TestFromJSONReadsANumberThatIsNotWhole(t *testing.T) {
	a := &Attr{Type: "number", Read: true}
	got, err := a.FromJSON(decode(t, `1.5`), nullOf(tftypes.Number))
	if err != nil || !got.Equal(tftypes.NewValue(tftypes.Number, big.NewFloat(1.5))) {
		t.Fatalf("FromJSON = %s, %v", got, err)
	}
	b := &Attr{Type: "boolean", Read: true}
	if got, err := b.FromJSON(true, nullOf(tftypes.Bool)); err != nil || !got.Equal(tftypes.NewValue(tftypes.Bool, true)) {
		t.Fatalf("FromJSON = %s, %v", got, err)
	}
}

func TestFromJSONRefusesTheWrongShape(t *testing.T) {
	root := Build(vm())
	for doc, want := range map[string]string{
		`{"name": 3}`:                    "name: want a string, got json.Number",
		`{"vcpus": "two"}`:               "vcpus: want a number, got string",
		`{"disks": {}}`:                  "disks: want a list, got map[string]interface {}",
		`{"disks": [{"size_gb": true}]}`: "disks: size_gb: want a number, got bool",
		`[]`:                             "want an object, got []interface {}",
	} {
		_, err := root.FromJSON(decode(t, doc), nullOf(vmType()))
		if err == nil || err.Error() != want {
			t.Errorf("%s: err = %v, want %q", doc, err, want)
		}
	}
	if _, err := (&Attr{Name: "n", Type: "integer"}).FromJSON(json.Number("x"), nullOf(tftypes.Number)); err == nil || err.Error() != "n: x is not a number" {
		t.Errorf("err = %v", err)
	}
	b := &Attr{Name: "on", Type: "boolean"}
	if _, err := b.FromJSON("yes", nullOf(tftypes.Bool)); err == nil || err.Error() != "on: want a boolean, got string" {
		t.Errorf("err = %v", err)
	}
}

func TestToJSONSendsKnownWritableValues(t *testing.T) {
	root := Build(vm())
	plan := vmValue(map[string]tftypes.Value{
		"id": s("vm-1"), "name": s("web"), "vcpus": n(2), "status": unknown(tftypes.String),
		"disks": tftypes.NewValue(tftypes.List{ElementType: diskType()}, []tftypes.Value{
			disk("d1", "virtio", "qcow2", 10),
			tftypes.NewValue(diskType(), map[string]tftypes.Value{
				"id": unknown(tftypes.String), "bus": unknown(tftypes.String), "format": nullOf(tftypes.String), "size_gb": n(5),
			}),
		}),
	})
	got, ok, err := root.ToJSON(plan)
	if err != nil || !ok {
		t.Fatalf("ToJSON: %v %v", ok, err)
	}
	want := map[string]any{
		"name": "web", "vcpus": int64(2),
		"disks": []any{map[string]any{"id": "d1", "format": "qcow2", "size_gb": int64(10)}, map[string]any{"size_gb": int64(5)}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ToJSON = %#v\nwant %#v", got, want)
	}
}

func TestToJSONSendsScalars(t *testing.T) {
	for _, tc := range []struct {
		a    *Attr
		v    tftypes.Value
		want any
	}{
		{&Attr{Type: "number"}, tftypes.NewValue(tftypes.Number, big.NewFloat(1.5)), 1.5},
		{&Attr{Type: "boolean"}, tftypes.NewValue(tftypes.Bool, false), false},
		{&Attr{Type: "list", Elem: &Attr{Type: "string"}}, tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{}), []any{}},
	} {
		got, ok, err := tc.a.ToJSON(tc.v)
		if err != nil || !ok || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("ToJSON(%s) = %#v %v %v, want %#v", tc.v, got, ok, err, tc.want)
		}
	}
	if _, ok, _ := (&Attr{Type: "string"}).ToJSON(nullOf(tftypes.String)); ok {
		t.Error("a null value is not sent")
	}
}

func TestToJSONRefusesAValueOfAnotherType(t *testing.T) {
	_, _, err := (&Attr{Name: "x", Type: "string"}).ToJSON(n(1))
	if err == nil || !strings.HasPrefix(err.Error(), "x: ") {
		t.Fatalf("err = %v", err)
	}
	_, _, err = (&Attr{Name: "l", Type: "list", Elem: &Attr{Type: "string"}}).ToJSON(n(1))
	if err == nil || !strings.HasPrefix(err.Error(), "l: ") {
		t.Fatalf("err = %v", err)
	}
	_, _, err = Build(vm()).ToJSON(n(1))
	if err == nil {
		t.Fatal("an object needs an object value")
	}
}

func TestDiffersIgnoresWhatThePlanDoesNotKnow(t *testing.T) {
	cur := vmValue(map[string]tftypes.Value{"name": s("web"), "status": s("running"),
		"disks": tftypes.NewValue(tftypes.List{ElementType: diskType()}, []tftypes.Value{disk("d1", "virtio", "", 10)})})
	same := vmValue(map[string]tftypes.Value{"name": s("web"), "status": unknown(tftypes.String),
		"disks": tftypes.NewValue(tftypes.List{ElementType: diskType()}, []tftypes.Value{
			tftypes.NewValue(diskType(), map[string]tftypes.Value{"id": unknown(tftypes.String), "bus": s("virtio"), "format": nullOf(tftypes.String), "size_gb": n(10)}),
		})})
	if Differs(same, cur) {
		t.Fatal("a plan matching every known value does not differ")
	}
	for name, plan := range map[string]tftypes.Value{
		"a scalar":     vmValue(map[string]tftypes.Value{"name": s("db")}),
		"a list size":  vmValue(map[string]tftypes.Value{"disks": tftypes.NewValue(tftypes.List{ElementType: diskType()}, []tftypes.Value{})}),
		"a nested one": vmValue(map[string]tftypes.Value{"disks": tftypes.NewValue(tftypes.List{ElementType: diskType()}, []tftypes.Value{disk("d1", "virtio", "", 20)})}),
	} {
		if !Differs(plan, cur) {
			t.Errorf("%s: a changed value must differ", name)
		}
	}
	if !Differs(s("a"), nullOf(tftypes.String)) || Differs(nullOf(tftypes.String), nullOf(tftypes.String)) || Differs(unknown(tftypes.String), s("a")) {
		t.Error("null and unknown")
	}
}

func TestDecodeKeepsNumbersExact(t *testing.T) {
	v := decode(t, `{"build": 20261029120000}`)
	if v.(map[string]any)["build"] != json.Number("20261029120000") {
		t.Fatalf("decoded %#v", v)
	}
	if _, err := Decode(json.RawMessage(`{`)); err == nil {
		t.Fatal("want an error")
	}
}

func TestGetReadsOneAttribute(t *testing.T) {
	v := vmValue(map[string]tftypes.Value{"name": s("web")})
	if got := Get(v, "name"); !got.Equal(s("web")) {
		t.Fatalf("Get = %s", got)
	}
	if got := Get(nullOf(vmType()), "name"); got.Type() != nil {
		t.Fatalf("Get of a null object = %s, want no value", got)
	}
}

// Uru leaves an empty list out of its answer, so a list the plan holds empty
// stays empty rather than turning null.
func TestFromJSONKeepsAnEmptyListTheAPILeftOut(t *testing.T) {
	a := &Attr{Name: "dns", Type: "list", Read: true, Elem: &Attr{Type: "string"}}
	empty := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{})
	got, err := a.FromJSON(nil, empty)
	if err != nil || !got.Equal(empty) {
		t.Fatalf("FromJSON(null) with an empty prior = %s, %v", got, err)
	}
	for _, prior := range []tftypes.Value{
		nullOf(tftypes.List{ElementType: tftypes.String}),
		unknown(tftypes.List{ElementType: tftypes.String}),
		tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{s("a")}),
		{},
	} {
		if got, _ := a.FromJSON(nil, prior); !got.Equal(nullOf(tftypes.List{ElementType: tftypes.String})) {
			t.Errorf("FromJSON(null) with prior %s = %s, want null", prior, got)
		}
	}
}

func TestDiffersComparesListsByLengthThenElements(t *testing.T) {
	l := func(v ...tftypes.Value) tftypes.Value {
		return tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, v)
	}
	for name, tc := range map[string]struct {
		plan, cur tftypes.Value
		want      bool
	}{
		"same":            {l(s("a")), l(s("a")), false},
		"longer":          {l(s("a"), s("b")), l(s("a")), true},
		"emptied":         {l(), l(s("a")), true},
		"other element":   {l(s("b")), l(s("a")), true},
		"element unknown": {l(unknown(tftypes.String)), l(s("a")), false},
	} {
		if got := Differs(tc.plan, tc.cur); got != tc.want {
			t.Errorf("%s: Differs = %v, want %v", name, got, tc.want)
		}
	}
}

func TestToJSONNamesTheNestedValueItCannotSend(t *testing.T) {
	inner := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"n": tftypes.String}}
	obj := &Attr{Name: "o", Type: "object", Attrs: []*Attr{{Name: "n", Type: "integer", Write: true}}}
	_, _, err := obj.ToJSON(tftypes.NewValue(inner, map[string]tftypes.Value{"n": s("x")}))
	if err == nil || !strings.HasPrefix(err.Error(), "o: n: ") {
		t.Fatalf("object: err = %v", err)
	}
	lst := &Attr{Name: "l", Type: "list", Elem: &Attr{Type: "integer"}}
	_, _, err = lst.ToJSON(tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{s("x")}))
	if err == nil || !strings.HasPrefix(err.Error(), "l: ") {
		t.Fatalf("list: err = %v", err)
	}
}

func TestDiffersTellsANullListFromAnEmptyOne(t *testing.T) {
	typ := tftypes.List{ElementType: tftypes.String}
	empty := tftypes.NewValue(typ, []tftypes.Value{})
	if !Differs(nullOf(typ), empty) || !Differs(empty, nullOf(typ)) || !Differs(empty, unknown(typ)) {
		t.Fatal("null, empty and unknown lists differ")
	}
}

func TestToJSONSendsABoolean(t *testing.T) {
	b := &Attr{Name: "on", Type: "boolean"}
	if got, ok, err := b.ToJSON(tftypes.NewValue(tftypes.Bool, true)); got != true || !ok || err != nil {
		t.Fatalf("ToJSON(true) = %v %v %v", got, ok, err)
	}
	_, _, err := b.ToJSON(s("yes"))
	if err == nil || errors.Unwrap(err) == nil || !strings.HasPrefix(err.Error(), "on: ") {
		t.Fatalf("err = %v, want the cause wrapped and named", err)
	}
}

func TestFromJSONClearsAFieldTheReadReturnsNull(t *testing.T) {
	a := &Attr{Name: "folder_id", Type: "string", Read: true}
	got, err := a.FromJSON(nil, s("f-1"))
	if err != nil || !got.Equal(nullOf(tftypes.String)) {
		t.Fatalf("FromJSON(null) with prior f-1 = %s, %v, want null", got, err)
	}
}
