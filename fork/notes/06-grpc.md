# 06 — google.golang.org/grpc 1.74.2 → 1.84.0

Date: 2026-11-30. Step 2 of the mc maintenance task (security tier), third
group.

## What

`go.mod`, all indirect:

| module | from | to |
|---|---|---|
| `google.golang.org/grpc` | 1.74.2 | 1.84.0 |
| `google.golang.org/protobuf` | 1.36.6 | 1.36.11 |
| `google.golang.org/genproto/googleapis/api` | 2025-06-03 | 2026-07-06 |
| `google.golang.org/genproto/googleapis/rpc` | 2025-07-28 | 2026-07-06 |

grpc 1.84.0 is the version aursu/minio builds. protobuf and genproto are
the minimum grpc 1.84.0 requires (`go get` chose them); the `go` and
`toolchain` lines do not change.

## Why

`govulncheck` v1.10.0: **6 → 4** reachable findings. Closed here:

| advisory | what | fixed in |
|---|---|---|
| GO-2026-6348 (GHSA-vp52-pcj8-j9qc) | heap exhaustion through fragmented HTTP/2 DATA frames, client and server transport | 1.83.1 |
| GO-2026-6061 (GHSA-hrxh-6v49-42gf) | xDS RBAC authorization engine and the HTTP/2 server transport | 1.82.1 |

### Can mc reach them?

No. gRPC is in mc only as a dependency of the etcd client, pulled in by
`github.com/minio/pkg/v3/quick` (note 04). Every `quick.LoadConfig` and
`quick.NewConfig` call in `cmd/` passes `nil` for the etcd client, and
nothing in `cmd/` or `pkg/` imports etcd, so mc never opens a gRPC
connection and never serves one. govulncheck's traces enter through
`accounter.Stat` via `sync.Once` into grpc's `pickfirst` balancer: the
static analysis following a function value, not a path mc runs.

No live check: there is no gRPC connection for a peer to abuse. The update
is made so that the code mc links carries no known advisories and
govulncheck can gate the build.

## Alternatives rejected

- **grpc 1.83.1**, the first release with both fixes: the server builds
  1.84.0, and nothing in mc depends on grpc's behaviour.
- **protobuf and genproto at the server's versions** (1.36.12 and
  2026-11-23): no advisory asks for them, and mc builds no protobuf code of
  its own; the minimum grpc requires is enough.
- **etcd client 3.5.19 → 3.6** (what the server uses): mc does not use the
  client; it comes with `minio/pkg`, and moving it is a `minio/pkg` update,
  not a security fix.

## Tests (build server, golang:1.27.4)

- `go build ./...`, `go vet ./...`: clean; `go test ./...`: ok.
- `govulncheck` v1.10.0 before and after: 6 → 4, both grpc advisories
  gone. Remaining: prometheus/prometheus (4), the last group.
- CI of this pull request (VulnCheck stays red until the last group).
