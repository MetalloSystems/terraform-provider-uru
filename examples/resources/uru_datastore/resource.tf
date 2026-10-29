resource "uru_datastore" "images" {
  name   = "images"
  type   = "nfs"
  config = { server = "nas.example.com", export = "/exports/images" }
}
