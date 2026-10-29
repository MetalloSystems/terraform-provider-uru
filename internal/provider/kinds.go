package provider

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/metallosystems/terraform-provider-uru/internal/apispec"
	"github.com/metallosystems/terraform-provider-uru/internal/model"
)

// definition is the part of a resource the spec does not say: which
// operations create, change, read and delete it, and where the API names one
// field two ways. Everything else, every attribute included, comes from the
// spec.
type definition struct {
	name        string
	description string
	collection  string
	// idField is the read's field holding the id.
	idField string
	// createRef is the field of an accepted create's task reference that
	// names the new resource.
	createRef   string
	deleteQuery url.Values
	updates     []operation
	readRenames map[string]string
	sensitive   []string
	// listKeys and required are model.Resource's ListKeys and Required.
	listKeys map[string]string
	required []string
	// ready, when set, tells from a read whether a created resource can be
	// used yet. A create waits for it, so what depends on the resource in
	// the same apply does not find it unusable.
	ready func(data any) bool
}

// operation is a request that changes some of a resource's attributes. Its
// path names the resource as {id}. A full operation replaces what it is sent
// rather than changing it, so it is sent every field it carries.
type operation struct {
	method, path string
	renames      map[string]string
	full         bool
}

var definitions = []definition{
	{
		name: "vm",
		description: "A virtual machine. Creating, changing and deleting one waits for its task, and a failed task fails the apply. " +
			"Deleting one deletes its disks too, a disk it took over through volume_id included. Each disk is told apart by its serial, " +
			"and each NIC keeps its port while it stays on the same network.",
		collection:  "/vms",
		idField:     "uuid",
		createRef:   "vm_id",
		deleteQuery: url.Values{"delete_disks": {"true"}},
		updates: []operation{
			// A reconfigure replaces the VM's disks and NICs with the lists it is sent.
			{method: http.MethodPatch, path: "/vms/{id}", full: true},
			{method: http.MethodPatch, path: "/vms/{id}/name"},
			{method: http.MethodPatch, path: "/vms/{id}/folder"},
			{method: http.MethodPut, path: "/vms/{id}/ha", renames: map[string]string{"restart_priority": "ha_restart_priority"}},
		},
		readRenames: map[string]string{"nested_virt": "nested_virtualization"},
		// Uru pairs a reconfigure's disks with the VM's by serial and its NICs
		// by port, and a NIC keeps its port only on the same network.
		listKeys: map[string]string{"disks": "serial", "interfaces": "network_id"},
		required: []string{"disks.serial"},
	},
	{
		name:        "network",
		description: "A virtual network: an overlay network, or a VLAN network on an uplink.",
		collection:  "/networks",
		idField:     "uuid",
		updates:     []operation{{method: http.MethodPatch, path: "/networks/{id}"}},
		readRenames: map[string]string{"dhcp_enabled": "enable_dhcp"},
	},
	{
		name:        "router",
		description: "A virtual router.",
		collection:  "/routers",
		idField:     "uuid",
		updates:     []operation{{method: http.MethodPatch, path: "/routers/{id}/name"}},
	},
	{
		name:        "security_group",
		description: "A security group.",
		collection:  "/security-groups",
		idField:     "uuid",
		updates:     []operation{{method: http.MethodPatch, path: "/security-groups/{id}"}},
	},
	{
		name:        "datastore",
		description: "A datastore. Creating and deleting one that is built on a node's disks waits for its task, and a failed task fails the apply.",
		collection:  "/datastores",
		idField:     "id",
		createRef:   "datastore_id",
		updates: []operation{
			{method: http.MethodPatch, path: "/datastores/{id}"},
			{method: http.MethodPatch, path: "/datastores/{id}/name"},
			{method: http.MethodPatch, path: "/datastores/{id}/folder"},
		},
		sensitive: []string{"ceph_secret"},
		ready:     reportedByEveryNode,
	},
	{
		name:        "folder",
		description: "A folder of VMs or of datastores.",
		collection:  "/folders",
		idField:     "id",
		updates: []operation{
			{method: http.MethodPatch, path: "/folders/{id}"},
			{method: http.MethodPatch, path: "/folders/{id}/parent"},
		},
	},
}

