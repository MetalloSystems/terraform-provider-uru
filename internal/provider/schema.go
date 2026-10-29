package provider

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/float64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/metallosystems/terraform-provider-uru/internal/model"
)

func resourceSchema(k *kind) schema.Schema {
	deprecated := operationDeprecation(k.deprecatedOp, "the "+k.typeName()+" resource")
	return schema.Schema{
		Description: withDeprecation(k.def.description, deprecated), Attributes: resourceAttributes(k.root, true),
		DeprecationMessage: deprecated,
	}
}

// flags is how Terraform treats an attribute. keep holds a computed value
// from one plan to the next, since the API changes it only when asked to.
// Only a top-level field keeps it: a list's elements pair by index in a plan,
// which is not how Uru pairs them, so a request fills them by key instead.
type flags struct {
	required, optional, computed, keep, replace bool
}

// flagsOf is how Terraform treats a. A field of an object no request writes
// is never written itself, so a.Write alone decides.
func flagsOf(a *model.Attr, top bool) flags {
	if !a.Write {
		return flags{computed: true, keep: top && a.Name == "id"}
	}
	f := flags{replace: a.Replace && a.Read}
	switch {
	case a.Required:
		f.required = true
	case a.Read:
		f.optional, f.computed, f.keep = true, true, top
	default:
		f.optional = true
	}
	return f
}

const deprecatedField = "The Uru API deprecates this field, so a later release removes it."

// deprecation is the warning Terraform shows when a configuration sets a.
func deprecation(a *model.Attr) string {
	if a.Deprecated {
		return deprecatedField
	}
	return ""
}

// operationDeprecation is the warning Terraform shows wherever what is used,
// when the API deprecates op, an operation it needs.
func operationDeprecation(op, what string) string {
	if op == "" {
		return ""
	}
	return "The Uru API deprecates " + op + ", which " + what + " needs, so a later release removes it."
}

// withDeprecation adds a deprecation to a description, since the generated
// docs show a resource's description and not its deprecation.
func withDeprecation(description, deprecation string) string {
	return strings.TrimSpace(description + " " + deprecation)
}

func modifiers[T any](f flags, keep, replace func() T) []T {
	var out []T
	if f.keep {
		out = append(out, keep())
	}
	if f.replace {
		out = append(out, replace())
	}
	return out
}

func resourceAttributes(a *model.Attr, top bool) map[string]schema.Attribute {
	out := map[string]schema.Attribute{}
	for _, c := range a.Attrs {
		out[c.Name] = resourceAttribute(c, top)
	}
	return out
}

func resourceAttribute(a *model.Attr, top bool) schema.Attribute {
	f := flagsOf(a, top)
	switch a.Type {
	case "list":
		if a.Elem.Type == "object" {
			return schema.ListNestedAttribute{
				Description: a.Description, Required: f.required, Optional: f.optional, Computed: f.computed, Sensitive: a.Sensitive, DeprecationMessage: deprecation(a),
				NestedObject:  schema.NestedAttributeObject{Attributes: resourceAttributes(a.Elem, false)},
				PlanModifiers: modifiers(f, listplanmodifier.UseStateForUnknown, listplanmodifier.RequiresReplace),
			}
		}
		return schema.ListAttribute{
			Description: a.Description, Required: f.required, Optional: f.optional, Computed: f.computed, Sensitive: a.Sensitive, DeprecationMessage: deprecation(a),
			ElementType: elemType(a.Elem), PlanModifiers: modifiers(f, listplanmodifier.UseStateForUnknown, listplanmodifier.RequiresReplace),
		}
	case "object":
		return schema.SingleNestedAttribute{
			Description: a.Description, Required: f.required, Optional: f.optional, Computed: f.computed, Sensitive: a.Sensitive, DeprecationMessage: deprecation(a),
			Attributes:    resourceAttributes(a, false),
			PlanModifiers: modifiers(f, objectplanmodifier.UseStateForUnknown, objectplanmodifier.RequiresReplace),
		}
	}
	return resourceScalar(a, f)
}

