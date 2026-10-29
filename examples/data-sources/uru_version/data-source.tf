data "uru_version" "current" {}

output "uru_version" {
  value = data.uru_version.current.version
}
