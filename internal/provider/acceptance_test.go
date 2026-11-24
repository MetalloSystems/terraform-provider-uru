package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/metallosystems/terraform-provider-uru/internal/uru"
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

// accCluster is the id of the control plane's first cluster, which a folder
// needs. It skips the test where acceptance tests do not run.
func accCluster(t *testing.T) string {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests run with TF_ACC=1")
	}
	accPreCheck(t)
	c, err := uru.New(t.Context(), uru.Config{
		Endpoint: os.Getenv("URU_URL"), ClientID: os.Getenv("URU_CLIENT_ID"), ClientSecret: os.Getenv("URU_CLIENT_SECRET"),
	})
	if err != nil {
		t.Fatal(err)
	}
	res, err := c.Call(t.Context(), http.MethodGet, "/clusters", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	var clusters []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(res.Data, &clusters); err != nil || len(clusters) == 0 {
		t.Fatalf("clusters %s: %v", res.Data, err)
	}
	return clusters[0].ID
}

func accTest(t *testing.T, steps ...resource.TestStep) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { accPreCheck(t) },
		ProtoV6ProviderFactories: factories,
		Steps:                    steps,
	})
}

func importStep(name string, ignore ...string) resource.TestStep {
	return resource.TestStep{ResourceName: name, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: ignore}
}

func TestAccVersionDataSource(t *testing.T) {
	accTest(t, resource.TestStep{
		Config: `data "uru_version" "this" {}`,
		Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttrSet("data.uru_version.this", "version"),
			resource.TestCheckResourceAttrSet("data.uru_version.this", "build"),
		),
	})
}

// folderCluster is a folder's cluster_id argument, where the spec the provider
// is built from still has one: Uru's folders became the fleet's, so a newer
// spec has none, and an older one needs it.
func folderCluster(t *testing.T, cluster string) string {
	t.Helper()
	if builtKinds(t)["folder"].root.Child("cluster_id") == nil {
		return ""
	}
	return fmt.Sprintf("cluster_id    = %q", cluster)
}

func TestAccFolder(t *testing.T) {
	inCluster := folderCluster(t, accCluster(t))
	cfg := func(name string) string {
		return fmt.Sprintf(`
resource "uru_folder" "f" {
  name          = %q
  %s
  resource_type = "vm"
}

data "uru_folder" "f" {
  id = uru_folder.f.id
}`, name, inCluster)
	}
	accTest(t,
		resource.TestStep{Config: cfg("tfacc-folder"), Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("uru_folder.f", "name", "tfacc-folder"),
			resource.TestCheckResourceAttrSet("uru_folder.f", "id"),
			resource.TestCheckResourceAttr("data.uru_folder.f", "name", "tfacc-folder"),
		)},
		resource.TestStep{Config: cfg("tfacc-folder-renamed"), Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("uru_folder.f", "name", "tfacc-folder-renamed"),
			resource.TestCheckResourceAttr("data.uru_folder.f", "name", "tfacc-folder-renamed"),
		)},
		importStep("uru_folder.f"),
	)
}

func TestAccSecurityGroup(t *testing.T) {
	accCluster(t)
	cfg := func(name, description string) string {
		return fmt.Sprintf(`
resource "uru_security_group" "sg" {
  name        = %q
  description = %q
}

data "uru_security_group" "sg" {
  name = uru_security_group.sg.name
}`, name, description)
	}
	accTest(t,
		resource.TestStep{Config: cfg("tfacc-sg", "web"), Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("uru_security_group.sg", "description", "web"),
			resource.TestCheckResourceAttrPair("data.uru_security_group.sg", "id", "uru_security_group.sg", "id"),
		)},
		resource.TestStep{Config: cfg("tfacc-sg-2", "web servers"), Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("uru_security_group.sg", "name", "tfacc-sg-2"),
			resource.TestCheckResourceAttr("uru_security_group.sg", "description", "web servers"),
		)},
		importStep("uru_security_group.sg"),
	)
}

func TestAccRouter(t *testing.T) {
	accCluster(t)
	cfg := func(name string) string {
		return fmt.Sprintf(`resource "uru_router" "r" { name = %q }`, name)
	}
	accTest(t,
		resource.TestStep{Config: cfg("tfacc-router"), Check: resource.TestCheckResourceAttr("uru_router.r", "name", "tfacc-router")},
		resource.TestStep{Config: cfg("tfacc-router-2"), Check: resource.TestCheckResourceAttr("uru_router.r", "name", "tfacc-router-2")},
		importStep("uru_router.r"),
	)
}

