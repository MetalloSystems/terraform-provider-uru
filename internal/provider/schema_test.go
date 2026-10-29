package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/metallosystems/terraform-provider-uru/internal/model"
)

func TestResourceSchemaTypesMatchTheModel(t *testing.T) {
	for name, k := range builtKinds(t) {
		s := resourceSchema(k)
		if s.Description != k.def.description {
			t.Errorf("%s: description %q", name, s.Description)
		}
		got := s.Type().TerraformType(t.Context())
		if !got.Equal(k.root.TFType()) {
			t.Errorf("%s: schema type %s\nwant %s", name, got, k.root.TFType())
		}
	}
}

func TestDataSourceSchemaTypesMatchTheReadableModel(t *testing.T) {
	for name, k := range builtKinds(t) {
		s := dataSourceSchema(k)
		got := s.Type().TerraformType(t.Context())
		if !got.Equal(k.root.Readable().TFType()) {
			t.Errorf("%s: schema type %s\nwant %s", name, got, k.root.Readable().TFType())
		}
	}
}

type flagsOfAttr struct{ required, optional, computed, sensitive bool }

func flagsOfSchema(a schema.Attribute) flagsOfAttr {
	return flagsOfAttr{a.IsRequired(), a.IsOptional(), a.IsComputed(), a.IsSensitive()}
}

func TestResourceSchemaFlagsFollowTheAPI(t *testing.T) {
	ks := builtKinds(t)
	vm := resourceSchema(ks["vm"]).Attributes
	ds := resourceSchema(ks["datastore"]).Attributes
	disks := vm["disks"].(schema.ListNestedAttribute).NestedObject.Attributes
	ifaces := vm["interfaces"].(schema.ListNestedAttribute).NestedObject.Attributes
	config := ds["config"].(schema.SingleNestedAttribute).Attributes
	ha := vm["ha_protection"].(schema.SingleNestedAttribute).Attributes
	for name, tc := range map[string]struct {
		a    schema.Attribute
		want flagsOfAttr
	}{
		"vm.id":                        {vm["id"], flagsOfAttr{computed: true}},
		"vm.name":                      {vm["name"], flagsOfAttr{required: true}},
		"vm.cluster_id":                {vm["cluster_id"], flagsOfAttr{optional: true}},
		"vm.folder_id":                 {vm["folder_id"], flagsOfAttr{optional: true, computed: true}},
		"vm.status":                    {vm["status"], flagsOfAttr{computed: true}},
		"vm.disks":                     {vm["disks"], flagsOfAttr{optional: true, computed: true}},
		"vm.disks.format":              {disks["format"], flagsOfAttr{optional: true}},
		"vm.disks.bus":                 {disks["bus"], flagsOfAttr{optional: true, computed: true}},
		"vm.interfaces.network_name":   {ifaces["network_name"], flagsOfAttr{computed: true}},
		"vm.ha_protection":             {vm["ha_protection"], flagsOfAttr{computed: true}},
		"vm.ha_protection.protected":   {ha["protected"], flagsOfAttr{computed: true}},
		"datastore.config.ceph_secret": {config["ceph_secret"], flagsOfAttr{optional: true, sensitive: true}},
	} {
		if got := flagsOfSchema(tc.a); got != tc.want {
			t.Errorf("%s = %+v, want %+v", name, got, tc.want)
		}
	}
}

func TestResourceSchemaPlanModifiers(t *testing.T) {
	vm := resourceSchema(builtKinds(t)["vm"]).Attributes
	for name, want := range map[string][]string{
		"id":         {"Once set, the value of this attribute in state will not change."},
		"cluster_id": nil,
		"folder_id":  {"Once set, the value of this attribute in state will not change."},
		"vcpus":      nil,
		"status":     nil,
	} {
		var got []string
		switch a := vm[name].(type) {
		case schema.StringAttribute:
			for _, m := range a.PlanModifiers {
				got = append(got, m.Description(t.Context()))
			}
		case schema.Int64Attribute:
			for _, m := range a.PlanModifiers {
				got = append(got, m.Description(t.Context()))
			}
		}
		if len(got) != len(want) || (len(want) == 1 && got[0] != want[0]) {
			t.Errorf("%s modifiers = %q, want %q", name, got, want)
		}
	}
}

