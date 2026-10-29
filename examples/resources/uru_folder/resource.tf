variable "cluster_id" {
  type = string
}

resource "uru_folder" "production" {
  name          = "production"
  cluster_id    = var.cluster_id
  resource_type = "vm"
}
