# ErrorsIs Linter

[![Go Reference](https://pkg.go.dev/badge/github.com/swills/errorsis.svg)](https://pkg.go.dev/github.com/swills/errorsis)
[![Go Report Card](https://goreportcard.com/badge/github.com/swills/errorsis)](https://goreportcard.com/report/github.com/swills/errorsis)
[![Go](https://github.com/swills/errorsis/actions/workflows/build-standalone.yml/badge.svg)](https://github.com/swills/errorsis/actions/workflows/build-standalone.yml)
[![golangci-lint](https://github.com/swills/errorsis/actions/workflows/golangci-lint.yml/badge.svg)](https://github.com/swills/errorsis/actions/workflows/golangci-lint.yml)

## Overview
ErrorsIs is a custom Go linter that detects incorrect usage of the
`errors.Is()` function, specifically focusing on cases where the second
argument is a pointer to a struct that does not properly implement the
`error` interface.

## Features
- Detects improper usage of `errors.Is()` where the second argument is a
  pointer to a struct that fails to implement `error` directly.
- Supports type-safe matching of `errors.Is()` function calls, ensuring
  accurate analysis.

## Build and Installation
Use the Go version in `go.mod` or newer for the standalone command.

```sh
go build -trimpath -o errorsis ./cmd/errorsis
```

## Build with golangci-lint

Note, `golangci-lint` supports two different ways of building and using plugins.

For a [Go plugin](https://golangci-lint.run/plugins/go-plugins/), use the exact Go patch version
used to build the CGO-enabled `golangci-lint` on `PATH`. Run:

```sh
sh ./sync-plugin.sh
# or: task plugin-sync
```

The script matches the shared module versions and `-trimpath`, runs `go mod tidy`, and updates
`go.mod`, `go.sum` and `errorsis.so` after the linter loads the staged plugin. `task lint` runs
this automatically. `task` runs lint, race-enabled tests and the cached CLI build. Use `task fmt`
for formatting or `task cover` for coverage.

The other is via its own [module plugin system](https://golangci-lint.run/plugins/module-plugins/). See
the [example module linter](https://github.com/golangci/example-plugin-module-linter) for more details.

This package supports both, but note that the latter is preferred and recommended by `golangci-lint`.

## Usage
To run the linter standalone directly on Go code:

```sh
./errorsis ./...
```

## Usage with golangci-lint as Go plugin:

Add something like this to your .golangci.yml

```yaml
    version: "2"
    linters:
      default: none
      enable:
        - errorsis
      settings:
        custom:
          errorsis:
            path: /path/to/git/errorsis/errorsis.so
            description: Detects incorrect usage of errors.Is
```

## Usage with golangci-lint as Module plugin:

Create `.custom-gcl.yml` similar to this if using a local working copy:

```yaml
version: v2.16.0
plugins:
  - module: "github.com/swills/errorsis"
    path: "/path/to/git/errorsis"
```

or like this if using Go proxy:

```yaml
version: v2.16.0
plugins:
  - module: 'github.com/swills/errorsis'
    import: 'github.com/swills/errorsis'
    version: v0.0.5
```

And put something similar to this in your `.golangci.yml`:

```yaml
version: "2"
linters:
  default: none
  enable:
    - errorsis
  settings:
    custom:
      errorsis:
        type: module
        description: Detects incorrect usage of errors.Is
```

Then run:

```shell
golangci-lint -v custom
```

to build the custom `golangci-lint` and finally, run it:

```shell
./custom-gcl run
```