func TestEveryAttributeTypeHasAModifierForItsFlags(t *testing.T) {
	a := &model.Attr{Type: "object", Attrs: []*model.Attr{
		{Name: "b", Type: "boolean", Write: true, Read: true, Replace: true},
		{Name: "f", Type: "number", Write: true, Read: true, Replace: true},
		{Name: "i", Type: "integer", Write: true, Read: true, Replace: true},
		{Name: "l", Type: "list", Write: true, Read: true, Replace: true, Elem: &model.Attr{Type: "string"}},
		{Name: "n", Type: "list", Write: true, Read: true, Replace: true, Elem: &model.Attr{Type: "object", Attrs: []*model.Attr{{Name: "x", Type: "boolean", Read: true}}}},
		{Name: "o", Type: "object", Write: true, Read: true, Replace: true, Attrs: []*model.Attr{{Name: "x", Type: "number", Write: true}}},
		{Name: "s", Type: "string", Write: true, Read: true, Replace: true},
	}}
	attrs := resourceAttributes(a, true)
	count := map[string]int{
		"b": len(attrs["b"].(schema.BoolAttribute).PlanModifiers),
		"f": len(attrs["f"].(schema.Float64Attribute).PlanModifiers),
		"i": len(attrs["i"].(schema.Int64Attribute).PlanModifiers),
		"l": len(attrs["l"].(schema.ListAttribute).PlanModifiers),
		"n": len(attrs["n"].(schema.ListNestedAttribute).PlanModifiers),
		"o": len(attrs["o"].(schema.SingleNestedAttribute).PlanModifiers),
		"s": len(attrs["s"].(schema.StringAttribute).PlanModifiers),
	}
	for name, n := range count {
		if n != 2 {
			t.Errorf("%s has %d plan modifiers, want UseStateForUnknown and RequiresReplace", name, n)
		}
	}
	if e := attrs["l"].(schema.ListAttribute).ElementType; e != types.StringType {
		t.Errorf("l elements are %s", e)
	}
	if got := elemType(&model.Attr{Type: "list", Elem: &model.Attr{Type: "boolean"}}); !got.Equal(types.ListType{ElemType: types.BoolType}) {
		t.Errorf("a list of lists is %s", got)
	}
	for typ, want := range map[string]attr.Type{"integer": types.Int64Type, "number": types.Float64Type, "boolean": types.BoolType} {
		if got := elemType(&model.Attr{Type: typ}); got != want {
			t.Errorf("%s elements are %s", typ, got)
		}
	}
}

func TestDataSourceSchemaLooksUpByIDOrName(t *testing.T) {
	vm := dataSourceSchema(builtKinds(t)["vm"]).Attributes
	for name, want := range map[string][2]bool{"id": {true, true}, "name": {true, true}, "vcpus": {false, true}, "status": {false, true}} {
		a := vm[name]
		if a.IsOptional() != want[0] || a.IsComputed() != want[1] || a.IsRequired() {
			t.Errorf("%s: optional %v computed %v", name, a.IsOptional(), a.IsComputed())
		}
	}
	if _, ok := vm["cluster_id"]; ok {
		t.Error("an attribute the read does not return has no place in a data source")
	}
	disks := vm["disks"].(dschema.ListNestedAttribute).NestedObject.Attributes
	if _, ok := disks["format"]; ok || !disks["bus"].IsComputed() {
		t.Errorf("disk attributes = %v", disks)
	}
	if !vm["ha_protection"].(dschema.SingleNestedAttribute).Attributes["protected"].IsComputed() {
		t.Error("nested data source attributes are computed")
	}
}

