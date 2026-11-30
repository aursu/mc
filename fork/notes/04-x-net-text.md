# 04 — golang.org/x/net and x/text, with the x/ family

Date: 2026-11-30. Step 2 of the mc maintenance task (security tier), first
group.

## What

`go.mod`:

| module | from | to |
|---|---|---|
| `golang.org/x/net` | 0.46.0 | 0.63.0 |
| `golang.org/x/text` | 0.30.0 | 0.44.0 |
| `golang.org/x/crypto` (indirect) | 0.43.0 | 0.59.0 |
| `golang.org/x/sys` | 0.37.0 | 0.50.0 |
| `golang.org/x/term` | 0.36.0 | 0.48.0 |
| `golang.org/x/sync` (indirect) | 0.17.0 | 0.25.0 |

The versions are the ones aursu/minio and aursu/console use, so the three
repositories build the same x/ code. `go get` raised the `go` line from
1.24.0 to 1.26.0: every one of these x/ releases declares `go 1.26.0`
(their `go.mod` on proxy.golang.org). The toolchain line
(1.27.4) already selects the compiler; a Go from 1.21 on fetches it under
the default `GOTOOLCHAIN=auto` (note 03), so building mc needs nothing new.
aursu/console's x/net update raised its line the same way.

## Why

`govulncheck` v1.10.0: **12 → 7** reachable findings. Closed here:

| advisory | module | what | can mc reach it? |
|---|---|---|---|
| GO-2026-6617 | x/net | HTTP/2 **server** crash (HPACK encoder race) | No: mc serves no HTTP/2. |
| GO-2026-6612 | x/net | double flow-control refund on HTTP/2 **server** streams | No, same. |
| GO-2026-6603 | x/net | HTTP/2 **server** memory exhaustion via trailers | No, same. |
| GO-2026-6611 | x/net | CPU exhaustion by repeated SETTINGS_INITIAL_WINDOW_SIZE from a malicious HTTP/2 **peer** (client or server) | Not in practice, see below. |
| GO-2026-5970 | x/text | `norm` infinite loop on invalid UTF-8 | Not by untrusted input, see below. |

How the call graph reaches them (govulncheck `-show traces`, before):

- **x/net/http2.** Every trace enters through gRPC's HTTP/2 client
  transport (`Framer.ReadFrame`, `WriteData`, …) or through error/String
  methods. gRPC is in mc only as a dependency of the etcd client, pulled in
  by `github.com/minio/pkg/v3/quick` (`go mod why -m google.golang.org/grpc`);
  mc never configures an etcd backend (no `etcd`/`clientv3` in `cmd/` or
  `pkg/`). mc's own HTTP transport does not use x/net/http2:
  `http2.ConfigureTransport` is commented out in `cmd/client.go`
  ("Enable http2.0 when upstream issues … are fixed"). The traces' entry
  points (`accounter.Stat` via `sync.OnceFunc`, `licRegisterMessage.String`
  via `fmt`) are the static analysis following function values and
  interfaces, not paths mc runs. So the one client-side advisory,
  GO-2026-6611, needs an HTTP/2 connection mc does not open.
- **x/text/unicode/norm.** mc calls `norm.NFC.String` itself:
  `cmd/difference.go` (`mc diff`, `mc mirror`) on the full source and
  target paths, and `cmd/find.go` on `--metadata` regular expressions.
  `difference.go` rejects names from a listing that are not valid UTF-8
  (`utf8.ValidString`, "Keys must be valid UTF-8") before it normalises;
  what remains is the user's own command line: the path prefix they typed
  and their `--metadata` argument. A user can hang their own mc with an
  invalid argument; a server or a file name cannot.

Read in the code and the traces; no exploit was built, since none of the
five is reachable from data mc does not control.

Remaining 7 (next groups): klauspost/compress (1), google.golang.org/grpc
(2), prometheus/prometheus (4).

## Alternatives rejected

- **Only x/net and x/text, the rest of the family as `go get` chooses**:
  would leave mc on x/ versions the server and console do not build, for no
  gain; the family moves together anyway (x/net 0.63.0 requires recent
  crypto, sys and text).
- **Keep the `go` line at 1.24.0** (pin older x/ releases that still
  declare it): those carry the advisories.

## Tests (build server, golang:1.27.4)

- `go build ./...`, `go vet ./...`: clean; `go test ./...`: ok.
- `govulncheck` v1.10.0 before and after: 12 → 7, the five above gone.
- CI of this pull request (VulnCheck stays red until the last group).
