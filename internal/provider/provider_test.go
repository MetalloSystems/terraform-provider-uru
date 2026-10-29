package provider

import (
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func env(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

func TestResolveTakesAttributesOverEnvironment(t *testing.T) {
	m := providerModel{
		Endpoint:      types.StringValue("https://a.example"),
		ClientID:      types.StringValue("id-a"),
		ClientSecret:  types.StringValue("secret-a"),
		CACertificate: types.StringValue("ca-a"),
	}
	got, diags := resolve(m, env(map[string]string{
		"URU_URL": "https://b.example", "URU_CLIENT_ID": "id-b", "URU_CLIENT_SECRET": "secret-b", "URU_CA_CERTIFICATE": "ca-b",
	}))
	if diags.HasError() {
		t.Fatalf("diags: %v", diags)
	}
	want := settings{endpoint: "https://a.example", clientID: "id-a", clientSecret: "secret-a", caCertificate: "ca-a"}
	if got != want {
		t.Fatalf("resolve = %+v, want %+v", got, want)
	}
}

func TestResolveFallsBackToEnvironment(t *testing.T) {
	m := providerModel{Endpoint: types.StringNull(), ClientID: types.StringNull(), ClientSecret: types.StringNull(), CACertificate: types.StringNull()}
	got, diags := resolve(m, env(map[string]string{
		"URU_URL": "https://b.example", "URU_CLIENT_ID": "id-b", "URU_CLIENT_SECRET": "secret-b", "URU_CA_CERTIFICATE": "ca-b",
	}))
	if diags.HasError() {
		t.Fatalf("diags: %v", diags)
	}
	want := settings{endpoint: "https://b.example", clientID: "id-b", clientSecret: "secret-b", caCertificate: "ca-b"}
	if got != want {
		t.Fatalf("resolve = %+v, want %+v", got, want)
	}
}

func TestResolveNamesEachMissingSetting(t *testing.T) {
	m := providerModel{Endpoint: types.StringNull(), ClientID: types.StringValue(""), ClientSecret: types.StringNull()}
	_, diags := resolve(m, env(nil))
	if diags.ErrorsCount() != 3 {
		t.Fatalf("got %d errors, want 3: %v", diags.ErrorsCount(), diags)
	}
	for i, want := range []string{"endpoint is not set: set it in the provider block or in URU_URL",
		"client_id is not set: set it in the provider block or in URU_CLIENT_ID",
		"client_secret is not set: set it in the provider block or in URU_CLIENT_SECRET"} {
		if got := diags.Errors()[i].Detail(); got != want {
			t.Errorf("error %d = %q, want %q", i, got, want)
		}
	}
}

func TestResolveRefusesAnUnknownValue(t *testing.T) {
	m := providerModel{Endpoint: types.StringUnknown(), ClientID: types.StringValue("id"), ClientSecret: types.StringValue("s")}
	_, diags := resolve(m, env(map[string]string{"URU_URL": "https://b.example"}))
	if diags.ErrorsCount() != 1 {
		t.Fatalf("got %d errors, want 1: %v", diags.ErrorsCount(), diags)
	}
	if got := diags.Errors()[0].Detail(); got != "endpoint depends on a value Terraform does not know until apply: the provider needs it to plan" {
		t.Fatalf("detail = %q", got)
	}
}

// control is a fake control plane: the token endpoint for client "ci" with
// secret "s3cret", and GET /api/v1/version for the token it hands out.
func control(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/oauth2/token":
			if id, secret, _ := r.BasicAuth(); id != "ci" || secret != "s3cret" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"invalid_client"}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"tok","token_type":"Bearer","expires_in":3600}`))
		case r.URL.Path == "/api/v1/version" && r.Header.Get("Authorization") == "Bearer tok":
			_, _ = w.Write([]byte(`{"data":{"version":"0.6.0","build":20261029120000,"commit":"abc123"}}`))
		case r.URL.Path == "/api/v1/version":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"forbidden"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

var factories = map[string]func() (tfprotov6.ProviderServer, error){
	"uru": providerserver.NewProtocol6WithError(New("test")()),
}

func config(endpoint, secret string) string {
	return `
provider "uru" {
  endpoint      = "` + endpoint + `"
  client_id     = "ci"
  client_secret = "` + secret + `"
}

data "uru_version" "this" {}
`
}

func TestVersionDataSourceReadsTheControlPlane(t *testing.T) {
	srv := control(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: config(srv.URL, "s3cret"),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.uru_version.this", "version", "0.6.0"),
				resource.TestCheckResourceAttr("data.uru_version.this", "build", "20261029120000"),
				resource.TestCheckResourceAttr("data.uru_version.this", "commit", "abc123"),
			),
		}},
	})
}

func TestProviderSignsInFromTheEnvironment(t *testing.T) {
	srv := control(t)
	t.Setenv("URU_URL", srv.URL)
	t.Setenv("URU_CLIENT_ID", "ci")
	t.Setenv("URU_CLIENT_SECRET", "s3cret")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: `data "uru_version" "this" {}`,
			Check:  resource.TestCheckResourceAttr("data.uru_version.this", "version", "0.6.0"),
		}},
	})
}

func TestProviderReportsRefusedCredentials(t *testing.T) {
	srv := control(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      config(srv.URL, "wrong"),
			ExpectError: regexp.MustCompile(`(?s)Cannot sign in to Uru.*sign in to ` + regexp.QuoteMeta(srv.URL) + ` as ci`),
		}},
	})
}

func TestProviderReportsMissingSettingsWithoutSigningIn(t *testing.T) {
	tokens := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		tokens++
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("URU_URL", srv.URL)
	t.Setenv("URU_CLIENT_ID", "")
	t.Setenv("URU_CLIENT_SECRET", "")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      `data "uru_version" "this" {}`,
			ExpectError: regexp.MustCompile(`client_id is not set`),
		}},
	})
	if tokens != 0 {
		t.Fatalf("the provider asked for %d tokens with settings missing, want none", tokens)
	}
}

func TestVersionDataSourceReportsAnAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth2/token" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"other","token_type":"Bearer","expires_in":3600}`))
			return
		}
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":"no role"}`))
	}))
	t.Cleanup(srv.Close)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      config(srv.URL, "s3cret"),
			ExpectError: regexp.MustCompile(`(?s)Cannot read the Uru version.*GET /api/v1/version: 403: no role`),
		}},
	})
}