func TestAccNetwork(t *testing.T) {
	accCluster(t)
	cfg := func(name string, mtu int, dns string) string {
		return fmt.Sprintf(`
resource "uru_network" "n" {
  name        = %q
  kind        = "overlay"
  cidr        = "10.231.0.0/24"
  mtu         = %d
  dns_servers = [%s]
}

data "uru_network" "n" {
  id = uru_network.n.id
}`, name, mtu, dns)
	}
	accTest(t,
		resource.TestStep{Config: cfg("tfacc-net", 1400, ""), Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("uru_network.n", "kind", "overlay"),
			resource.TestCheckResourceAttr("uru_network.n", "mtu", "1400"),
			resource.TestCheckResourceAttr("data.uru_network.n", "cidr", "10.231.0.0/24"),
		)},
		resource.TestStep{Config: cfg("tfacc-net-2", 1450, `"10.231.0.53"`), Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("uru_network.n", "name", "tfacc-net-2"),
			resource.TestCheckResourceAttr("uru_network.n", "mtu", "1450"),
			resource.TestCheckResourceAttr("uru_network.n", "dns_servers.0", "10.231.0.53"),
		)},
		importStep("uru_network.n"),
	)
}

func TestAccDatastore(t *testing.T) {
	accCluster(t)
	cfg := func(name string) string {
		return fmt.Sprintf(`
resource "uru_datastore" "d" {
  name   = %q
  type   = "dir"
  config = { path = "/var/lib/uru/tfacc-ds" }
}`, name)
	}
	accTest(t,
		resource.TestStep{Config: cfg("tfacc-ds"), Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("uru_datastore.d", "type", "dir"),
			resource.TestCheckResourceAttr("uru_datastore.d", "config.path", "/var/lib/uru/tfacc-ds"),
		)},
		resource.TestStep{Config: cfg("tfacc-ds-2"), Check: resource.TestCheckResourceAttr("uru_datastore.d", "name", "tfacc-ds-2")},
		// Each node reports mounting the datastore when it gets to it, which
		// can land between the apply and the import.
		importStep("uru_datastore.d", "nodes"),
	)
}

// vmConfig is a VM with a disk on a datastore, a NIC on a network, in a folder,
// all of them made alongside it. inCluster is the folder's folderCluster.
func vmConfig(inCluster, name string, vcpus, memory int, serial string) string {
	return fmt.Sprintf(`
resource "uru_folder" "vms" {
  name          = "tfacc-vms-%[2]s"
  %[1]s
  resource_type = "vm"
}

resource "uru_datastore" "d" {
  name   = "tfacc-vm-ds-%[2]s"
  type   = "dir"
  config = { path = "/var/lib/uru/tfacc-vm-ds-%[2]s" }
}

resource "uru_network" "n" {
  name = "tfacc-vm-net-%[2]s"
  kind = "overlay"
  cidr = "10.232.0.0/24"
}

resource "uru_vm" "v" {
  name      = %[2]q
  vcpus     = %[3]d
  memory_mb = %[4]d
  folder_id = uru_folder.vms.id
  disks = [{
    type         = "volume"
    datastore_id = uru_datastore.d.id
    size_gb      = 1
    serial       = %[5]q
  }]
  interfaces = [{ network_id = uru_network.n.id }]
}`, inCluster, name, vcpus, memory, serial)
}

func TestAccVM(t *testing.T) {
	inCluster := folderCluster(t, accCluster(t))
	accTest(t,
		resource.TestStep{Config: vmConfig(inCluster, "tfacc-vm", 1, 512, "disk0"), Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("uru_vm.v", "vcpus", "1"),
			resource.TestCheckResourceAttr("uru_vm.v", "status", "stopped"),
			resource.TestCheckResourceAttrPair("uru_vm.v", "folder_id", "uru_folder.vms", "id"),
			resource.TestCheckResourceAttr("uru_vm.v", "disks.#", "1"),
			resource.TestCheckResourceAttrPair("uru_vm.v", "interfaces.0.network_id", "uru_network.n", "id"),
		)},
		resource.TestStep{Config: vmConfig(inCluster, "tfacc-vm", 2, 1024, "disk0"), Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("uru_vm.v", "vcpus", "2"),
			resource.TestCheckResourceAttr("uru_vm.v", "memory_mb", "1024"),
		)},
		importStep("uru_vm.v"),
	)
}

func TestAccVMFailedTaskFailsTheApply(t *testing.T) {
	inCluster := folderCluster(t, accCluster(t))
	serial := os.Getenv("URU_ACC_REFUSED_DISK_SERIAL")
	if serial == "" {
		t.Skip("URU_ACC_REFUSED_DISK_SERIAL names a disk serial the control plane's nodes refuse, which only a test control plane has")
	}
	accTest(t, resource.TestStep{
		Config:      vmConfig(inCluster, "tfacc-vm-refused", 1, 512, serial),
		ExpectError: regexp.MustCompile(`(?s)Cannot create uru_vm.*task \S+ failed`),
	})
}

