package provider

import (
	"errors"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func thingFactories(t *testing.T) map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"uru": providerserver.NewProtocol6WithError(&uruProvider{version: "test", kinds: []*kind{thingKind(t)}}),
	}
}

func thingConfig(url, body string) string {
	return fmt.Sprintf(`
provider "uru" {
  endpoint      = %q
  client_id     = "ci"
  client_secret = "s3cret"
}

%s
`, url, body)
}

func noThingsLeft(f *fakeThings) resource.TestCheckFunc {
	return func(*terraform.State) error {
		f.mu.Lock()
		defer f.mu.Unlock()
		if len(f.things) != 0 {
			return fmt.Errorf("%d things left after destroy", len(f.things))
		}
		return nil
	}
}

func TestThingIsCreatedChangedImportedReadAndDestroyed(t *testing.T) {
	f := newFakeThings()
	f.async = true
	url := f.url(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: thingFactories(t),
		CheckDestroy:             noThingsLeft(f),
		Steps: []resource.TestStep{
			{
				Config: thingConfig(url, `
resource "uru_thing" "a" {
  name  = "box"
  size  = 3
  label = "blue"
  token = "t0k"
}`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("uru_thing.a", "id", "th-1"),
					resource.TestCheckResourceAttr("uru_thing.a", "name", "box"),
					resource.TestCheckResourceAttr("uru_thing.a", "size", "3"),
					resource.TestCheckResourceAttr("uru_thing.a", "label", "blue"),
					resource.TestCheckResourceAttr("uru_thing.a", "state", "ready"),
					resource.TestCheckResourceAttr("uru_thing.a", "tags.#", "0"),
				),
			},
			{
				Config: thingConfig(url, `
resource "uru_thing" "a" {
  name  = "crate"
  size  = 4
  label = "blue"
  token = "t0k"
  tags  = ["x"]
}

data "uru_thing" "by_name" {
  name = uru_thing.a.name
}

data "uru_thing" "by_id" {
  id = uru_thing.a.id
}`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("uru_thing.a", "id", "th-1"),
					resource.TestCheckResourceAttr("uru_thing.a", "name", "crate"),
					resource.TestCheckResourceAttr("uru_thing.a", "size", "4"),
					resource.TestCheckResourceAttr("uru_thing.a", "tags.0", "x"),
					resource.TestCheckResourceAttr("data.uru_thing.by_name", "id", "th-1"),
					resource.TestCheckResourceAttr("data.uru_thing.by_name", "size", "4"),
					resource.TestCheckResourceAttr("data.uru_thing.by_id", "name", "crate"),
					resource.TestCheckNoResourceAttr("data.uru_thing.by_id", "token"),
				),
			},
			{
				ResourceName:            "uru_thing.a",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"token"},
			},
		},
	})
}

func TestChangingAFieldOnlyTheCreateSetsReplacesTheThing(t *testing.T) {
	f := newFakeThings()
	url := f.url(t)
	cfg := func(zone string) string {
		return thingConfig(url, `resource "uru_thing" "a" {
  name = "box"
  zone = "`+zone+`"
}`)
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: thingFactories(t),
		Steps: []resource.TestStep{
			{Config: cfg("eu"), Check: resource.TestCheckResourceAttr("uru_thing.a", "id", "th-1")},
			{Config: cfg("us"), Check: resource.TestCheckResourceAttr("uru_thing.a", "id", "th-2")},
		},
	})
}

func TestAFailedTaskFailsTheApply(t *testing.T) {
	f := newFakeThings()
	f.async, f.failTask = true, "no node fits"
	url := f.url(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: thingFactories(t),
		Steps: []resource.TestStep{{
			Config:      thingConfig(url, `resource "uru_thing" "a" { name = "box" }`),
			ExpectError: regexp.MustCompile(`(?s)Cannot create uru_thing.*task task-1 failed: no node fits`),
		}},
	})
}

func TestAThingDeletedOutsideTerraformIsCreatedAgain(t *testing.T) {
	f := newFakeThings()
	url := f.url(t)
	cfg := thingConfig(url, `resource "uru_thing" "a" { name = "box" }`)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: thingFactories(t),
		Steps: []resource.TestStep{
			{Config: cfg},
			{
				PreConfig: func() {
					f.mu.Lock()
					delete(f.things, "th-1")
					f.mu.Unlock()
				},
				Config: cfg,
				Check:  resource.TestCheckResourceAttr("uru_thing.a", "id", "th-2"),
			},
		},
	})
}

