# 05 — github.com/klauspost/compress 1.18.0 → 1.20.5

Date: 2026-11-30. Step 2 of the mc maintenance task (security tier), second
group.

## What

`go.mod`: `github.com/klauspost/compress` v1.18.0 → **v1.20.5**, the version
aursu/minio builds. Nothing else moves (`go mod tidy` changes only these
lines and their `go.sum` entries).

## Why

`govulncheck` v1.10.0: **7 → 6** reachable findings. Closed here:
**GO-2026-6865** (GHSA-fpmh-frq8-7rj8, fixed in 1.20.2): a crafted ~27 KB
two-block zstd frame makes the zstd decoder panic (index out of range in
`fse`, through `huff0.ReadTable`) instead of returning an error.

### How mc reaches it

mc uses zstd in these places:

1. **Every HTTP response from the server.** `cmd/client.go` wraps mc's
   transport in `gzhttp.Transport`, which by default sends
   `Accept-Encoding: zstd,gzip` on every request without its own
   `Accept-Encoding`, `Range` or `HEAD`, and decodes a response marked
   `Content-Encoding: zstd`. Object reads are excluded:
   `cmd/client-s3.go` sets `Accept-Encoding: identity` for `GetObject`
   (upstream "do not auto-decompress objects with content-encoding"), so an
   object uploaded with `Content-Encoding: zstd` is not decoded by `mc cat`
   or `mc cp`. Listings, the rest of the S3 API and the admin API are
   decoded. So **the server mc talks to** — a hostile or compromised
   S3-compatible endpoint, or anything in the path of a plain-HTTP
   connection — can crash mc with one response.
2. `mc admin trace`, `mc admin scanner status` and `mc support top rpc`
   with `--in <file>.zst` decode a replay file the user names: their own
   input.
3. `mc support` uploads (`subnet-file-uploader.go`) only encode.

The panic is not an error mc can handle: it kills the process, so a
long-running `mc mirror --watch` against such an endpoint stops.

### Live check (build server)

A local stand-in endpoint answers every request with the advisory's frame
as the body and `Content-Encoding: zstd`; `mc ls` against it
(`MC_HOST_h=http://k:s@127.0.0.1:9001 mc ls h/`):

| mc | result |
|---|---|
| `master` (1.18.0) | `panic: runtime error: index out of range [33077] with length 32768` in `fse.(*decoder).nextFast` ← `huff0.ReadTable` ← `zstd.(*Decoder).Read` ← `gzhttp.(*zstdReader).Read`; exit 2 |
| this branch (1.20.5) | `<ERROR> Unable to list folder. corrupt input: weights tableLog too big`; exit 1 |

The endpoint logged `Accept-Encoding: "zstd,gzip"` on mc's requests. The
same frame stored as an object with `Content-Encoding: zstd` on a MinIO
server (aursu.5) is returned undecoded by both builds (27 567 bytes, the
frame itself): the object path is closed, as read above.

## Alternatives rejected

- **v1.20.2**, the first fixed release: 1.20.4 and 1.20.5 fix two more
  zstd decoder defects on the same path ("don't reuse a literal table that
  was not written", "don't return stale output when sequence execution
  fails"), and 1.20.5 is what the server builds.
- **`gzhttp.TransportEnableZstd(false)`** in `cmd/client.go`: would close
  path 1 without the update, but keeps a known-panicking decoder for path 2
  and changes what mc asks of servers; the update fixes the decoder for
  every path.

## Tests (build server, golang:1.27.4)

- `go build ./...`, `go vet ./...`: clean; `go test ./...`: ok.
- `govulncheck` v1.10.0 before and after: 7 → 6, GO-2026-6865 gone.
  Remaining: google.golang.org/grpc (2), prometheus/prometheus (4).
- The live check above.
- CI of this pull request (VulnCheck stays red until the last group).
