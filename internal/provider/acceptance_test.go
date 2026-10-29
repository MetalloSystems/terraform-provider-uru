package provider

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The TestAcc tests run against a real control plane, only with TF_ACC=1 and
// URU_URL, URU_CLIENT_ID and URU_CLIENT_SECRET naming a service account that
// has a role (scripts/acceptance.sh).
func accPreCheck(t *testing.T) {
	for _, k := range []string{"URU_URL", "URU_CLIENT_ID", "URU_CLIENT_SECRET"} {
		if os.Getenv(k) == "" {
			t.Fatalf("%s must be set for an acceptance test", k)
		}
	}
}

func TestAccVersionDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { accPreCheck(t) },
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: `data "uru_version" "this" {}`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrSet("data.uru_version.this", "version"),
				resource.TestCheckResourceAttrSet("data.uru_version.this", "build"),
			),
		}},
	})
}
