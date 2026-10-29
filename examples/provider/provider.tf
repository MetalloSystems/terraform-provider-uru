terraform {
  required_providers {
    uru = {
      source = "registry.metallo.systems/metallo/uru"
    }
  }
}

# The client ID and secret of a service account. Leave them out to take
# URU_URL, URU_CLIENT_ID and URU_CLIENT_SECRET from the environment.
provider "uru" {
  endpoint      = "https://uru.example.com"
  client_id     = var.uru_client_id
  client_secret = var.uru_client_secret
}

variable "uru_client_id" {
  type = string
}

variable "uru_client_secret" {
  type      = string
  sensitive = true
}
