# Terraform Provider for Garage

A lightweight Terraform provider for Garage storage using the v2 admin API.

[![CI](https://github.com/d0ugal/terraform-provider-garage/actions/workflows/ci.yml/badge.svg)](https://github.com/d0ugal/terraform-provider-garage/actions/workflows/ci.yml)

## Features

- **garage_key**: Create and manage access keys
- **garage_bucket**: Create and manage buckets
- **garage_bucket_key**: Manage key permissions on buckets

## Building

```bash
make build
make install
```

## Usage

```hcl
terraform {
  required_providers {
    garage = {
      source  = "d0ugal/garage"
      version = "~> 1.0"
    }
  }
}

provider "garage" {
  scheme = "http"
  host   = "127.0.0.1:3903"
  token  = "your-admin-token"
}

resource "garage_key" "loki_key" {
  name = "loki-access-key"
}

resource "garage_bucket" "loki" {
  global_alias = "loki"

  # Optional quotas (0 = unlimited)
  max_size    = 10737418240  # 10 GiB in bytes
  max_objects = 100000

  # Configure website access
  website_access_enabled = true
  website_access_index_document = "index2.html"
  website_access_error_document = "error.html"
}

resource "garage_bucket_key" "loki_access" {
  bucket_id     = garage_bucket.loki.id
  access_key_id = garage_key.loki_key.access_key_id
  read          = true
  write         = true
  owner         = false
}
```

## Upgrading to 1.0

- `terraform destroy` now really deletes keys and buckets, and removes a `garage_bucket_key` grant. Garage refuses to delete a bucket that still holds objects.
- A permission set to `false` is now revoked. Review the first plan: a key may lose access it holds today.
- Grants destroyed with an earlier version are still in Garage. Check them with `garage key info <key>`.
- `garage_bucket.id` is read-only, quotas and `expiration_days` cannot be negative, the website documents need `website_access_enabled = true`, and `scheme` must be `http` or `https`.

## Installation

After building, install to your local Terraform plugins directory:

```bash
make install
```

This installs the provider to `~/.terraform.d/plugins/registry.terraform.io/d0ugal/garage/0.0.1/linux_amd64/`

## Requirements

- [Terraform](https://www.terraform.io/downloads.html) >= 1.0
- [Go](https://golang.org/doc/install) >= 1.24 (to build the provider plugin)
- Access to a Garage instance with admin API enabled

## Development

```bash
# Build
make build

# Test
make test

# Lint
make lint

# Clean
make clean
```

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.


