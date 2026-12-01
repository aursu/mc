# 10 — etcd client 3.5.19 → 3.6.17

Date: 2026-12-01.

## What

`go.mod`, all indirect:

| module | from | to |
|---|---|---|
| `go.etcd.io/etcd/api/v3` | 3.5.19 | 3.6.17 |
| `go.etcd.io/etcd/client/pkg/v3` | 3.5.19 | 3.6.17 |
| `go.etcd.io/etcd/client/v3` | 3.5.19 | 3.6.17 |
| `github.com/grpc-ecosystem/grpc-gateway/v2` | — | 2.29.0 (new, required by etcd api 3.6) |
| `google.golang.org/genproto/googleapis/api`, `…/rpc` | 2026-07-06 | 2026-08-03 (the minimum etcd 3.6.17 requires) |

The `go` and `toolchain` lines do not change; grpc stays at 1.84.0.

## Why

GO-2026-6107 (CVE-2026-73500, GHSA-6vch-q96h-7gc3) in
`go.etcd.io/etcd/client/pkg/v3`, fixed in 3.5.33, 3.6.14 and 3.7.1: TLS
listeners made by `NewTLSListener` set no handshake deadline, so
connections that never send a ClientHello pile up and exhaust memory.

mc cannot reach it. The etcd client comes in only with
`github.com/minio/pkg/v3/quick`, every `quick.LoadConfig` and
`quick.NewConfig` call in `cmd/` passes `nil` for the etcd client (note 06),
and mc opens no listener of etcd's. govulncheck reported it at module level
only. It is updated so that `govulncheck` shows no finding at any level,
and the release checklist (`fork/releases/README.md`) has nothing to
explain.

## Alternatives rejected

- **3.5.36, the last of the 3.5 line.** The smaller step, but aursu/minio
  and aursu/console build etcd 3.6.17, and both require this module, so
  the mc code inside them already links 3.6.17. One version for the
  standalone binary and the embedded code, the one the server's
  IAM-on-etcd tests run against (aursu/minio note 45).
- **3.7.** aursu/minio stays on 3.6: every 3.7 release needs go-systemd
  22.7, which does not build for netbsd (aursu/minio note 45). mc's cross
  targets do not include netbsd, but mc should not run ahead of the server.
- Note 06 rejected moving to 3.6 because there was no security reason.
  This advisory is one.

## Tests (build server, golang:1.27.4, `GOTOOLCHAIN=local`)

- `go build ./...`, `go vet ./...`: clean; `go test ./...`: all 6 packages
  with tests ok.
- `govulncheck` v1.10.0, `./...`: before, no reachable finding and
  GO-2026-6107 at module level; after, **"No vulnerabilities found"**, none
  at any level (`-show verbose`).
- Cross-compile, `CGO_ENABLED=0 -tags kqueue`, every target of
  `buildscripts/cross-compile.sh`: darwin amd64/arm64, linux
  amd64/arm/arm64/mips64/ppc64le/s390x, windows amd64: all build.
- No live check: mc never creates an etcd client or listener.
