package provider

import (
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/metallosystems/terraform-provider-uru/internal/apispec"
	"github.com/metallosystems/terraform-provider-uru/internal/model"
	"github.com/metallosystems/terraform-provider-uru/spec"
)

func builtKinds(t *testing.T) map[string]*kind {
	t.Helper()
	ks, err := buildKinds(spec.OpenAPI, definitions)
	if err != nil {
		t.Fatalf("buildKinds: %v", err)
	}
	out := map[string]*kind{}
	for _, k := range ks {
		out[k.def.name] = k
	}
	return out
}

func child(t *testing.T, a *model.Attr, name string) *model.Attr {
	t.Helper()
	c := a.Child(name)
	if c == nil {
		t.Fatalf("no attribute %s", name)
	}
	return c
}

func TestEveryKindBuildsFromTheCommittedSpec(t *testing.T) {
	ks := builtKinds(t)
	var names []string
	for n, k := range ks {
		names = append(names, n)
		if c := k.root.Child("id"); c == nil || c.Write || !c.Read {
			t.Errorf("%s: id = %+v, want a read-only attribute", n, c)
		}
		if c := k.root.Child("name"); c == nil || !c.Write {
			t.Errorf("%s: name = %+v, want a writable attribute", n, c)
		}
	}
	slices.Sort(names)
	if want := []string{"datastore", "folder", "network", "router", "security_group", "vm"}; !slices.Equal(names, want) {
		t.Fatalf("kinds = %v, want %v", names, want)
	}
}

func TestTheVMKindFollowsTheAPI(t *testing.T) {
	vm := builtKinds(t)["vm"].root
	for name, want := range map[string]struct{ required, write, read, replace bool }{
		"name":                  {true, true, true, false},
		"vcpus":                 {true, true, true, false},
		"memory_mb":             {true, true, true, false},
		"cluster_id":            {false, true, false, true},
		"nested_virtualization": {false, true, true, false},
		"ha_restart_priority":   {false, true, true, false},
		"balancer_enabled":      {false, true, true, false},
		"folder_id":             {false, true, true, false},
		"status":                {false, false, true, false},
	} {
		a := child(t, vm, name)
		if a.Required != want.required || a.Write != want.write || a.Read != want.read || a.Replace != want.replace {
			t.Errorf("%s = required %v write %v read %v replace %v, want %+v", name, a.Required, a.Write, a.Read, a.Replace, want)
		}
	}
	if got := child(t, vm, "id").ReadName; got != "uuid" {
		t.Errorf("id is read from %q", got)
	}
	if got := child(t, vm, "nested_virtualization").ReadName; got != "nested_virt" {
		t.Errorf("nested_virtualization is read from %q", got)
	}
	vmDef := builtKinds(t)["vm"].def
	if !vmDef.updates[0].full || vmDef.updates[0].path != "/vms/{id}" || vmDef.updates[1].full {
		t.Error("a reconfigure replaces a VM's disks and NICs, so it alone is sent every field")
	}
	if vm.Child("uuid") != nil || vm.Child("nested_virt") != nil {
		t.Error("a renamed read field must not be an attribute of its own")
	}
}

func TestTheNetworkKindReadsDHCPUnderItsOwnName(t *testing.T) {
	net := builtKinds(t)["network"].root
	if a := child(t, net, "enable_dhcp"); a.ReadName != "dhcp_enabled" || !a.Write || a.Replace {
		t.Fatalf("enable_dhcp = %+v", a)
	}
	if a := child(t, net, "kind"); !a.Replace {
		t.Fatalf("kind = %+v, want it to force a new network", a)
	}
}

func TestTheDatastoreKindKeepsItsSecretSensitive(t *testing.T) {
	ds := builtKinds(t)["datastore"].root
	if a := child(t, child(t, ds, "config"), "ceph_secret"); !a.Sensitive || a.Read {
		t.Fatalf("config.ceph_secret = %+v", a)
	}
}

