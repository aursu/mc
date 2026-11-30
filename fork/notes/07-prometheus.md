# 07 — github.com/prometheus/prometheus 0.303.0 → 0.311.3

Date: 2026-11-30. Step 2 of the mc maintenance task (security tier), last
group.

## What

`go.mod`:

| module | from | to |
|---|---|---|
| `github.com/prometheus/prometheus` (indirect) | 0.303.0 | 0.311.3 |
| `github.com/prometheus/client_golang` | 1.21.1 | 1.23.2 |
| `github.com/prometheus/procfs` | 0.16.0 | 0.16.1 |
| `github.com/prometheus/common` (indirect) | 0.63.0 | 0.67.5 |
| `github.com/coreos/go-systemd/v22` (indirect) | 22.5.0 | 22.6.0 |
| `go.uber.org/zap` (indirect) | 1.27.0 | 1.27.1 |
| `github.com/grafana/regexp`, `go.yaml.in/yaml/v2` (indirect) | – | added |
| `github.com/stretchr/testify` (indirect) | 1.11.1 | dropped from `go.mod` by `go mod tidy` |

0.311.3 is the version aursu/minio and aursu/console build. `go get` of it
alone chose everything else: these are the minimums 0.311.3 requires. The
`go` and `toolchain` lines do not change.

## Why

`govulncheck` v1.10.0: **4 → 0**. Closed here:

| advisory | what |
|---|---|
| GO-2026-5710 | Azure AD remote-write OAuth secret exposed through the config API |
| GO-2026-5662 | stored XSS through metric names and label values in the web UI |
| GO-2026-5381 | stored XSS through histogram bucket labels in the old web UI heatmap |
| GO-2026-5264 | DoS through a crafted snappy payload on the remote-read endpoint |

### Can mc reach them?

No. All four are in the Prometheus server: its config API, web UI and
remote-read endpoint. The Go vulnerability database records them for the
whole module, without symbols, so govulncheck reports any package of the
module that mc links. mc links one: `model/histogram`, through
`github.com/prometheus/prom2json` (`mc admin prometheus metrics` converts
native histograms from the server's metrics to JSON:
`cmd/admin-prometheus-metrics.go` → `madmin-go` → `prom2json`). None of the
four touches that package. There is nothing to check live.

The update is made so that govulncheck can gate the build: with it, mc has
no reachable findings, and the VulnCheck job goes green.

### What changes for mc

`client_golang` and `common` move with it. mc uses `client_golang` in one
place: the `/metrics` endpoint of `mc mirror --monitoring-address`
(`cmd/mirror-main.go`). `procfs` gives `mc top net` one type.

Compared live (below): the endpoint answers the same before and after.

## Alternatives rejected

- **Keep 0.303.0 and filter the four findings out in CI**: a list of
  ignored advisories to keep by hand, for an update that builds and tests
  clean.
- **prom2json 1.5.0** (the latest) to drop the dependency: it still
  requires `prometheus/prometheus` (0.307.0, below the fix) for
  `model/histogram`.

## Tests (build server, golang:1.27.4)

- `go build ./...`, `go vet ./...`: clean; `go test ./...`: ok.
- `govulncheck` v1.10.0 before and after: 4 → 0, "No vulnerabilities found".
- `mc mirror --watch --monitoring-address 127.0.0.1:8090` between two
  local directories with three files, `master` and this branch in turn,
  `/metrics` fetched after the copy:
  - `Content-Type` the same (`text/plain; version=0.0.4; charset=utf-8;
    escaping=underscores`), plain, with `Accept-Encoding: gzip` (answered
    gzip by both) and with `Accept: application/openmetrics-text`
    (answered text by both);
  - the same 150 lines, the same `# TYPE` set;
  - `mc_mirror_*` series identical with the durations masked
    (`total_s3ops 3`, `total_s3uploaded_bytes 600000`, `failed_s3ops 0`,
    `total_restarts 0`, `replication_duration_count 3`).
- CI of this pull request, VulnCheck included.
