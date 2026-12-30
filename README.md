# tofu-demo

Small things to try `tofa`, the command of opentofa, with.

## Provider

`provider/` is a provider for the version 6 of the protocol of Terraform and OpenTofu. It
only computes texts: it uses no network, no file and no secret, and needs no
configuration.

| Block | Arguments | Gives |
| --- | --- | --- |
| `resource "demo_greeting"` | `name` | `text`, a greeting that only exists in the state |
| `data "demo_text"` | `text` | `length`, its number of characters, and `sha256`, its sum |

With a release and the key that signed it:

```hcl
trust "github.com/goabonga/tofu-demo" {
  keys = ["./goabonga.asc"]
}

providers {
  demo = { source = "github.com/goabonga/tofu-demo", version = "~> 1.0" }
}

resource "demo_greeting" "world" {
  name = "world"
}

data "demo_text" "greeting" {
  text = demo_greeting.world.text
}

output "greeting" { value = demo_greeting.world.text }
output "length" { value = data.demo_text.greeting.length }
```

`tofa init` checks the provider and installs it, then `tofa apply` makes the greeting.
The key is the one of <https://github.com/goabonga.gpg>.

## Module

[`modules/hello`](modules/hello) writes a file that says hello on a machine:

```hcl
host "web" {
  address = "192.0.2.10"
}

module "hello" {
  source  = "github.com/goabonga/tofu-demo//modules/hello"
  version = "~> 1.0"
  host    = host.web
  name    = "tofu-demo"
}
```

## Development

```console
$ make test
$ make dist VERSION=1.0.0
```

`make dist` writes in `dist/` the files of a release, for Linux on `amd64` and `arm64`: the
archives and `terraform-provider-demo_1.0.0_SHA256SUMS`. A release has the tag `v1.0.0`,
these files and the signature of the sums:

```console
$ gpg --detach-sign dist/terraform-provider-demo_1.0.0_SHA256SUMS
```

## License

[MIT](LICENSE)