func TestDataSourceScalarsAndListsOfScalars(t *testing.T) {
	a := &model.Attr{Type: "object", Attrs: []*model.Attr{
		{Name: "b", Type: "boolean", Read: true}, {Name: "f", Type: "number", Read: true}, {Name: "i", Type: "integer", Read: true},
		{Name: "l", Type: "list", Read: true, Elem: &model.Attr{Type: "string"}}, {Name: "s", Type: "string", Read: true, Sensitive: true},
	}}
	attrs := dataSourceAttributes(a, false)
	if _, ok := attrs["b"].(dschema.BoolAttribute); !ok {
		t.Error("b")
	}
	if _, ok := attrs["f"].(dschema.Float64Attribute); !ok {
		t.Error("f")
	}
	if _, ok := attrs["i"].(dschema.Int64Attribute); !ok {
		t.Error("i")
	}
	if l, ok := attrs["l"].(dschema.ListAttribute); !ok || l.ElementType != types.StringType {
		t.Error("l")
	}
	if !attrs["s"].IsSensitive() {
		t.Error("s must stay sensitive")
	}
}

func TestOnlyTheTopLevelIDIsKeptFromPlanToPlan(t *testing.T) {
	ks := builtKinds(t)
	networks := resourceSchema(ks["router"]).Attributes["networks"].(schema.ListNestedAttribute).NestedObject.Attributes
	if mods := networks["id"].(schema.StringAttribute).PlanModifiers; len(mods) != 0 {
		t.Fatalf("a router network's id has %d plan modifiers, want none: it changes with the network", len(mods))
	}
	gateway := resourceSchema(ks["router"]).Attributes["gateway"].(schema.SingleNestedAttribute).Attributes
	if mods := gateway["network_id"].(schema.StringAttribute).PlanModifiers; len(mods) != 0 {
		t.Fatalf("gateway.network_id has %d plan modifiers, want none", len(mods))
	}
	ds := dataSourceSchema(ks["router"])
	if name := ds.Attributes["networks"].(dschema.ListNestedAttribute).NestedObject.Attributes["name"]; name.IsOptional() {
		t.Fatal("only the top-level name looks a data source up")
	}
	if ds.Description != "A virtual router. Read by its id or its name." {
		t.Fatalf("data source description = %q", ds.Description)
	}
}

func TestAnyTypeCarriesItsDescriptionAndFlags(t *testing.T) {
	a := &model.Attr{Type: "object", Attrs: []*model.Attr{
		{Name: "f", Type: "number", Write: true, Required: true, Sensitive: true, Description: "F."},
		{Name: "g", Type: "number", Write: true, Read: true, Description: "G."},
	}}
	attrs := resourceAttributes(a, true)
	f, g := attrs["f"].(schema.Float64Attribute), attrs["g"].(schema.Float64Attribute)
	if f.Description != "F." || !f.Required || f.Optional || f.Computed || !f.Sensitive {
		t.Errorf("f = %+v", f)
	}
	if !g.Optional || !g.Computed || g.Required {
		t.Errorf("g = %+v", g)
	}
	d := &model.Attr{Type: "object", Attrs: []*model.Attr{
		{Name: "l", Type: "list", Read: true, Description: "L.", Elem: &model.Attr{Type: "string"}},
		{Name: "o", Type: "object", Read: true, Sensitive: true, Attrs: []*model.Attr{{Name: "x", Type: "string", Read: true}}},
		{Name: "s", Type: "string", Read: true, Description: "S."},
	}}
	dattrs := dataSourceAttributes(d, false)
	if dattrs["l"].GetDescription() != "L." || dattrs["s"].GetDescription() != "S." || !dattrs["o"].IsSensitive() {
		t.Errorf("data source attributes = %+v", dattrs)
	}
}

func TestNestedObjectsKeepNoComputedIDAndLookUpByNothing(t *testing.T) {
	ks := builtKinds(t)
	outbound := resourceSchema(ks["network"]).Attributes["outbound"].(schema.SingleNestedAttribute).Attributes
	router := outbound["router"].(schema.SingleNestedAttribute).Attributes
	if mods := router["id"].(schema.StringAttribute).PlanModifiers; len(mods) != 0 {
		t.Fatalf("outbound.router.id has %d plan modifiers, want none", len(mods))
	}
	dsOutbound := dataSourceSchema(ks["network"]).Attributes["outbound"].(dschema.SingleNestedAttribute).Attributes
	if dsOutbound["router"].(dschema.SingleNestedAttribute).Attributes["name"].IsOptional() {
		t.Fatal("outbound.router.name looks nothing up")
	}
	networks := dataSourceSchema(ks["router"]).Attributes["networks"]
	if networks.GetDescription() == "" || networks.GetDescription() != resourceSchema(ks["router"]).Attributes["networks"].GetDescription() {
		t.Fatalf("networks description = %q", networks.GetDescription())
	}
}

