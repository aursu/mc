# 16 — madmin-go and msgp forks in step with the server

Date: 2026-12-09. Follow-up of note 15.

## What

`go.mod` moves the two `replace`s to the versions aursu/minio uses since
its note 112:

- `github.com/minio/madmin-go/v3` → `github.com/aursu/minio-madmin-go/v3`
  `v3.0.110-aursu.1` → `v3.0.110-aursu.2`;
- `github.com/tinylib/msgp` → `github.com/aursu/msgp`
  `v1.6.5-aursu.2` → `v1.6.5-aursu.3`.

`go mod tidy` changes nothing else: the diff is the two `replace` lines and
the four `go.sum` lines of the forks, which equal aursu/minio's.

## Why

mc's madmin-go and msgp code is linked into the server too (the server
`replace`s mc with this fork through the console), and the server builds
it with its own `replace`s. Keeping mc's own `replace`s on the same
versions means the standalone mc and the mc code inside the server are
built from the same module graph, and a check of one holds for the other.

What the new versions change:

- msgp `aursu.3` changes the code generator only: slices and maps of
  recursive types reserve nothing on the word of a header (aursu/msgp note
  02). The runtime package `msgp/` is the same as in `aursu.2`.
- madmin-go `aursu.2` is regenerated with it; the one file that changes is
  `metrics_gen.go` (`RPCMetrics`, whose `ByDestination` map is recursive).

For mc at run time this changes nothing that runs today. mc decodes every
admin API answer as JSON, `RPCMetrics` included (`AdminClient.Metrics`,
used by `mc support top rpc`). The only msgpack mc reads from a server is
the encrypted stream of `mc support inspect` when a public key is
configured (`estream`, runtime only). madmin's `ObjectSummary`, which
decodes msgpack, is not called by mc.

## Alternatives rejected

- **Leave mc on `aursu.1` / `aursu.2`:** costs nothing at run time today,
  but mc's own checks (tests, govulncheck) would then run on a different
  graph than the code the server ships, and a future command that decodes a
  madmin type as msgpack would get the older generator's reserve.
- **Drop mc's `replace`s and rely on the server's:** a `replace` applies
  only in the main module; the standalone mc would go back to upstream
  madmin-go with the `--json` panic of note 15.

## Checks

On a Linux build host with `golang:1.27.4`:

- `go build ./...`, `go vet ./...`: ok; `go test -count=1 ./...`: 44
  tests passed, 0 failed (including `TestPrometheusMetricsJSON` of note
  15); golangci-lint v2.15.0: 0 issues; govulncheck v1.10.0: no
  vulnerabilities; `go mod verify`: all modules verified.
- Live, against `ghcr.io/aursu/minio:RELEASE.2026-12-09T01-05-51Z.aursu.11`
  (one node, four drives), mc `aursu.5` and this branch side by side, each
  with its own config, bucket and user: `alias set`, `admin info --json`,
  `mb`, `cp`, `admin user add`, `admin user list --json`, `admin config get
  api` (identical output), `admin prometheus metrics --json` (67 metric
  families each) and text (269 lines each), `support inspect` without and
  with a public key: the same exit codes for every command. Each estream
  file decrypts with the branch's `estream.Reader` and holds the inspect
  zip (`xl.meta` of all four drives, `format.json`, `start-minio.sh`).
- Found on the way, not changed here: `mc support inspect` exits with
  "Failed to enable autocompletion. Cannot determine shell type" when
  `SHELL` is not exported and there is no `ps`, as in the release image
  (`getShellName` in `cmd/main.go`). Same in `aursu.5`; a separate change.