func TestBuildKindsNamesAnOperationTheSpecLacks(t *testing.T) {
	defs := []definition{{name: "thing", collection: "/things", idField: "id"}}
	_, err := buildKinds([]byte(`{"paths": {}}`), defs)
	if !errors.Is(err, apispec.ErrNoOperation) || err.Error() != "uru_thing: POST /things: no such operation" {
		t.Fatalf("err = %v", err)
	}
	for _, doc := range []string{
		`{"paths": {"/things": {"post": {"requestBody": {"content": {"application/json": {"schema": {"type": "object"}}}}}}}}`,
		`{"paths": {"/things": {"post": {"requestBody": {"content": {"application/json": {"schema": {"type": "object"}}}}}},
		  "/things/{id}": {"get": {"responses": {"200": {"content": {"application/json": {"schema": {"type": "object", "properties": {"data": {"type": "object"}}}}}}}}}}}`,
	} {
		defs[0].updates = []operation{{method: "PATCH", path: "/things/{id}"}}
		if _, err := buildKinds([]byte(doc), defs); !errors.Is(err, apispec.ErrNoOperation) {
			t.Errorf("err = %v, want ErrNoOperation", err)
		}
	}
	if _, err := buildKinds([]byte(`{`), defs); err == nil {
		t.Error("a spec that is not JSON must fail")
	}
}

// Every definition names fields the spec must have: the id the read returns,
// and the field of an accepted create's answer naming what it made.
func TestEveryDefinitionMatchesTheSpec(t *testing.T) {
	s, err := apispec.Parse(spec.OpenAPI)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range definitions {
		if d.description == "" || len(d.updates) == 0 {
			t.Errorf("%s: description %q, %d updates", d.name, d.description, len(d.updates))
		}
		read, err := s.Data("GET", d.collection+"/{id}", "200")
		if err != nil || read.Properties[d.idField] == nil {
			t.Errorf("%s: the read has no %q: %v", d.name, d.idField, err)
		}
		ref, err := s.Data("POST", d.collection, "202")
		if err != nil && d.createRef == "" {
			continue
		}
		if err != nil || ref.Properties[d.createRef] == nil || ref.Properties["task_id"] == nil {
			t.Errorf("%s: an accepted create does not name %q and its task: %v", d.name, d.createRef, err)
		}
	}
	for _, d := range definitions {
		for _, problem := range queryProblems(t, spec.OpenAPI, "delete", d.collection+"/{id}", d.deleteQuery) {
			t.Errorf("%s: %s", d.name, problem)
		}
	}
	ks := builtKinds(t)
	if got := ks["vm"].def.deleteQuery.Get("delete_disks"); got != "true" {
		t.Errorf("a VM is deleted with delete_disks=%q, want its disks deleted with it", got)
	}
	for name, n := range map[string]int{"vm": 4, "network": 1, "router": 1, "security_group": 1, "datastore": 3, "folder": 2} {
		if got := len(ks[name].def.updates); got != n {
			t.Errorf("%s has %d update operations, want %d", name, got, n)
		}
	}
}

func TestReplacesOnlyAWriteOnlyCreateFieldTheStateHeld(t *testing.T) {
	k := thingKind(t)
	v := func(set map[string]tftypes.Value) tftypes.Value { return thingValue(k, set) }
	for name, tc := range map[string]struct {
		plan, state tftypes.Value
		want        string
	}{
		"token changed":         {v(map[string]tftypes.Value{"token": str("b")}), v(map[string]tftypes.Value{"token": str("a")}), "token"},
		"token kept":            {v(map[string]tftypes.Value{"token": str("a")}), v(map[string]tftypes.Value{"token": str("a")}), ""},
		"token after an import": {v(map[string]tftypes.Value{"token": str("b")}), v(nil), ""},
		"token removed":         {v(nil), v(map[string]tftypes.Value{"token": str("a")}), ""},
		"zone, read back":       {v(map[string]tftypes.Value{"zone": str("us")}), v(map[string]tftypes.Value{"zone": str("eu")}), ""},
		"note, updatable":       {v(map[string]tftypes.Value{"note": str("b")}), v(map[string]tftypes.Value{"note": str("a")}), ""},
	} {
		got := k.replaces(tc.plan, tc.state)
		if (tc.want == "" && len(got) != 0) || (tc.want != "" && (len(got) != 1 || got[0].String() != tc.want)) {
			t.Errorf("%s: replaces = %v, want %q", name, got, tc.want)
		}
	}
}

// thingKindDeprecating is uru_thing built from a spec that marks one operation
// deprecated, adding it when the spec has none.
func thingKindDeprecating(t *testing.T, method, path string) *kind {
	t.Helper()
	var doc map[string]map[string]map[string]map[string]any
	if err := json.Unmarshal([]byte(thingSpec), &doc); err != nil {
		t.Fatal(err)
	}
	op := doc["paths"][path][method]
	if op == nil {
		op = map[string]any{}
		doc["paths"][path][method] = op
	}
	op["deprecated"] = true
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	ks, err := buildKinds(b, []definition{thingDefinition})
	if err != nil {
		t.Fatalf("buildKinds: %v", err)
	}
	return ks[0]
}