func TestEveryTypeCarriesDescriptionSensitiveAndFlags(t *testing.T) {
	str := &model.Attr{Type: "string"}
	obj := &model.Attr{Type: "object", Attrs: []*model.Attr{{Name: "x", Type: "string", Read: true, Write: true}}}
	var children []*model.Attr
	for name, a := range map[string]model.Attr{
		"s": {Type: "string"}, "i": {Type: "integer"}, "f": {Type: "number"}, "b": {Type: "boolean"},
		"l": {Type: "list", Elem: str}, "n": {Type: "list", Elem: obj}, "o": {Type: "object", Attrs: obj.Attrs},
	} {
		a.Name, a.Description, a.Sensitive, a.Write, a.Read, a.Required = name, "D "+name, true, true, true, true
		children = append(children, &a)
	}
	root := &model.Attr{Type: "object", Attrs: children}
	for name, a := range resourceAttributes(root, true) {
		if a.GetDescription() != "D "+name || !a.IsSensitive() || !a.IsRequired() || a.IsOptional() || a.IsComputed() {
			t.Errorf("resource %s: %q sensitive %v required %v optional %v computed %v", name, a.GetDescription(), a.IsSensitive(), a.IsRequired(), a.IsOptional(), a.IsComputed())
		}
	}
	for name, a := range dataSourceAttributes(root, false) {
		if a.GetDescription() != "D "+name || !a.IsSensitive() || !a.IsComputed() || a.IsOptional() {
			t.Errorf("data source %s: %q sensitive %v computed %v optional %v", name, a.GetDescription(), a.IsSensitive(), a.IsComputed(), a.IsOptional())
		}
	}
}

// Nested fields pair with the state by key in a request, never by index, so
// no nested value is carried from plan to plan.
func TestNestedFieldsKeepNothingAndADiskNeedsItsSerial(t *testing.T) {
	disks := resourceSchema(builtKinds(t)["vm"]).Attributes["disks"].(schema.ListNestedAttribute).NestedObject.Attributes
	if mods := disks["bus"].(schema.StringAttribute).PlanModifiers; len(mods) != 0 {
		t.Fatalf("disks.bus has %d plan modifiers, want none", len(mods))
	}
	if !disks["serial"].IsRequired() {
		t.Fatal("a disk is paired by its serial, so it needs one")
	}
}

func TestEveryTypeCarriesADeprecation(t *testing.T) {
	str := &model.Attr{Type: "string"}
	obj := &model.Attr{Type: "object", Attrs: []*model.Attr{{Name: "x", Type: "string", Read: true, Write: true}}}
	var children []*model.Attr
	for name, a := range map[string]model.Attr{
		"s": {Type: "string"}, "i": {Type: "integer"}, "f": {Type: "number"}, "b": {Type: "boolean"},
		"l": {Type: "list", Elem: str}, "n": {Type: "list", Elem: obj}, "o": {Type: "object", Attrs: obj.Attrs},
	} {
		a.Name, a.Write, a.Read, a.Deprecated = name, true, true, true
		kept := a
		kept.Name, kept.Deprecated = name+"_kept", false
		children = append(children, &a, &kept)
	}
	root := &model.Attr{Type: "object", Attrs: children}
	want := func(name string) string {
		if len(name) > 1 {
			return ""
		}
		return deprecatedField
	}
	for name, a := range resourceAttributes(root, true) {
		if got := a.GetDeprecationMessage(); got != want(name) {
			t.Errorf("resource %s: deprecation %q, want %q", name, got, want(name))
		}
	}
	for name, a := range dataSourceAttributes(root, false) {
		if got := a.GetDeprecationMessage(); got != want(name) {
			t.Errorf("data source %s: deprecation %q, want %q", name, got, want(name))
		}
	}
	if deprecatedField != "The Uru API deprecates this field, so a later release removes it." {
		t.Errorf("message %q", deprecatedField)
	}
}
