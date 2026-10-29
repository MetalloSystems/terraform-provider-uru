resource "uru_network" "app" {
  name        = "app"
  kind        = "overlay"
  cidr        = "10.20.0.0/24"
  dns_servers = ["10.20.0.53"]
}
