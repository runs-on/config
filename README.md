# RunsOn Config Schema

This repository contains the schema definition and validation tools for `runs-on.yml` configuration files used by RunsOn.

## Overview

The RunsOn config schema defines the structure and validation rules for repository configuration files. This module provides:

- **CUE Schema**: Authoritative schema definition in CUE format (`schema/runs_on.cue`)
- **JSON Schema**: Generated JSON schema for tooling integration (`schema/schema.json`)
- **Go Validation Library**: Go package for validating config files (`pkg/validate`)
- **CLI Linter**: Standalone binary for linting config files (`cmd/lint`)

## Installation

### Prerequisites

- [mise](https://mise.jdx.dev/) (formerly rtx) - for managing tool versions
- Go, at the version pinned in [`mise.toml`](mise.toml) (installed by `mise install`)

### Setup

```bash
# Install dependencies
make setup

# Or manually:
mise install
mise exec -- go install cuelang.org/go/cmd/cue@latest
```

### Go Library

```bash
go get github.com/runs-on/config
```

### CLI Linter

```bash
go install github.com/runs-on/config/cmd/lint@latest
```

## Usage

### Go Library

```go
import (
    "context"
    "github.com/runs-on/config/pkg/validate"
)

diagnostics, err := validate.ValidateFile(ctx, "path/to/runs-on.yml")
if err != nil {
    // handle error
}

for _, diag := range diagnostics {
    fmt.Printf("%s:%d:%d: %s\n", diag.Path, diag.Line, diag.Column, diag.Message)
}
```

### CLI Linter

```bash
# Validate a file
lint path/to/runs-on.yml

# Read from stdin
cat runs-on.yml | lint --stdin

# JSON output
lint --format json path/to/runs-on.yml

# SARIF output (for GitHub Actions)
lint --format sarif path/to/runs-on.yml
```

### RunsOn CLI Integration

The [`roc` CLI](https://github.com/runs-on/cli) includes a `lint` command:

```bash
roc lint path/to/runs-on.yml
roc lint --format json path/to/runs-on.yml
roc lint --stdin < runs-on.yml
roc lint # will find config files in current tree
```

## Schema Structure

The `runs-on.yml` file supports:

- `_extends`: Reference to another repository's config (string)
- `runners`: Map of runner specifications
- `images`: Map of image specifications
- `pools`: Map of pool specifications
- `admins`: List of admin usernames (array of strings)

Custom top-level attributes are also supported, for example for use with YAML anchors. However they should be prefixed with `x-` or some other prefix, as to not conflict with future top-level attributes of RunsOn.

### Runner Specification

```yaml
runners:
  my-runner:
    backend: ec2            # Optional: "ec2" (default), "lambda", or "byoc/<group>"
    inherit: 4cpu-linux-x64 # Built-in or repository runner to inherit from
    cpu: [2, 4]             # CPU count(s) - int or array of ints
    ram: [16, 32]           # RAM in GB - int or array of ints
    family: [c7a, m7a]      # Instance family
    image: ubuntu22-full-x64
    spot: "pco"           # Spot configuration
    ssh: false             # SSH access (bool or string)
    nested-virt: true      # Nested virtualization (bool or string)
    private: true          # Private network (bool or string)
    volume: "80gb:gp3:125mibps:3000iops"  # Volume spec
    sticky: "go-cache:60gb:gp3:750mibps:6000iops"  # Sticky disk spec; restores default to 200 MiB/s initialization
    extras: ["s3-cache"]   # Extra features
    tags: ["Team:DevOps"]  # Tags
    zone: eu-west-1a       # Availability zones (name or zone ID, e.g. euw1-az1)
    prerun: |              # Runs before each runner start / boot
      echo prepare-runner

  python-micro:
    backend: lambda
    size: 2gb               # Lambda MicroVM memory: 512mb, 1gb, 2gb (default), 4gb, 8gb
    image: python           # Optional MicroVM image name

  macos-m4:
    backend: byoc/m4-studio # BYOC host group (stack fleets only)
    platform: macos/arm64   # Guest platform: linux/x64, linux/arm64, macos/arm64, windows/x64
    cpu: 4
    ram: 16
```

The `image` field accepts built-in RunsOn image IDs. Ubuntu 26 is available on
both supported Linux architectures:

| Image ID | Architecture | Base OS |
|---|---|---|
| `ubuntu26-full-x64` | x64 | Ubuntu 26.04 |
| `ubuntu26-full-arm64` | arm64 | Ubuntu 26.04 |
| `ubuntu26-gpu-x64` | x64 | Ubuntu 26.04 with NVIDIA GPU tooling |
| `ubuntu26-stepsecurity-x64` | x64 | Ubuntu 26.04 with StepSecurity |
| `ubuntu26-stepsecurity-arm64` | arm64 | Ubuntu 26.04 with StepSecurity |

Ubuntu 24 GPU images are also available with StepSecurity preinstalled:

| Image ID | Architecture | Base OS |
|---|---|---|
| `ubuntu24-gpu-stepsecurity-x64` | x64 | Ubuntu 24.04 with NVIDIA GPU tooling and StepSecurity |
| `ubuntu24-gpu-stepsecurity-arm64` | arm64 | Ubuntu 24.04 with NVIDIA GPU tooling and StepSecurity |

Select the image in a repository runner definition:

```yaml
runners:
  ubuntu26-arm:
    cpu: 2
    family: [c7g]
    image: ubuntu26-full-arm64
```

For Flex jobs, the same IDs can be selected directly in the `runs-on` label,
for example `image=ubuntu26-full-x64`.

### Spot instance preferences

Set `spot: only` to never fall back to on-demand: when EC2 has no Spot capacity,
the job waits for it instead of launching on-demand. It uses the default
`price-capacity-optimized` strategy, and the Spot circuit breaker and Spot
interruption reruns do not move it to on-demand either.

Set `spot: capacity-optimized-prioritized` (or `spot: cop`) to prefer exact
instance types in `family` order:

```yaml
runners:
  amd-preferred:
    family: [c8a.large, c8i.large]
    image: ubuntu24-full-x64
    spot: capacity-optimized-prioritized
```

For Flex, the equivalent job label is:

```yaml
runs-on: runs-on=${{ github.run_id }}/family=c8a.large+c8i.large/image=ubuntu24-full-x64/spot=cop
```

Every entry must be an exact instance type. Family names such as `c8a`, wildcards,
mixed lists, and unrecognized types cause a launch validation error. Validation
uses the resolved runner spec, including job-label overrides. Exact types retain
the existing image compatibility checks and ignore CPU/RAM ranges.

AWS honors these preferences on a best-effort basis and optimizes for capacity
first. It may select `c8i.large` even when `c8a.large` has available capacity.
This is not a strict fallback chain. See the
[AWS allocation strategy documentation](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-fleet-allocation-strategy.html).

The default remains `price-capacity-optimized`. Other Spot strategies do not use
list order. On-demand launches use exact types in order, including when RunsOn
falls back after a Spot capacity shortage.

### Image Specification

```yaml
images:
  ubuntu22-custom:
    ami: ami-1234567890abcdef0
    platform: linux
    arch: x64
    name: ubuntu-22.04
    owner: 123456789012
    preinstall: |
      apt-get update
      apt-get install -y docker
    prerun: |
      echo prepare-boot
```

`preinstall` is intended for initial host setup. `prerun` is intended for commands that should run on each boot before the GitHub runner starts.

`nested-virt` enables nested virtualization on supported x64 instance families.

### Pool Specification

The pool name is its key under `pools`. A pool's `runner` must name a runner
defined under `runners` in the same file.

```yaml
runners:
  small-x64:
    cpu: 2
    image: ubuntu24-full-x64

pools:
  dependabot:
    env: production
    timezone: UTC
    runner: small-x64
    schedule:
      - name: default
        hot: 2
        stopped: 3
      - name: nights
        hot: 0
        stopped: 1
        match:
          day: [monday, tuesday]
          time: ["22:00", "06:00"]
```

## YAML Anchors Support

The validator fully supports YAML anchors and aliases:

```yaml
runners:
  base-runner: &base
    cpu: [2]
    ram: [16]
    family: [c7a]

  extended-runner:
    <<: *base
    cpu: [4]
```

## Development

### Updating the Schema

1. Edit `schema/runs_on.cue`
2. Run `make gen` to regenerate `schema/schema.json`
3. Run `make test` to verify changes
4. Commit both `.cue` and `.json` files

### Running Tests

```bash
make test
```

### Linting

```bash
make lint
```

### Building the CLI

```bash
make install
# or
go install ./cmd/lint
```

## CI Integration

### GitHub Actions

Add this to your workflow:

```yaml
- name: Install linter
  run: go install github.com/runs-on/config/cmd/lint@latest

- name: Validate config
  run: lint .github/runs-on.yml
```

### Pre-commit Hook

The pre-commit hook ships with the [`roc` CLI](https://github.com/runs-on/cli)
and runs `roc lint`, so [install `roc`](https://github.com/runs-on/cli#installation)
and keep it on your `PATH`. Add to `.pre-commit-config.yaml`:

```yaml
repos:
  - repo: https://github.com/runs-on/cli
    rev: v4.0.0-rc.10
    hooks:
      - id: roc-lint
```

See [`roc lint`](https://github.com/runs-on/cli#roc-lint) for details.

## License

MIT
