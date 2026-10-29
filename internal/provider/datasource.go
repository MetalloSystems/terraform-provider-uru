package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"

	"github.com/metallosystems/terraform-provider-uru/internal/uru"
)

// kindDataSource reads an existing resource of a kind by its id or its name.
type kindDataSource struct {
	k      *kind
	client *uru.Client
}

var _ datasource.DataSourceWithConfigure = (*kindDataSource)(nil)

func (d *kindDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + d.k.def.name
}

func (d *kindDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dataSourceSchema(d.k)
}

func (d *kindDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if client, ok := req.ProviderData.(*uru.Client); ok {
		d.client = client
	}
}

func (d *kindDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	id, name := stringOf(req.Config.Raw, "id"), stringOf(req.Config.Raw, "name")
	if (id == "") == (name == "") {
		resp.Diagnostics.AddError("Give exactly one of id and name", d.k.typeName()+" is read by its id or by its name.")
		return
	}
	state, err := d.k.lookup(ctx, d.client, id, name)
	if err != nil {
		resp.Diagnostics.AddError("Cannot read "+d.k.typeName(), err.Error())
		return
	}
	resp.State.Raw = state
}
