// Package provider is the Terraform provider for Uru: its configuration, and
// the resources and data sources it serves.
package provider

import (
	"context"
	"fmt"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/metallosystems/terraform-provider-uru/internal/uru"
)

type uruProvider struct {
	version string
}

type providerModel struct {
	Endpoint     types.String `tfsdk:"endpoint"`
	ClientID     types.String `tfsdk:"client_id"`
	ClientSecret types.String `tfsdk:"client_secret"`
}

type settings struct {
	endpoint     string
	clientID     string
	clientSecret string
}

// New returns the provider of a build: version is the release it was built as.
func New(version string) func() provider.Provider {
	return func() provider.Provider { return &uruProvider{version: version} }
}

func (p *uruProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "uru"
	resp.Version = p.version
}

func (p *uruProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages Uru resources. Signs in as a service account with the client credentials grant.",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				Description: "The control plane's address, such as https://uru.example.com. Defaults to URU_URL.",
				Optional:    true,
			},
			"client_id": schema.StringAttribute{
				Description: "The service account's client ID. Defaults to URU_CLIENT_ID.",
				Optional:    true,
			},
			"client_secret": schema.StringAttribute{
				Description: "The service account's client secret. Defaults to URU_CLIENT_SECRET.",
				Optional:    true,
				Sensitive:   true,
			},
		},
	}
}

func (p *uruProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var m providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	s, diags := resolve(m, os.Getenv)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := uru.New(ctx, s.endpoint, s.clientID, s.clientSecret)
	if err != nil {
		resp.Diagnostics.AddError("Cannot sign in to Uru", err.Error())
		return
	}
	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *uruProvider) Resources(context.Context) []func() resource.Resource {
	return nil
}

func (p *uruProvider) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{newVersionDataSource}
}

// resolve takes each setting from the provider block, else from its
// environment variable.
func resolve(m providerModel, getenv func(string) string) (settings, diag.Diagnostics) {
	var diags diag.Diagnostics
	pick := func(attr string, v types.String, envVar string) string {
		if v.IsUnknown() {
			diags.AddAttributeError(path.Root(attr), "Unknown provider setting",
				attr+" depends on a value Terraform does not know until apply: the provider needs it to plan")
			return ""
		}
		if s := v.ValueString(); s != "" {
			return s
		}
		s := getenv(envVar)
		if s == "" {
			diags.AddAttributeError(path.Root(attr), "Missing provider setting",
				fmt.Sprintf("%s is not set: set it in the provider block or in %s", attr, envVar))
		}
		return s
	}
	s := settings{
		endpoint:     pick("endpoint", m.Endpoint, "URU_URL"),
		clientID:     pick("client_id", m.ClientID, "URU_CLIENT_ID"),
		clientSecret: pick("client_secret", m.ClientSecret, "URU_CLIENT_SECRET"),
	}
	return s, diags
}