func resourceScalar(a *model.Attr, f flags) schema.Attribute {
	switch a.Type {
	case "string":
		return schema.StringAttribute{
			Description: a.Description, Required: f.required, Optional: f.optional, Computed: f.computed, Sensitive: a.Sensitive, DeprecationMessage: deprecation(a),
			PlanModifiers: modifiers(f, stringplanmodifier.UseStateForUnknown, stringplanmodifier.RequiresReplace),
		}
	case "integer":
		return schema.Int64Attribute{
			Description: a.Description, Required: f.required, Optional: f.optional, Computed: f.computed, Sensitive: a.Sensitive, DeprecationMessage: deprecation(a),
			PlanModifiers: modifiers(f, int64planmodifier.UseStateForUnknown, int64planmodifier.RequiresReplace),
		}
	case "boolean":
		return schema.BoolAttribute{
			Description: a.Description, Required: f.required, Optional: f.optional, Computed: f.computed, Sensitive: a.Sensitive, DeprecationMessage: deprecation(a),
			PlanModifiers: modifiers(f, boolplanmodifier.UseStateForUnknown, boolplanmodifier.RequiresReplace),
		}
	}
	return schema.Float64Attribute{
		Description: a.Description, Required: f.required, Optional: f.optional, Computed: f.computed, Sensitive: a.Sensitive, DeprecationMessage: deprecation(a),
		PlanModifiers: modifiers(f, float64planmodifier.UseStateForUnknown, float64planmodifier.RequiresReplace),
	}
}

func elemType(a *model.Attr) attr.Type {
	switch a.Type {
	case "string":
		return types.StringType
	case "integer":
		return types.Int64Type
	case "boolean":
		return types.BoolType
	case "list":
		return types.ListType{ElemType: elemType(a.Elem)}
	}
	return types.Float64Type
}

// dataSourceSchema reads a resource by its id or its name, so both are
// optional, and everything else is computed.
func dataSourceSchema(k *kind) dschema.Schema {
	attrs := dataSourceAttributes(k.root.Readable(), true)
	deprecated := operationDeprecation(k.deprecatedLookup, "the "+k.typeName()+" data source")
	return dschema.Schema{
		Description: withDeprecation(k.def.description+" Read by its id or its name.", deprecated), Attributes: attrs,
		DeprecationMessage: deprecated,
	}
}

func dataSourceAttributes(a *model.Attr, top bool) map[string]dschema.Attribute {
	out := map[string]dschema.Attribute{}
	for _, c := range a.Attrs {
		out[c.Name] = dataSourceAttribute(c, top && (c.Name == "id" || c.Name == "name"))
	}
	return out
}

func dataSourceAttribute(a *model.Attr, lookup bool) dschema.Attribute {
	switch a.Type {
	case "list":
		if a.Elem.Type == "object" {
			return dschema.ListNestedAttribute{
				Description: a.Description, Computed: true, Sensitive: a.Sensitive, DeprecationMessage: deprecation(a),
				NestedObject: dschema.NestedAttributeObject{Attributes: dataSourceAttributes(a.Elem, false)},
			}
		}
		return dschema.ListAttribute{Description: a.Description, Computed: true, Sensitive: a.Sensitive, DeprecationMessage: deprecation(a), ElementType: elemType(a.Elem)}
	case "object":
		return dschema.SingleNestedAttribute{Description: a.Description, Computed: true, Sensitive: a.Sensitive, DeprecationMessage: deprecation(a), Attributes: dataSourceAttributes(a, false)}
	}
	return dataSourceScalar(a, lookup)
}

func dataSourceScalar(a *model.Attr, lookup bool) dschema.Attribute {
	switch a.Type {
	case "string":
		return dschema.StringAttribute{Description: a.Description, Optional: lookup, Computed: true, Sensitive: a.Sensitive, DeprecationMessage: deprecation(a)}
	case "integer":
		return dschema.Int64Attribute{Description: a.Description, Computed: true, Sensitive: a.Sensitive, DeprecationMessage: deprecation(a)}
	case "boolean":
		return dschema.BoolAttribute{Description: a.Description, Computed: true, Sensitive: a.Sensitive, DeprecationMessage: deprecation(a)}
	}
	return dschema.Float64Attribute{Description: a.Description, Computed: true, Sensitive: a.Sensitive, DeprecationMessage: deprecation(a)}
}
