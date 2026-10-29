# Terraform provider for Uru

[![CI](https://github.com/MetalloSystems/terraform-provider-uru/actions/workflows/ci.yml/badge.svg)](https://github.com/MetalloSystems/terraform-provider-uru/actions/workflows/ci.yml)

Manages Uru with Terraform or OpenTofu. The provider signs in as a Uru service account.

- Each release is built from one Uru release and talks to that release line and its patch releases. Its CHANGELOG entry names the line.
- Resources and data sources: `uru_vm`, `uru_network`, `uru_router`, `uru_security_group`, `uru_datastore` and `uru_folder`, plus the `uru_version` data source.
- Docs (after launch): https://registry.metallo.systems/uru/latest/docs

## Install

Until Metallo launches publicly, `registry.metallo.systems` is private behind Cloudflare Access, so the steps below work once it opens. Until then, see [Install before launch](#install-before-launch).

The provider is served from Metallo's registry, `registry.metallo.systems`, for both `terraform` and `tofu`:

```terraform
terraform {
  required_providers {
    uru = {
      source  = "registry.metallo.systems/metallo/uru"
      version = "X.Y.Z"
    }
  }
}
```

Replace `X.Y.Z` with a version from this repository's releases, then run `terraform init` (or `tofu init`). Terraform downloads the provider and checks its signature before it installs it. Releases are signed with the RSA key `ECB3ED58D882A08BF7732F3471BFBE81E7C5043B`, so `init` reports key ID `71BFBE81E7C5043B`.

### Install before launch

A team member with access to this repository installs a release from its GitHub Release into a local filesystem mirror, which Terraform and OpenTofu read instead of the registry:

```sh
version=X.Y.Z
platform=darwin_arm64   # or linux_amd64, linux_arm64, darwin_amd64, windows_amd64, windows_arm64
dir=~/.terraform.d/plugins/registry.metallo.systems/metallo/uru
gh release download "v$version" -R MetalloSystems/terraform-provider-uru -p "terraform-provider-uru_${version}_$platform.zip" -D "$dir"
```

With the zip there, `terraform init` and `tofu init` find the provider without asking the registry and report it as unauthenticated. The `required_providers` block stays the same. The zip carries no signature check, so take it only from this repository's releases. On Windows, or for another directory, name it in a `provider_installation { filesystem_mirror { path = "..." } }` block in the CLI configuration.

## Create a service account

In the Uru web UI, open Administration, Fleet, Service Accounts and add a service account. Save its client ID and client secret: the secret is shown once. Then give it a role with Edit access in the same list. A new service account can do nothing until it has one.

## Configure the provider

```terraform
provider "uru" {
  endpoint      = "https://uru.example.com"
  client_id     = var.uru_client_id
  client_secret = var.uru_client_secret
}

data "uru_version" "current" {}

output "uru_version" {
  value = data.uru_version.current.version
}
```

A control-plane appliance serves HTTPS with a certificate from a CA of its own, unless it was given a certificate for a DNS name. Then give the provider that CA's certificate, `ca_certificate = file("uru-ca.pem")`, which it trusts instead of the system's roots. Each request gives up after 30 seconds.

Each setting can come from the environment instead: `URU_URL`, `URU_CLIENT_ID`, `URU_CLIENT_SECRET` and `URU_CA_CERTIFICATE` (the PEM itself). A setting in the provider block wins over its variable. The provider signs in with the client credentials grant when Terraform first needs it, fails the plan when the credentials are refused, and fetches a new token before the old one expires.

```sh
export URU_URL=https://uru.example.com URU_CLIENT_ID=... URU_CLIENT_SECRET=...
terraform plan
```

## Resources

Each resource's attributes come from the API spec the provider was built from (`spec/openapi.json`): what its create and update requests take, and what reading it returns. A field Uru adds to the API reaches the provider with the next release, with no change here.

- An attribute the API takes only when the resource is created, such as a network's `cidr`, replaces the resource when it changes. The others change it in place.
- An attribute the API sets when you leave it out, such as a VM's disk `bus`, keeps the value Uru chose.
- A change Uru runs as a task, such as creating, changing or deleting a VM, waits for the task. A failed task fails the apply. A VM or datastore whose create failed stays in the state as tainted, so the next apply replaces it. A task that ends with a warning, such as a change that applies at the VM's next restart, shows it as a Terraform warning.
- Deleting a `uru_vm` deletes its disks too, a disk it took over through `volume_id` included.
- A VM's disks are told apart by their `serial`, which each disk must set, and a NIC keeps its port while it stays on the same network. Removing one disk or NIC keeps the others as they are.
- `terraform import uru_vm.web <id>` imports an existing resource by the id the API and the web UI show. An attribute the API never returns, such as a datastore's `ceph_secret` or a VM's `cluster_id`, stays empty after an import. Setting it in the configuration then, or later removing it, only records that: it does not replace the resource.
- Each data source reads one resource by its `id` or by its `name`. A name must match exactly one.

```terraform
data "uru_datastore" "local" {
  name = "local"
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
}
```

## Supported Uru versions

Each release states in its CHANGELOG entry the Uru versions it supports. Until Uru 2 that is the release line the provider was built from (for example Uru 0.6.x). From Uru 2 on it is the two newest Uru majors, N and N-1. A provider release follows every Uru release, patches of a supported line included. The CHANGELOG entry of each release lists what changed in the API since the previous one.

Uru removes nothing from its API that a release did not deprecate first. When the API deprecates a field, the attribute it becomes warns in `terraform plan` and `terraform validate` wherever a configuration sets it, and the docs mark it Deprecated. An attribute warns the same way when every request that writes it is deprecated, such as a VM's `folder_id` once its folder call is. When the API deprecates an operation a resource needs (its create, read or delete), every use of that resource warns. The same holds for a data source and its read or list. Each deprecation is also listed under Deprecations in the CHANGELOG entry of the release that brings it.

## How a release is made

On each Uru release, Uru pushes its API spec to this repository (`spec/openapi.json` and `spec/VERSION`, on `main` or on `release/X.Y` for a patch of an older line). The release workflow then runs `scripts/release.sh`, which:

1. regenerates `docs/` (`scripts/generate.sh`), validates and runs the tests,
2. adds the CHANGELOG entry, commits it as "Provider X.Y.Z" and tags `vX.Y.Z`,
3. builds the provider for each platform, writes and GPG-signs `SHA256SUMS`, and creates the GitHub Release with them (`scripts/build.sh`, `scripts/sign.sh`, `scripts/github-release.sh`),
4. uploads that release and its docs to `registry.metallo.systems` (`scripts/registry-publish.sh`).

A failed step is rerun with the release workflow's "Run workflow" button. Left empty, it releases `spec/VERSION`, and a version that is already tagged only gets what it lacks of its GitHub Release and registry entry. Once Uru has pushed a newer spec, give the failed version in the `version` field instead: it must be tagged, and gets only its GitHub Release and registry entry.

The signing key must be RSA or DSA: the Terraform Registry refuses ECC keys. The release workflow takes it from the `GPG_PRIVATE_KEY` and `GPG_PASSPHRASE` secrets.

## The registry at registry.metallo.systems

`registry/` is a Cloudflare Worker over an R2 bucket. It serves Terraform's provider registry protocol, which OpenTofu speaks too, and each release's docs at `/uru/<version>/docs` (`latest` for the newest release). The release workflow fills the bucket through R2's S3 API, with an R2 API token that has Object Read and Write on `uru-registry` only: its access key in the `ACCESS_KEY_ID` variable, its secret in the `SECRET_ACCESS_KEY` secret, and `https://<account id>.r2.cloudflarestorage.com` in the `S3_API_ENDPOINT` variable. The `registry` workflow deploys the Worker when `registry/` changes on `main`, with the `CLOUDFLARE_API_TOKEN` secret, whose permissions `.github/workflows/registry.yml` lists, and the org's `CLOUDFLARE_ACCOUNT_ID` secret. Without its credentials a release or a deploy fails: while this repository is private the registry is the only way to install the provider. The docs pages are styled with Metallo's design system, `@metallosystems/design`, which the Worker's build (`npm run build` in `registry/`, run by wrangler) compiles with Tailwind into `registry/dist/`, served as static assets. GitHub Packages serves that package only to a token that can read it, so `wrangler dev` and `wrangler deploy` need `NODE_AUTH_TOKEN`: locally a github.com token with `read:packages`, in the workflows their own `GITHUB_TOKEN`, which needs the package to grant this repository read access.

## Publishing to the public registries

Not done while this repository is private. The GitHub Releases already have the layout both public registries read, so once the repository is public each registry needs a one-time step, and nothing in the workflows changes:

- Terraform Registry: sign in at https://registry.terraform.io with the GitHub organization, add the release signing key's ASCII-armored public key under the namespace's signing keys, and publish this repository. Each later release is picked up from GitHub.
- OpenTofu registry: submit the provider and the same public key through https://github.com/opentofu/registry (the "Submit new provider" and "Submit new provider signing key" issue forms). Each later release is picked up from GitHub.

Users can then also use the public source address, `metallosystems/uru` (the registries name a namespace after the GitHub organization).

## Tests

- `scripts/test.sh`: the provider's tests, which drive a real Terraform against a fake control plane, and the registry Worker's tests.
- `scripts/test-release.sh`: the release scripts.
- `scripts/test-registry.sh`: builds a release, signs it with a throwaway key, publishes it over the S3 API to a MinIO built from source, serves it from the Worker under `wrangler dev`, and installs it with `terraform init` and `tofu init`. Needs gpg.
- `scripts/acceptance.sh`: the acceptance tests against a running control plane, as a service account (`URU_URL`, `URU_CLIENT_ID`, `URU_CLIENT_SECRET`). They create, change, import and delete every resource. Uru's CI runs them on every pull request that changes Uru, against a control plane built from it.

## Generated, not edited

`docs/` is generated from the provider's schema and `examples/` by `scripts/generate.sh` and is never edited by hand. `spec/openapi.json` and `spec/VERSION` are pushed by Uru. See CONTRIBUTING.md.

Released under the MIT license.
