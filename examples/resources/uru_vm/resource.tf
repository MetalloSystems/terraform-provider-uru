data "uru_datastore" "local" {
  name = "local"
}

resource "uru_network" "app" {
  name = "app"
  kind = "overlay"
  cidr = "10.20.0.0/24"
}

resource "uru_vm" "web" {
  name      = "web-1"
  vcpus     = 2
  memory_mb = 2048
  disks = [{
    serial       = "root"
    type         = "volume"
    datastore_id = data.uru_datastore.local.id
    size_gb      = 20
  }]
  interfaces = [{ network_id = uru_network.app.id }]
}
