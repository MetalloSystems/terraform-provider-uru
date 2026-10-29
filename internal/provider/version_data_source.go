package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/metallosystems/terraform-provider-uru/internal/uru"
)

type versionDataSource struct {
	client *uru.Client
}

type versionModel struct {
	Version types.String `tfsdk:"version"`
	Build   types.Int64  `tfsdk:"build"`
	Commit  types.String `tfsdk:"commit"`
}

func newVersionDataSource() datasource.DataSource {
	return &versionDataSource{}
}

func (d *versionDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_version"
}

func (d *versionDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The release version of the control plane the provider signed in to.",
		Attributes: map[string]schema.Attribute{
			"version": schema.StringAttribute{
				Description: `The release version, such as "0.6.0". "dev" for an unstamped build.`,
				Computed:    true,
			},
			"build": schema.Int64Attribute{
				Description: "The UTC time the control plane was built, as YYYYMMDDHHMMSS. 0 when unstamped.",
				Computed:    true,
			},
			"commit": schema.StringAttribute{
				Description: "The source commit, empty when the build did not record one.",
				Computed:    true,
			},
		},
	}
}

func (d *versionDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if client, ok := req.ProviderData.(*uru.Client); ok {
		d.client = client
	}
}

func (d *versionDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	v, err := d.client.Version(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Cannot read the Uru version", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, versionModel{
		Version: types.StringValue(v.Version),
		Build:   types.Int64Value(v.Build),
		Commit:  types.StringValue(v.Commit),
	})...)
}