func TestProviderReportsItsNameAndVersion(t *testing.T) {
	var resp provider.MetadataResponse
	New("1.2.3")().Metadata(t.Context(), provider.MetadataRequest{}, &resp)
	if resp.TypeName != "uru" || resp.Version != "1.2.3" {
		t.Fatalf("metadata = %+v, want uru 1.2.3", resp)
	}
}

func TestSchemasDescribeEveryAttribute(t *testing.T) {
	var presp provider.SchemaResponse
	New("test")().Schema(t.Context(), provider.SchemaRequest{}, &presp)
	if presp.Schema.Description == "" {
		t.Error("the provider has no description")
	}
	for name, a := range presp.Schema.Attributes {
		if a.GetDescription() == "" || !a.IsOptional() {
			t.Errorf("provider attribute %s: description %q, optional %v", name, a.GetDescription(), a.IsOptional())
		}
		if a.IsSensitive() != (name == "client_secret") {
			t.Errorf("provider attribute %s: sensitive %v", name, a.IsSensitive())
		}
	}

	var dresp datasource.SchemaResponse
	newVersionDataSource().Schema(t.Context(), datasource.SchemaRequest{}, &dresp)
	if dresp.Schema.Description == "" {
		t.Error("uru_version has no description")
	}
	for name, a := range dresp.Schema.Attributes {
		if a.GetDescription() == "" {
			t.Errorf("uru_version attribute %s has no description", name)
		}
	}
}

func TestResolveLeavesTheCACertificateOptional(t *testing.T) {
	m := providerModel{
		Endpoint: types.StringValue("https://a.example"), ClientID: types.StringValue("id"),
		ClientSecret: types.StringValue("s"), CACertificate: types.StringNull(),
	}
	got, diags := resolve(m, env(nil))
	if diags.HasError() {
		t.Fatalf("diags: %v", diags)
	}
	if got.caCertificate != "" {
		t.Fatalf("caCertificate = %q, want empty", got.caCertificate)
	}
}

func TestResolveRefusesAnUnknownCACertificate(t *testing.T) {
	m := providerModel{
		Endpoint: types.StringValue("https://a.example"), ClientID: types.StringValue("id"),
		ClientSecret: types.StringValue("s"), CACertificate: types.StringUnknown(),
	}
	_, diags := resolve(m, env(nil))
	if diags.ErrorsCount() != 1 || !strings.HasPrefix(diags.Errors()[0].Detail(), "ca_certificate depends on a value") {
		t.Fatalf("diags = %v, want one unknown-value error for ca_certificate", diags)
	}
}

func TestProviderTrustsTheConfiguredCA(t *testing.T) {
	srv := httptest.NewTLSServer(control(t).Config.Handler)
	t.Cleanup(srv.Close)
	ca := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: `
provider "uru" {
  endpoint       = "` + srv.URL + `"
  client_id      = "ci"
  client_secret  = "s3cret"
  ca_certificate = <<-EOT
` + string(ca) + `EOT
}

data "uru_version" "this" {}
`,
			Check: resource.TestCheckResourceAttr("data.uru_version.this", "version", "0.6.0"),
		}},
	})
}

func TestProviderReportsACACertificateThatIsNotPEM(t *testing.T) {
	srv := control(t)
	t.Setenv("URU_CA_CERTIFICATE", "not a certificate")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      config(srv.URL, "s3cret"),
			ExpectError: regexp.MustCompile(`Cannot sign in to Uru(.|\n)*holds no PEM certificate`),
		}},
	})
}
