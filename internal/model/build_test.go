package model

import (
	"slices"
	"strings"
	"testing"

	"github.com/metallosystems/terraform-provider-uru/internal/apispec"
)

func str(desc string) *apispec.Schema { return &apispec.Schema{Type: "string", Description: desc} }
func integer() *apispec.Schema        { return &apispec.Schema{Type: "integer"} }
func object(props map[string]*apispec.Schema, required ...string) *apispec.Schema {
	return &apispec.Schema{Type: "object", Properties: props, Required: required}
}
func list(items *apispec.Schema) *apispec.Schema { return &apispec.Schema{Type: "array", Items: items} }

// vm is a resource shaped like Uru's VM: a create, a reconfigure, a rename,
// a settings call whose field has another name, and a read with its id under
// another name and one field renamed.
func vm() Resource {
	disk := object(map[string]*apispec.Schema{"id": str(""), "size_gb": integer(), "format": str("")})
	return Resource{
		ID: "uuid",
		Create: Source{Schema: object(map[string]*apispec.Schema{
			"name": str("The VM's name."), "vcpus": integer(), "cluster_id": str(""), "nested": str(""),
			"disks": list(disk), "secret": str(""),
		}, "name", "vcpus")},
		Updates: []Source{
			{Schema: object(map[string]*apispec.Schema{"vcpus": integer(), "disks": list(disk), "nested": str("")}, "vcpus")},
			{Schema: object(map[string]*apispec.Schema{"name": str("")}, "name")},
			{Schema: object(map[string]*apispec.Schema{"priority": str("")}, "priority"), Renames: map[string]string{"priority": "ha_priority"}},
		},
		Read: object(map[string]*apispec.Schema{
			"uuid": str("The id."), "name": str("Read name."), "vcpus": integer(), "nested_v": str(""), "status": str("The status."),
			"ha_priority": str(""),
			"disks":       list(object(map[string]*apispec.Schema{"id": str(""), "size_gb": integer(), "bus": str("")})),
			"tags":        list(str("")),
			"opaque":      {Type: "object"},
			"anything":    {},
		}),
		ReadRenames: map[string]string{"nested_v": "nested"},
		Sensitive:   map[string]bool{"secret": true},
	}
}

