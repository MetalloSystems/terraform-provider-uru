package model

import (
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/metallosystems/terraform-provider-uru/internal/apispec"
)

// keyed is vm() with its disks paired by serial, which every disk must have.
func keyed() *Attr {
	disk := object(map[string]*apispec.Schema{"serial": str(""), "id": str(""), "size_gb": integer(), "format": str("")})
	return Build(Resource{
		Create: Source{Schema: object(map[string]*apispec.Schema{"disks": list(disk)})},
		Read: object(map[string]*apispec.Schema{
			"disks": list(object(map[string]*apispec.Schema{"serial": str(""), "id": str(""), "size_gb": integer()})),
		}),
		ListKeys: map[string]string{"disks": "serial"},
		Required: []string{"disks.serial"},
	})
}

func keyedDisk(serial, id, format string, size int64) tftypes.Value {
	typ := keyed().Child("disks").Elem.TFType()
	v := map[string]tftypes.Value{"serial": s(serial), "id": s(id), "format": s(format), "size_gb": n(size)}
	for k, x := range map[string]string{"id": id, "format": format} {
		if x == "" {
			v[k] = nullOf(tftypes.String)
		} else if x == "?" {
			v[k] = unknown(tftypes.String)
		}
	}
	if size < 0 {
		v["size_gb"] = unknown(tftypes.Number)
	}
	return tftypes.NewValue(typ, v)
}

func disksOf(v ...tftypes.Value) tftypes.Value {
	return tftypes.NewValue(tftypes.List{ElementType: keyed().Child("disks").Elem.TFType()}, v)
}

func TestBuildMarksTheKeyAndTheRequiredNestedField(t *testing.T) {
	disks := keyed().Child("disks")
	if disks.Key != "serial" || !disks.Elem.Child("serial").Required || disks.Elem.Child("id").Required {
		t.Fatalf("disks = %+v, serial %+v", disks, disks.Elem.Child("serial"))
	}
}

func TestFromJSONPairsKeyedElementsByKeyNotIndex(t *testing.T) {
	disks := keyed().Child("disks")
	prior := disksOf(keyedDisk("a", "d1", "qcow2", 1), keyedDisk("b", "d2", "raw", 2))
	got, err := disks.FromJSON(decode(t, `[{"serial": "b", "id": "d2", "size_gb": 2}]`), prior)
	if err != nil {
		t.Fatal(err)
	}
	if want := disksOf(keyedDisk("b", "d2", "raw", 2)); !got.Equal(want) {
		t.Fatalf("FromJSON = %s, want disk b keeping its own format", got)
	}
}

func TestFillTakesUnknownsFromTheElementWithTheSameKey(t *testing.T) {
	disks := keyed().Child("disks")
	cur := disksOf(keyedDisk("a", "d1", "", 1), keyedDisk("b", "d2", "", 2))
	plan := disksOf(keyedDisk("b", "?", "", -1), keyedDisk("c", "?", "", 5))
	got := disks.Fill(plan, cur)
	want := disksOf(keyedDisk("b", "d2", "", 2), keyedDisk("c", "?", "", 5))
	if !got.Equal(want) {
		t.Fatalf("Fill =\n%s\nwant\n%s", got, want)
	}
}

func TestFillLeavesWhatHasNoKeyAlone(t *testing.T) {
	a := &Attr{Type: "string"}
	if got := a.Fill(unknown(tftypes.String), s("x")); !got.Equal(s("x")) {
		t.Fatalf("an unknown scalar takes the current value, got %s", got)
	}
	if got := a.Fill(s("y"), s("x")); !got.Equal(s("y")) {
		t.Fatalf("a known value stays, got %s", got)
	}
	tags := &Attr{Type: "list", Elem: &Attr{Type: "string"}}
	l := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{s("a")})
	if got := tags.Fill(l, nullOf(tftypes.List{ElementType: tftypes.String})); !got.Equal(l) {
		t.Fatalf("an unkeyed list stays as planned, got %s", got)
	}
}

func TestFillPairsTwoElementsOfOneKeyInOrder(t *testing.T) {
	disks := keyed().Child("disks")
	cur := disksOf(keyedDisk("a", "d1", "", 1), keyedDisk("a", "d2", "", 2))
	plan := disksOf(keyedDisk("a", "?", "", -1), keyedDisk("a", "?", "", -1))
	if got, want := disks.Fill(plan, cur), disksOf(keyedDisk("a", "d1", "", 1), keyedDisk("a", "d2", "", 2)); !got.Equal(want) {
		t.Fatalf("Fill = %s", got)
	}
}

func TestBuildReportsWhatItLeftOut(t *testing.T) {
	root := Build(vm())
	if !slices.Equal(root.Skipped, []string{"anything", "opaque"}) {
		t.Fatalf("Skipped = %v", root.Skipped)
	}
	r := Resource{Read: object(map[string]*apispec.Schema{"disks": list(object(map[string]*apispec.Schema{"meta": {Type: "object"}, "id": str("")}))})}
	if got := Build(r).Skipped; !slices.Equal(got, []string{"disks.meta"}) {
		t.Fatalf("nested Skipped = %v", got)
	}
}

func TestBuildReportsEachListOfNothingOnce(t *testing.T) {
	r := Resource{
		Create: Source{Schema: object(map[string]*apispec.Schema{"w": {Type: "array"}})},
		Read:   object(map[string]*apispec.Schema{"a": list(&apispec.Schema{}), "b": {Type: "array"}}),
	}
	if got := Build(r).Skipped; !slices.Equal(got, []string{"a", "b", "w"}) {
		t.Fatalf("Skipped = %v", got)
	}
}

func TestRequiredIgnoresWhatDoesNotExist(t *testing.T) {
	root := Build(Resource{
		Create:   Source{Schema: object(map[string]*apispec.Schema{"name": str(""), "disks": list(object(map[string]*apispec.Schema{"serial": str("")}))})},
		Required: []string{"nope.x", "name.x", "disks.nope"},
	})
	if root.Child("disks").Elem.Child("serial").Required {
		t.Fatal("only a named field is required")
	}
}

func TestFillKeepsKnownValuesAndPairsNoEmptyKey(t *testing.T) {
	disks := keyed().Child("disks")
	cur := disksOf(keyedDisk("b", "d2", "", 2), keyedDisk("", "d9", "", 9))
	plan := disksOf(keyedDisk("b", "?", "", 7), keyedDisk("", "?", "", 9))
	want := disksOf(keyedDisk("b", "d2", "", 7), keyedDisk("", "?", "", 9))
	if got := disks.Fill(plan, cur); !got.Equal(want) {
		t.Fatalf("Fill =\n%s\nwant\n%s", got, want)
	}
	null := tftypes.NewValue(tftypes.List{ElementType: disks.Elem.TFType()}, nil)
	if got := disks.Fill(null, cur); !got.Equal(null) {
		t.Fatalf("Fill of a null list = %s", got)
	}
}