// vmTwoDisksConfig is a VM with the disks and the NIC network given, on a
// datastore and two networks made alongside it.
func vmTwoDisksConfig(disks string, network string) string {
	return `
resource "uru_datastore" "d" {
  name   = "tfacc-ident-ds"
  type   = "dir"
  config = { path = "/var/lib/uru/tfacc-ident-ds" }
}

resource "uru_network" "a" {
  name = "tfacc-ident-net-a"
  kind = "overlay"
  cidr = "10.234.0.0/24"
}

resource "uru_network" "b" {
  name = "tfacc-ident-net-b"
  kind = "overlay"
  cidr = "10.235.0.0/24"
}

resource "uru_vm" "v" {
  name       = "tfacc-ident"
  vcpus      = 1
  memory_mb  = 512
  disks      = [` + disks + `]
  interfaces = [{ network_id = uru_network.` + network + `.id }]
}`
}

func accDisk(serial string, size int) string {
	return fmt.Sprintf(`{
    serial       = %q
    type         = "volume"
    datastore_id = uru_datastore.d.id
    size_gb      = %d
  }`, serial, size)
}

// Uru pairs a VM's disks by serial and its NICs by port, so removing the first
// of two disks keeps the second, and moving the NIC to another network gives
// it a port there.
func TestAccVMKeepsTheDiskItStillHasAndMovesItsNIC(t *testing.T) {
	accCluster(t)
	var keptID, oldPort string
	accTest(t,
		resource.TestStep{
			Config: vmTwoDisksConfig(accDisk("first", 1)+", "+accDisk("second", 2), "a"),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("uru_vm.v", "disks.#", "2"),
				resource.TestCheckResourceAttr("uru_vm.v", "disks.1.serial", "second"),
				func(s *terraform.State) error {
					attrs := s.RootModule().Resources["uru_vm.v"].Primary.Attributes
					keptID, oldPort = attrs["disks.1.id"], attrs["interfaces.0.port_id"]
					return nil
				},
			),
		},
		resource.TestStep{
			Config: vmTwoDisksConfig(accDisk("second", 2), "b"),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("uru_vm.v", "disks.#", "1"),
				resource.TestCheckResourceAttr("uru_vm.v", "disks.0.serial", "second"),
				resource.TestCheckResourceAttr("uru_vm.v", "disks.0.size_gb", "2"),
				resource.TestCheckResourceAttrPair("uru_vm.v", "interfaces.0.network_id", "uru_network.b", "id"),
				func(s *terraform.State) error {
					attrs := s.RootModule().Resources["uru_vm.v"].Primary.Attributes
					if keptID == "" || attrs["disks.0.id"] != keptID {
						return fmt.Errorf("the kept disk is %q, want the second disk %q", attrs["disks.0.id"], keptID)
					}
					if attrs["interfaces.0.port_id"] == oldPort {
						return fmt.Errorf("the NIC kept port %s of the network it left", oldPort)
					}
					return nil
				},
			),
		},
	)
}

// Setting a VM's cluster_id in the configuration after an import must not
// replace the VM. Where the spec reads cluster_id back (Uru names a VM's
// cluster in its record from MetalloSystems/uru#784), the import already holds
// it and the plan changes nothing. Where it does not, the plan only fills it in.
func TestAccImportedVMIsNotReplacedForItsClusterID(t *testing.T) {
	cluster := accCluster(t)
	action := plancheck.ResourceActionUpdate
	if builtKinds(t)["vm"].root.Child("cluster_id").Read {
		action = plancheck.ResourceActionNoop
	}
	vm := fmt.Sprintf(`resource "uru_vm" "v" {
  name       = "tfacc-import"
  vcpus      = 1
  memory_mb  = 512
  cluster_id = %q
}`, cluster)
	accTest(t,
		resource.TestStep{Config: vm},
		resource.TestStep{Config: `removed {
  from = uru_vm.v
  lifecycle {
    destroy = false
  }
}`},
		resource.TestStep{
			Config: `data "uru_vm" "by_name" {
  name = "tfacc-import"
}

import {
  to = uru_vm.v
  id = data.uru_vm.by_name.id
}
` + vm,
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction("uru_vm.v", action),
			}},
			Check: resource.TestCheckResourceAttr("uru_vm.v", "cluster_id", cluster),
		},
	)
}
