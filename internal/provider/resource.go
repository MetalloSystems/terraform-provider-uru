package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/metallosystems/terraform-provider-uru/internal/model"
	"github.com/metallosystems/terraform-provider-uru/internal/uru"
)

// kindResource is the Terraform resource of a kind.
type kindResource struct {
	k      *kind
	client *uru.Client
}

var (
	_ resource.ResourceWithConfigure   = (*kindResource)(nil)
	_ resource.ResourceWithImportState = (*kindResource)(nil)
	_ resource.ResourceWithModifyPlan  = (*kindResource)(nil)
)

func (r *kindResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + r.k.def.name
}

func (r *kindResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = resourceSchema(r.k)
}

func (r *kindResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if client, ok := req.ProviderData.(*uru.Client); ok {
		r.client = client
	}
}

func (r *kindResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	state, warnings, err := r.k.create(ctx, r.client, req.Plan.Raw)
	r.report(&resp.Diagnostics, "create", warnings, err)
	if !state.IsNull() {
		resp.State.Raw = state
	}
}

func (r *kindResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// A resource that is gone reads as null, which removes it from the state.
	state, _, err := r.k.read(ctx, r.client, stringOf(req.State.Raw, "id"), req.State.Raw)
	r.report(&resp.Diagnostics, "read", nil, err)
	if err == nil {
		resp.State.Raw = state
	}
}

func (r *kindResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	state, warnings, err := r.k.update(ctx, r.client, stringOf(req.State.Raw, "id"), req.Plan.Raw, req.State.Raw)
	r.report(&resp.Diagnostics, "change", warnings, err)
	resp.State.Raw = state
}

func (r *kindResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	r.report(&resp.Diagnostics, "delete", nil, r.k.delete(ctx, r.client, stringOf(req.State.Raw, "id")))
}

func (r *kindResource) ModifyPlan(_ context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if !req.Plan.Raw.IsNull() {
		resp.RequiresReplace = r.k.replaces(req.Plan.Raw, req.State.Raw)
	}
}

func (r *kindResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// report adds what a task warned of, and the error.
func (r *kindResource) report(diags *diag.Diagnostics, verb string, warnings []string, err error) {
	for _, w := range warnings {
		diags.AddWarning("Uru finished the "+r.k.typeName()+" "+verb+" with a warning", w)
	}
	if err != nil {
		diags.AddError("Cannot "+verb+" "+r.k.typeName(), err.Error())
	}
}

// stringOf is a string attribute of an object, empty when it is null.
func stringOf(v tftypes.Value, name string) string {
	var s string
	_ = model.Get(v, name).As(&s)
	return s
}
