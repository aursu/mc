# 18 — `mc --version` is one line; `--copyright` prints the rest

Date: 2026-12-09.

## What

- `mc --version` prints one line, in one write:

  ```
  mc version RELEASE.2026-12-09T00-00-00Z.aursu.6 (commit-id=<40 hex>); go1.27.4 linux/amd64
  ```

  The Go runtime, before a second line `Runtime: go1.27.4 linux/amd64`,
  follows the commit after `; `.
- New global flag `--copyright`. `mc --version --copyright` (either order)
  prints that line and then the two lines `--version` printed until now:

  ```
  Copyright (c) 2015-2026 MinIO, Inc.
  License GNU AGPLv3 <https://www.gnu.org/licenses/agpl-3.0.html>
  ```

  `mc --copyright` alone prints only those two lines and exits, before the
  update check.
- `cmd/main.go`: `versionLine`, `copyrightText`, `printMCVersion` builds the
  text and writes it with one `fmt.Fprint`; the application action handles
  `--copyright` alone. Test `cmd/version-output_test.go`.
- The release checks read the line without a pipe:
  `.github/workflows/release-image.yml` ("Version stamp") and both checks
  in `.github/workflows/release-binaries.yml` run
  `version="$(… --version)"` and compare it with
  `"mc version <tag> (commit-id=<commit>); go"*" linux/<arch>"`;
  `fork/test/bin/image-smoke.sh` prints the line without `| head -n 1`.

## Why

The release checks ran `version="$(… --version | head -n 1)"` under `set
-euo pipefail`. `--version` wrote four lines in four `fmt.Fprintf` calls;
`head -n 1` exits after the first line, and a write after that fails with
`EPIPE`: the docker CLI prints `write /dev/stdout: broken pipe` and exits 1,
a Go binary run directly dies of `SIGPIPE`. With `pipefail` the step then
fails on a correct version, and on a tag push nothing is published until
the run is repeated by hand.

It happened twice in "Release image" → "Version stamp": run `46607984804`
(pull request `release/binaries`, 2026-12-01) and run `48271206493` (#28,
2026-12-09), both `write /dev/stdout: broken pipe`; #28's rerun on the same
commit passed. 2 of 12 runs of the step; 160 local runs never failed: the
timing comes from the runner.

The cause is on the writer's side: several writes, so that output can
still be on its way when the reader has gone. One line in one write leaves
nothing to race with, and a check needs neither `head` nor any cutting of
the output. The lines that went (upstream mc #4125 added the runtime line
in 2022, #4129 the copyright and license lines) are kept: the runtime at the
end of the version line, the copyright and license behind `--copyright`.

A script that parsed `mc --version` (the second line, or the first line
exactly) has to adapt; accepted for this change. The tag and commit stay in
the same place at the start of the line.

## Alternatives rejected

- **Keep four lines, capture the whole output in the check and take the
  first line in bash** (`out="$(…)"; version="${out%%$'\n'*}"`; the first
  form of this note): works, but works around the output in every caller
  instead of fixing it once.
- **Keep four lines, but in one write:** removes the race for a direct
  binary; through `docker run` the output usually arrives in one piece, but
  that is the container runtime's choice, not ours.
- **Drop `pipefail` around the line or add `|| true`:** hides a real failure
  of `docker run` or of the binary.

## Checks

On a Linux build host with `golang:1.27.4`:

- `go build ./...`, `go vet ./cmd/`, `go test -race ./...` (all packages
  pass), golangci-lint v2.15.0: 0 issues; actionlint 1.7.7 (with
  shellcheck) on both workflows and shellcheck on `image-smoke.sh`: clean.
- `TestVersionOutput` runs the application with `--version`, `--version
  --copyright`, `--copyright --version` and `--copyright` alone, compares
  the exact text and requires one write each.
- Mutations: writing the copyright with a second `Fprint` fails both
  `--copyright` cases ("wrote 2 times, want 1"); removing the `--copyright`
  branch of the action fails "copyright alone".
- A binary built with release ldflags prints, for the four invocations,
  the one line; the line and the two copyright lines (both orders); the two
  copyright lines alone. Exit status 0 each.