func TestADataSourceNeedsExactlyOneOfIDAndName(t *testing.T) {
	f := newFakeThings()
	url := f.url(t)
	for _, body := range []string{`data "uru_thing" "x" {}`, `data "uru_thing" "x" {
  id   = "th-1"
  name = "box"
}`} {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: thingFactories(t),
			Steps: []resource.TestStep{{
				Config:      thingConfig(url, body),
				ExpectError: regexp.MustCompile(`Give exactly one of id and name`),
			}},
		})
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: thingFactories(t),
		Steps: []resource.TestStep{{
			Config:      thingConfig(url, `data "uru_thing" "x" { name = "pallet" }`),
			ExpectError: regexp.MustCompile(`(?s)Cannot read uru_thing.*no uru_thing is named "pallet"`),
		}},
	})
}

func TestTheProviderServesEveryKind(t *testing.T) {
	p := New("test")().(*uruProvider)
	if got := len(p.Resources(t.Context())); got != len(definitions) {
		t.Fatalf("%d resources, want %d", got, len(definitions))
	}
	if got := len(p.DataSources(t.Context())); got != len(definitions)+1 {
		t.Fatalf("%d data sources, want %d and uru_version", got, len(definitions)+1)
	}
}

func TestReportShowsWarningsAndTheError(t *testing.T) {
	r := &kindResource{k: thingKind(t)}
	var diags diag.Diagnostics
	r.report(&diags, "change", []string{"applies at restart"}, errors.New("node gone"))
	if diags.WarningsCount() != 1 || diags.Warnings()[0].Summary() != "Uru finished the uru_thing change with a warning" || diags.Warnings()[0].Detail() != "applies at restart" {
		t.Fatalf("warnings = %v", diags.Warnings())
	}
	if diags.ErrorsCount() != 1 || diags.Errors()[0].Summary() != "Cannot change uru_thing" || diags.Errors()[0].Detail() != "node gone" {
		t.Fatalf("errors = %v", diags.Errors())
	}
}

func TestReadKeepsTheStateWhenTheAPIFails(t *testing.T) {
	k := thingKind(t)
	f := newFakeThings()
	c := f.serve(t)
	state, _, err := k.create(t.Context(), c, createPlan(k))
	if err != nil {
		t.Fatal(err)
	}
	f.broken = "/things/th-1"
	r := &kindResource{k: k, client: c}
	s := resourceSchema(k)
	resp := &fwresource.ReadResponse{State: tfsdk.State{Raw: state, Schema: s}}
	r.Read(t.Context(), fwresource.ReadRequest{State: tfsdk.State{Raw: state, Schema: s}}, resp)
	if !resp.Diagnostics.HasError() || !resp.State.Raw.Equal(state) {
		t.Fatalf("diags %v, state %s", resp.Diagnostics, resp.State.Raw)
	}
}

func TestNewPanicsOnASpecWithoutItsResources(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("want a panic")
		}
	}()
	newProvider("test", []byte(`{"paths": {}}`))
}

// An import cannot read back a field only the create takes, so it is null in
// the imported state. Setting it in the configuration then records it, with
// no call to Uru, and never replaces the resource.
func TestAnImportedThingIsNotReplacedForAFieldTheReadNeverReturns(t *testing.T) {
	f := newFakeThings()
	url := f.url(t)
	thing := func(token string) string {
		return `resource "uru_thing" "a" {
  name  = "box"
  token = "` + token + `"
}`
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: thingFactories(t),
		Steps: []resource.TestStep{
			{Config: thingConfig(url, thing("t0k"))},
			{Config: thingConfig(url, `removed {
  from = uru_thing.a
  lifecycle {
    destroy = false
  }
}`)},
			{
				Config: thingConfig(url, `import {
  to = uru_thing.a
  id = "th-1"
}
`+thing("t0k")),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("uru_thing.a", plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("uru_thing.a", "id", "th-1"),
					resource.TestCheckResourceAttr("uru_thing.a", "token", "t0k"),
				),
			},
			{
				Config: thingConfig(url, thing("other")),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("uru_thing.a", plancheck.ResourceActionReplace),
				}},
			},
		},
	})
}
