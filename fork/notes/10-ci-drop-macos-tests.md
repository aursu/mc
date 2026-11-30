# 10 — CI: no test job on macOS

Date: 2026-11-30.

## What

`.github/workflows/go.yml`: the test matrix runs on `ubuntu-24.04` and
`windows-2025` only. `macos-15` and its build step are removed.

## Why

On #10 the job "Test on macos-15" was cancelled twice after exactly 15
minutes without a single step. No runner was assigned (`runner_name`
empty); GitHub had no free macOS machine for this public repository.
The third attempt got one and passed. Every pull request would wait on
that queue for a test that adds little:

- the job ran only `go test ./...`, without a MinIO server. mc's
  darwin-only code (`cmd/client-fs_darwin.go`: xattrs, fs-notify events;
  `pkg/disk/stat_darwin.go`: filesystem attributes) is called by one test,
  in `cmd/suite_test.go`. That suite runs only with
  `MC_TEST_RUN_FULL_SUITE=true`, which the Makefile's test targets set and
  only the Ubuntu job runs (`make test-race`). So the
  macOS job compiled that code and never ran it;
- the darwin build keeps its check: `go-cross.yml` cross-compiles
  `darwin/amd64` and `darwin/arm64` on every pull request
  (`buildscripts/cross-compile.sh`).

Alexander's decision, 2026-11-30: no more waiting for these tests.

The removed step also had a defect: it wrote the binary to
`%GOPATH%\bin\mc`, Windows syntax in a macOS shell. That made a file
literally named `%GOPATH%binmc` in the working directory.

## Alternatives rejected

- **Keep macOS, but non-blocking** (`continue-on-error`): the job would
  still hold the PR's check list "pending" until GitHub assigns a runner
  or cancels it. Waiting is what is to be avoided.
- **macOS on a schedule (nightly)**: a scheduled run nobody watches
  reports nothing. It can be added if mc ever gains macOS-specific code.

## Tests

The CI of this pull request: "Test on ubuntu-24.04" and "Test on
windows-2025" run; no macOS job appears; Crosscompile builds the darwin
targets.