func attr(t *testing.T, a *Attr, name string) *Attr {
	t.Helper()
	for _, c := range a.Attrs {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("no attribute %s in %v", name, names(a))
	return nil
}

func names(a *Attr) []string {
	var out []string
	for _, c := range a.Attrs {
		out = append(out, c.Name)
	}
	slices.Sort(out)
	return out
}

func TestBuildMergesRequestsAndTheRead(t *testing.T) {
	root := Build(vm())
	want := []string{"cluster_id", "disks", "ha_priority", "id", "name", "nested", "secret", "status", "tags", "vcpus"}
	if got := names(root); !slices.Equal(got, want) {
		t.Fatalf("attributes = %v, want %v", got, want)
	}
	for name, w := range map[string]Attr{
		"id":          {Type: "string", Read: true, ReadName: "uuid", Description: "The id."},
		"name":        {Type: "string", Required: true, Write: true, Read: true, ReadName: "name", Description: "The VM's name."},
		"vcpus":       {Type: "integer", Required: true, Write: true, Read: true, ReadName: "vcpus"},
		"cluster_id":  {Type: "string", Write: true, Replace: true, ReadName: "cluster_id"},
		"nested":      {Type: "string", Write: true, Read: true, ReadName: "nested_v"},
		"secret":      {Type: "string", Write: true, Replace: true, Sensitive: true, ReadName: "secret"},
		"status":      {Type: "string", Read: true, ReadName: "status", Description: "The status."},
		"ha_priority": {Type: "string", Write: true, Read: true, ReadName: "ha_priority"},
	} {
		got := attr(t, root, name)
		w.Name = name
		if got.Name != w.Name || got.Type != w.Type || got.Required != w.Required || got.Write != w.Write || got.Read != w.Read ||
			got.Replace != w.Replace || got.Sensitive != w.Sensitive || got.ReadName != w.ReadName || got.Description != w.Description {
			t.Errorf("%s = %+v, want %+v", name, *got, w)
		}
	}
}

func TestBuildMergesNestedObjects(t *testing.T) {
	disks := attr(t, Build(vm()), "disks")
	if disks.Type != "list" || disks.Elem.Type != "object" || !disks.Write || !disks.Read || disks.Replace {
		t.Fatalf("disks = %+v", disks)
	}
	if got := names(disks.Elem); len(got) != 4 {
		t.Fatalf("disk attributes = %v", got)
	}
	for name, w := range map[string][2]bool{"id": {true, true}, "size_gb": {true, true}, "format": {true, false}, "bus": {false, true}} {
		a := attr(t, disks.Elem, name)
		if a.Write != w[0] || a.Read != w[1] || a.Replace || a.Required {
			t.Errorf("disk %s = %+v, want write %v read %v", name, a, w[0], w[1])
		}
	}
}

func TestBuildKeepsListsOfScalars(t *testing.T) {
	tags := attr(t, Build(vm()), "tags")
	if tags.Type != "list" || tags.Elem.Type != "string" || tags.Write || !tags.Read {
		t.Fatalf("tags = %+v, elem %+v", tags, tags.Elem)
	}
}

func TestBuildLeavesOutWhatHasNoShape(t *testing.T) {
	root := Build(vm())
	for _, c := range root.Attrs {
		if c.Name == "opaque" || c.Name == "anything" {
			t.Fatalf("%s has no properties or type and must be left out", c.Name)
		}
	}
}

func TestBuildLeavesOutAListOfNothing(t *testing.T) {
	r := Resource{Read: object(map[string]*apispec.Schema{"a": list(&apispec.Schema{}), "b": {Type: "array"}})}
	if got := names(Build(r)); len(got) != 0 {
		t.Fatalf("attributes = %v, want none", got)
	}
}

func TestBuildTakesRequiredFromTheCreateOnly(t *testing.T) {
	r := Resource{
		Create:  Source{Schema: object(map[string]*apispec.Schema{"name": str("")})},
		Updates: []Source{{Schema: object(map[string]*apispec.Schema{"name": str("")}, "name")}},
	}
	if a := attr(t, Build(r), "name"); a.Required || a.Replace {
		t.Fatalf("name = %+v, want optional and updatable", a)
	}
}

func TestBuildMarksNestedRequiredFromTheRequest(t *testing.T) {
	r := Resource{Create: Source{Schema: object(map[string]*apispec.Schema{
		"config": object(map[string]*apispec.Schema{"path": str(""), "server": str("")}, "path"),
	})}}
	config := attr(t, Build(r), "config")
	if !attr(t, config, "path").Required || attr(t, config, "server").Required {
		t.Fatalf("config = %+v", config.Attrs)
	}
}

func TestWritableAttributesNamesWhatAnUpdateSends(t *testing.T) {
	r := vm()
	root := Build(r)
	got := root.Writable(r.Updates[2])
	if len(got) != 1 || got[0].Field != "priority" || got[0].Attr.Name != "ha_priority" || !got[0].Required {
		t.Fatalf("fields = %+v", got)
	}
	got = root.Writable(r.Create)
	if len(got) != 6 {
		t.Fatalf("create sends %d fields, want 6", len(got))
	}
}

func TestReadableKeepsOnlyWhatTheReadReturns(t *testing.T) {
	root := Build(vm())
	r := root.Readable()
	want := []string{"disks", "ha_priority", "id", "name", "nested", "status", "tags", "vcpus"}
	if got := names(r); len(got) != len(want) {
		t.Fatalf("attributes = %v, want %v", got, want)
	}
	disks := attr(t, r, "disks")
	if got := names(disks.Elem); len(got) != 3 || disks.Elem.Child("format") != nil {
		t.Fatalf("disk attributes = %v", got)
	}
	if root.Child("cluster_id") == nil || attr(t, root, "disks").Elem.Child("format") == nil {
		t.Fatal("Readable must not change the tree it copies")
	}
}

func TestBuildTakesTheReadDescriptionWhenTheRequestHasNone(t *testing.T) {
	r := Resource{
		Create: Source{Schema: object(map[string]*apispec.Schema{"name": str("")})},
		Read:   object(map[string]*apispec.Schema{"name": str("The name.")}),
	}
	if got := attr(t, Build(r), "name").Description; got != "The name." {
		t.Fatalf("description = %q", got)
	}
}

func TestBuildKeepsAnObjectOfOneField(t *testing.T) {
	r := Resource{Read: object(map[string]*apispec.Schema{"ha": object(map[string]*apispec.Schema{"on": {Type: "boolean"}})})}
	if ha := attr(t, Build(r), "ha"); len(ha.Attrs) != 1 || ha.Attrs[0].Name != "on" {
		t.Fatalf("ha = %+v", ha)
	}
}

func deprecated(s *apispec.Schema) *apispec.Schema { s.Deprecated = true; return s }

func TestBuildMarksAFieldDeprecatedWhereverTheSpecDoes(t *testing.T) {
	r := Resource{
		Create: Source{Schema: object(map[string]*apispec.Schema{
			"a": deprecated(str("")), "b": str(""), "c": str(""), "kept": str(""),
			"config": object(map[string]*apispec.Schema{"w": deprecated(str("")), "kept": str("")}),
		})},
		Updates: []Source{
			{Schema: object(map[string]*apispec.Schema{"kept": str(""), "a": str("")})},
			{Schema: object(map[string]*apispec.Schema{"b": deprecated(str(""))})},
		},
		Read: object(map[string]*apispec.Schema{
			"a": str(""), "c": deprecated(str("")), "kept": str(""),
			"config": object(map[string]*apispec.Schema{"r": deprecated(str("")), "kept": str("")}),
		}),
	}
	root := Build(r)
	config := attr(t, root, "config")
	for name, want := range map[string]bool{
		"a": true, "b": true, "c": true, "kept": false, "config": false,
		"config.w": true, "config.r": true, "config.kept": false,
	} {
		a := root.Child(name)
		if field, ok := strings.CutPrefix(name, "config."); ok {
			a = attr(t, config, field)
		}
		if a.Deprecated != want {
			t.Errorf("%s deprecated = %v, want %v", name, a.Deprecated, want)
		}
	}
}

// Shaped like uru_vm's folder_id, written only by its own update, and its
// balancer_enabled, written only by a settings call that also writes another field.
func TestBuildMarksAFieldDeprecatedWhenEveryRequestWritingItIs(t *testing.T) {
	r := Resource{
		Create: Source{Schema: object(map[string]*apispec.Schema{"name": str(""), "both": str("")})},
		Updates: []Source{
			{Schema: object(map[string]*apispec.Schema{"folder_id": str("")}), Deprecated: true},
			{Schema: object(map[string]*apispec.Schema{"balancer_enabled": str(""), "kept": str("")}), Deprecated: true},
			{Schema: object(map[string]*apispec.Schema{"kept": str(""), "both": str("")})},
			{Schema: object(map[string]*apispec.Schema{"both": str("")}), Deprecated: true},
		},
		Read: object(map[string]*apispec.Schema{"folder_id": str(""), "balancer_enabled": str(""), "status": str("")}),
	}
	root := Build(r)
	for name, want := range map[string]bool{
		"folder_id": true, "balancer_enabled": true, "kept": false, "both": false, "name": false, "status": false,
	} {
		if got := attr(t, root, name).Deprecated; got != want {
			t.Errorf("%s deprecated = %v, want %v", name, got, want)
		}
	}
	r.Create.Deprecated = true
	if !attr(t, Build(r), "name").Deprecated {
		t.Error("a field only a deprecated create writes is deprecated")
	}
}

func TestBuildMarksANestedFieldDeprecatedByAnyRequestThatWritesIt(t *testing.T) {
	disk := func(size *apispec.Schema) *apispec.Schema {
		return list(object(map[string]*apispec.Schema{"size_gb": size, "bus": str("")}))
	}
	r := Resource{
		Create: Source{Schema: object(map[string]*apispec.Schema{
			"disks": disk(integer()), "ha": object(map[string]*apispec.Schema{
				"on": deprecated(str("")), "old": str(""), "inner": object(map[string]*apispec.Schema{"x": str("")}),
			}),
		})},
		Updates: []Source{
			{Schema: object(map[string]*apispec.Schema{"name": str("")})},
			{Schema: object(map[string]*apispec.Schema{
				"disks": disk(deprecated(integer())),
				"priority": object(map[string]*apispec.Schema{
					"old": deprecated(str("")), "on": str(""), "extra": str(""),
					"inner": object(map[string]*apispec.Schema{"x": deprecated(str(""))}),
				}),
				"opaque": {Type: "object"},
			}), Renames: map[string]string{"priority": "ha"}},
		},
	}
	root := Build(r)
	disks, ha := attr(t, root, "disks").Elem, attr(t, root, "ha")
	for name, tc := range map[string]struct {
		a    *Attr
		want bool
	}{
		"disks.size_gb": {attr(t, disks, "size_gb"), true}, "disks.bus": {attr(t, disks, "bus"), false},
		"ha.old": {attr(t, ha, "old"), true}, "ha.on": {attr(t, ha, "on"), true},
		"ha.inner.x": {attr(t, attr(t, ha, "inner"), "x"), true}, "ha.inner": {attr(t, ha, "inner"), false},
		"disks": {attr(t, root, "disks"), false}, "ha": {ha, false},
	} {
		if tc.a.Deprecated != tc.want {
			t.Errorf("%s deprecated = %v, want %v", name, tc.a.Deprecated, tc.want)
		}
	}
}