func TestADeprecatedOperationDeprecatesWhatNeedsIt(t *testing.T) {
	const res, ds = "the uru_thing resource", "the uru_thing data source"
	for name, tc := range map[string]struct {
		method, path      string
		resource, dataSrc string
	}{
		"create":    {"post", "/things", "POST /things", ""},
		"read":      {"get", "/things/{id}", "GET /things/{id}", "GET /things/{id}"},
		"delete":    {"delete", "/things/{id}", "DELETE /things/{id}", ""},
		"list":      {"get", "/things", "", "GET /things"},
		"an update": {"patch", "/things/{id}/name", "", ""},
	} {
		k := thingKindDeprecating(t, tc.method, tc.path)
		want := func(op, what string) string {
			if op == "" {
				return ""
			}
			return "The Uru API deprecates " + op + ", which " + what + " needs, so a later release removes it."
		}
		r, d := resourceSchema(k), dataSourceSchema(k)
		if r.DeprecationMessage != want(tc.resource, res) {
			t.Errorf("%s: resource deprecation %q, want %q", name, r.DeprecationMessage, want(tc.resource, res))
		}
		if d.DeprecationMessage != want(tc.dataSrc, ds) {
			t.Errorf("%s: data source deprecation %q, want %q", name, d.DeprecationMessage, want(tc.dataSrc, ds))
		}
		// The docs show a description, never a resource's deprecation.
		if w := strings.TrimSpace("A thing. " + want(tc.resource, res)); r.Description != w {
			t.Errorf("%s: resource description %q, want %q", name, r.Description, w)
		}
		if w := strings.TrimSpace("A thing. Read by its id or its name. " + want(tc.dataSrc, ds)); d.Description != w {
			t.Errorf("%s: data source description %q, want %q", name, d.Description, w)
		}
	}
	if k := thingKind(t); resourceSchema(k).DeprecationMessage != "" || dataSourceSchema(k).DeprecationMessage != "" {
		t.Error("nothing deprecated deprecates uru_thing")
	}
}

func TestADeprecatedRequestDeprecatesWhatOnlyItWrites(t *testing.T) {
	for name, tc := range map[string]struct {
		method, path string
		want         map[string]bool
	}{
		"the label call": {"put", "/things/{id}/label", map[string]bool{"label": true, "name": false, "size": false}},
		"the create":     {"post", "/things", map[string]bool{"zone": true, "token": true, "name": false, "size": false}},
		"nothing":        {"get", "/things", map[string]bool{"label": false, "zone": false}},
	} {
		root := thingKindDeprecating(t, tc.method, tc.path).root
		for attr, want := range tc.want {
			if got := child(t, root, attr).Deprecated; got != want {
				t.Errorf("%s deprecated: %s deprecated = %v, want %v", name, attr, got, want)
			}
		}
	}
}

// queryProblems names each query parameter of q the spec does not give the
// operation, or deprecates, so a spec that drops one fails the build rather
// than the parameter being ignored, such as a VM delete keeping its disks.
func queryProblems(t *testing.T, doc []byte, method, path string, q url.Values) []string {
	t.Helper()
	type param struct {
		Name, In   string
		Deprecated bool
	}
	var s struct {
		Paths map[string]map[string]struct{ Parameters []param }
	}
	if err := json.Unmarshal(doc, &s); err != nil {
		t.Fatal(err)
	}
	var out []string
	for name := range q {
		i := slices.IndexFunc(s.Paths[path][method].Parameters, func(p param) bool {
			return p.Name == name && p.In == "query"
		})
		switch {
		case i < 0:
			out = append(out, method+" "+path+" has no query parameter "+name)
		case s.Paths[path][method].Parameters[i].Deprecated:
			out = append(out, method+" "+path+" deprecates the query parameter "+name)
		}
	}
	slices.Sort(out)
	return out
}

func TestQueryProblemsNamesAMissingOrDeprecatedParameter(t *testing.T) {
	doc := []byte(`{"paths": {"/x": {"delete": {"parameters": [
		{"name": "ok", "in": "query"}, {"name": "old", "in": "query", "deprecated": true}, {"name": "id", "in": "path"}]}}}}`)
	got := queryProblems(t, doc, "delete", "/x", url.Values{"ok": {"1"}, "old": {"1"}, "id": {"1"}, "gone": {"1"}})
	want := []string{"delete /x deprecates the query parameter old", "delete /x has no query parameter gone", "delete /x has no query parameter id"}
	if !slices.Equal(got, want) {
		t.Fatalf("problems = %q, want %q", got, want)
	}
}
