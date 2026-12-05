# 15 — madmin-go from the fork: `--json` metrics no longer panic

Date: 2026-12-05.

## What

`go.mod` replaces two modules with the forks the server uses (aursu/minio
#144, #143):

- `github.com/minio/madmin-go/v3` → `github.com/aursu/minio-madmin-go/v3
  v3.0.110-aursu.1`;
- `github.com/tinylib/msgp` → `github.com/aursu/msgp v1.6.5-aursu.2`.

`go mod tidy` raised `tinylib/msgp` to v1.6.5 and `philhofer/fwd` to
v1.2.0, both required by the madmin fork. New test
`cmd/admin-prometheus-metrics_test.go`.

## Why

`mc admin prometheus metrics <alias> --json` parses the server's text
format with `madmin.ParsePrometheusResults`, which makes a zero
`expfmt.TextParser`. From prometheus/common v0.66 on a zero parser has no
name validation scheme and panics on the first metric; mc requires
v0.67.5. Measured on media-gw (golang:1.27.4) with the new test on
`master`:

```
panic: Invalid name validation scheme requested: unset
github.com/prometheus/common/expfmt.(*TextParser).TextToMetricFamilies
github.com/minio/madmin-go/v3.ParsePrometheusResults
```

The madmin fork makes the parser with
`expfmt.NewTextParser(model.UTF8Validation)`, UTF-8 being the default
before v0.66. With it the test passes.

The fork also regenerates madmin's msgpack code with bounded allocations
(aursu/msgp, the server's note 93). That code is written for the fork's
runtime, whose `Reader` grows a long string or bin object as the data
arrives instead of allocating the claimed length; hence the second
`replace`, as in the server.

## Alternatives rejected

- **A fix in mc only** (parse with our own `expfmt.NewTextParser` and
  convert): copies madmin's result types into mc; the server already
  depends on the madmin fork.
- **Downgrading prometheus/common below v0.66**: moves back other modules
  that require it.

## Checks

On media-gw (golang:1.27.4, `GOTOOLCHAIN=local`): `go build ./...`,
`go vet ./...`, `go test ./...`, `govulncheck` v1.10.0 "No vulnerabilities
found", golangci-lint v2.15.0 0 issues.
