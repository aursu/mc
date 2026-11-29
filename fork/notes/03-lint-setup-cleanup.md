# 03 — golangci-lint fetched once, gomodguard_v2, note 02 corrected

Date: 2026-11-29. Follows a review of pull request #2 (note 02).

## What

- **`Makefile`**: `getdeps` depends on `$(GOLANGCI)`, a file target that
  runs `install.sh` only when `.bin/golangci/<version>/golangci-lint` is
  missing. The leftover `mkdir -p ${GOPATH}/bin` from the `go install tool`
  days is gone (`make install` creates that directory itself).
- **`.golangci.yml`**: `gomodguard` → `gomodguard_v2`.
- **`go-cross.yml`**: `check-latest: true` removed.
- **Note 02** corrected in place (marked): the lint finding counts.

## Why

- Since #2 every `make lint`, `make lint-fix`, `make verifiers`,
  `make test` and `make test-race` downloaded golangci-lint from GitHub
  again: no offline runs, and each run exposed to GitHub rate limits. The
  version is in the directory name, so a version bump still fetches the
  new linter.
- golangci-lint v2.15.0 warns that `gomodguard` is deprecated since
  v2.12.0 in favour of `gomodguard_v2`. The config gives it no settings,
  so both are no-ops; the switch clears the warning before a later linter
  drops the old name. aursu/minio did the same (its note 05).
- `check-latest` asks the Go version manifest for a newer patch; with an
  exact toolchain from `go.mod` it can only cost a request. `go.yml` and
  `vulncheck.yml` already went without it.
- Note 02 said "8 findings before the fixes" and "QF1012, 13 files".
  Counted again on `a79eceb7` with `--max-same-issues=0
  --max-issues-per-linter=0`: **31** findings — QF1012 26 in 10 files,
  gofumpt 2, govet inline 1, SA1019 1, SA5008 1. The 8 was the printed
  count under the default `max-same-issues: 3`; `--fix` changed 13 files.

## Alternatives rejected

- **`test -x $(GOLANGCI) ||` inside `getdeps`**: works, but a file target is
  what make is for and shows in `make -n`.
- **Rewrite the remaining `WriteString(fmt.Sprintf(...) + "\n")` in
  `cmd/stat.go`** (raised by the review): not lint findings — the argument
  is a concatenation, which QF1012 does not match — and there are 14 such
  lines, not 3. Restyling upstream code without a finding only widens the
  diff against upstream.
- **Fix `Dockerfile` (`golang:1.22`, `go install …mc@latest`)**: upstream's,
  used by no workflow and not by `.goreleaser.yml`, and it installs
  upstream `mc`. What happens to upstream's Dockerfiles is decided with the
  fork's first `mc` release.
- **Test the `go 1.24.0` line in `vetchecks`** (the review noted it now runs
  on 1.27.4): with `toolchain go1.27.4`, any Go from 1.21 on switches to
  1.27.4 under the default `GOTOOLCHAIN=auto`, so building with 1.24 is not
  a supported path.

## Tests (build server, golang:1.27.4)

- `make lint` twice on this branch: the first run installs golangci-lint
  v2.15.0 and reports **0 issues**, the second goes straight to the lint
  check (no download), with no `gomodguard` deprecation warning.
- `make -n getdeps GOLANGCI_VERSION=v2.15.1`: prints the install of the new
  version.
- CI of this pull request.
