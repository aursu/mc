# 01 — CI baseline for the aursu/mc fork

Date: 2026-11-29.

## Why

`mc` ships inside every aursu/minio server release (`/usr/bin/mc` in
`ghcr.io/aursu/minio`, built from this repository by the server's
`buildscripts/install-mc.sh`), so it is maintained here: dependencies
kept current, no reachable vulnerabilities, its own releases. Until
2026-11-29 GitHub Actions had never run on this fork (disabled, as on
every new fork); they are enabled now. This pull request makes the
existing workflows run as a baseline. Base: `master` `77f82e18`, the last
upstream commit (checked: builds, `go vet` clean, unit tests pass with Go
1.27.4).

## What

- **Runners pinned:** `ubuntu-24.04`, `macos-15`, `windows-2025` instead of
  the `*-latest` labels, with the `if:` conditions that name them.
  macOS and Windows stay: `mc` is a client people run there.
- **The test server:** `go.yml` downloaded `minio` from `dl.min.io`, which
  answers 410 since upstream's channels closed. It now takes
  `/usr/bin/minio` out of the aursu/minio release image
  `RELEASE.2026-11-29T10-41-09Z.aursu.5` (public on ghcr.io).
- **Actions:** `vetchecks` used `setup-go@v2` and `checkout@v2`; now the
  same majors as the other jobs (`@v5`, `@v4`).
- **`govulncheck` pinned** to v1.10.0 (was `@latest`).

Go stays as the workflows had it (1.25.x; 1.24.x for the 386 vet job):
the toolchain move to 1.27.4 is the next step, after the baseline.

## Expected state

- **VulnCheck is red:** `govulncheck` reports reachable findings in five
  modules (golang.org/x/net, google.golang.org/grpc, golang.org/x/text,
  github.com/klauspost/compress, github.com/prometheus/prometheus).
  Fixing them is the security step of this fork's plan.
- **Measured on this pull request's first run** (corrected 2026-11-29: the
  first version of this note said 12, measured with Go 1.27.4 on the
  build server): **21** — 13 in the standard library of the Go the job
  uses, 1.25.14 (`net/http` ×8, `html/template` ×2, `net/textproto`,
  `crypto/x509`, `crypto/tls`), which the move to Go 1.27.4 removes, and
  in the modules x/net ×5, prometheus ×4, grpc ×2, x/text, compress.
- Every other job is green on the first run: build and tests on
  ubuntu-24.04 (with the functional tests against the aursu/minio
  server), macos-15 and windows-2025; `vetchecks` (386); the cross-compile.

## Tests

`actionlint` 1.7.12 on the changed workflows (without its shellcheck pass,
which reports on upstream run blocks this change does not touch): no
findings. The CI run of this pull request.