// reportedByEveryNode reports whether every node of a datastore said whether
// it can serve it. Until a node has, no VM disk is placed there.
func reportedByEveryNode(data any) bool {
	m, _ := data.(map[string]any)
	nodes, _ := m["nodes"].([]any)
	for _, n := range nodes {
		if node, _ := n.(map[string]any); node["state"] == "unreported" {
			return false
		}
	}
	return true
}

// kind is a definition with what the spec says about it.
type kind struct {
	def        definition
	root       *model.Attr
	createReq  model.Source
	updateReqs []model.Source
	// deprecatedOp and deprecatedLookup name a deprecated operation the
	// resource and the data source need, empty when there is none.
	deprecatedOp, deprecatedLookup string
}

func (k *kind) typeName() string { return "uru_" + k.def.name }

func (k *kind) item() string { return k.def.collection + "/{id}" }

func buildKinds(doc []byte, defs []definition) ([]*kind, error) {
	s, err := apispec.Parse(doc)
	if err != nil {
		return nil, err
	}
	var out []*kind
	for _, d := range defs {
		k, err := buildKind(s, d)
		if err != nil {
			return nil, fmt.Errorf("uru_%s: %w", d.name, err)
		}
		out = append(out, k)
	}
	return out, nil
}

func buildKind(s *apispec.Spec, d definition) (*kind, error) {
	k := &kind{def: d}
	create, err := s.Request(http.MethodPost, d.collection)
	if err != nil {
		return nil, err
	}
	k.createReq = model.Source{Schema: create, Deprecated: s.Deprecated(http.MethodPost, d.collection)}
	for _, op := range d.updates {
		body, err := s.Request(op.method, op.path)
		if err != nil {
			return nil, err
		}
		k.updateReqs = append(k.updateReqs, model.Source{Schema: body, Renames: op.renames, Deprecated: s.Deprecated(op.method, op.path)})
	}
	read, err := s.Data(http.MethodGet, k.item(), "200")
	if err != nil {
		return nil, err
	}
	sensitive := map[string]bool{}
	for _, name := range d.sensitive {
		sensitive[name] = true
	}
	k.deprecatedOp = firstDeprecated(s, [][2]string{
		{http.MethodPost, d.collection}, {http.MethodGet, k.item()}, {http.MethodDelete, k.item()},
	})
	k.deprecatedLookup = firstDeprecated(s, [][2]string{{http.MethodGet, k.item()}, {http.MethodGet, d.collection}})
	k.root = model.Build(model.Resource{
		ID: d.idField, Create: k.createReq, Updates: k.updateReqs, Read: read, ReadRenames: d.readRenames, Sensitive: sensitive,
		ListKeys: d.listKeys, Required: d.required,
	})
	return k, nil
}

// firstDeprecated is the first of ops the spec deprecates, as "METHOD path",
// or empty. An update is left out: the resource stays without it, and what
// only that update writes is deprecated instead (model.Build).
func firstDeprecated(s *apispec.Spec, ops [][2]string) string {
	for _, op := range ops {
		if s.Deprecated(op[0], op[1]) {
			return op[0] + " " + op[1]
		}
	}
	return ""
}

// replaces is the write-only create-only fields plan changes from one value
// to another. Such a field has no attribute plan modifier: Uru never reads it
// back, so an import leaves it null, and setting it then, or removing it from
// the configuration, only records that.
func (k *kind) replaces(plan, state tftypes.Value) path.Paths {
	var out path.Paths
	for _, a := range k.root.Attrs {
		if a.Replace && !a.Read && changesValue(model.Get(plan, a.Name), model.Get(state, a.Name)) {
			out = append(out, path.Root(a.Name))
		}
	}
	return out
}

func changesValue(plan, state tftypes.Value) bool {
	return !plan.IsNull() && !state.IsNull() && !plan.Equal(state)
}
