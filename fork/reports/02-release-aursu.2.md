# 02 — Release RELEASE.2026-11-30T20-44-49Z.aursu.2

Date: 2026-11-30.

| | |
|---|---|
| Tag | `RELEASE.2026-11-30T20-44-49Z.aursu.2` (annotated) on `master` `e95ae707` (#11's merge) |
| Image | `ghcr.io/aursu/mc:RELEASE.2026-11-30T20-44-49Z.aursu.2`, also `:latest` |
| Digest | `sha256:8391b5633bc36ba13e7e3f493133c5308859b00407cc94e670fbfca25bc80e16` (both tags) |
| Package | public: the manifest is served to an anonymous token (HTTP 200) |
| `mc --version` | `RELEASE.2026-11-30T20-44-49Z.aursu.2 (commit-id=e95ae707b0ec2011be185c1a0239bcf4ee899cb7)` |
| Workflow | "Release image" run `46509415735`, started by the tag push: build, version stamp, smoke test against `ghcr.io/aursu/minio:…aursu.6`, publish, GitHub Release; all green |
| GitHub Release | created by the run, title and text from `fork/releases/aursu.2.md`, latest |
| Since aursu.1 | #10 (support commands without SUBNET, note 09), #11 (release text, checklist rule) |

## What is in it

- **Support commands without SUBNET** (#10, note 09). Without SUBNET
  credentials, `mc support perf`, `top`, `diag`, `profile` and `inspect`
  run like any other command. Reports are saved locally, and `inspect`
  hands the user its decryption key. The SUBNET-only commands and flags
  are hidden, and nothing in help or output mentions SUBNET. With
  credentials, everything works as before.
- **Smoke test** (#10). `fork/test/bin/image-smoke.sh` runs on an
  internal network. It checks that help shows no SUBNET and that
  `support diag` saves a report locally. Its default server is aursu.6.
- **Release checklist** (#11). The tagged commit must not carry GitHub's
  skip-ci marker anywhere in its message. #11's own first commit quoted
  it in the body and ran no CI; it was reworded before the merge.

No dependency changes: `go.mod` and `go.sum` are those of aursu.1.

## Checklist before the tag (`fork/releases/README.md`)

| Check | Result |
|---|---|
| `govulncheck` v1.10.0, `./...`, Go 1.27.4, on `9a057c70` (#10's merge; #11 adds only Markdown) | **No vulnerabilities found**. One at module level, not called: GO-2026-6107 in `go.etcd.io/etcd/client/pkg/v3` v3.5.19 (fixed in 3.5.33), for the next dependency update |
| OSV, `github.com/minio/mc` | no advisories |
| Library advisories outside OSV | nothing to check: no dependency moved since aursu.1 |
| Base images | the three digests in `Dockerfile.release` resolve in their registries (`docker buildx imagetools inspect`) |
| Release text | `fork/releases/aursu.2.md` in `master` with #11 |

CI of #10 and #11: all jobs green. On #10 the macOS test job twice got
no runner for 15 minutes and was cancelled; the third attempt passed.
Since 2026-11-30 merges do not wait for the macOS job (Alexander); it
stays in the matrix.

## Check of the published image

On the build server, the image pulled from ghcr:

- `mc --version` prints the tag and `e95ae707`; `:latest` has the same
  digest.
- `mc support --help`: no SUBNET line (the only `upload` match is the
  global `--limit-upload` flag).
- Size 76 MB, as aursu.1.

Before the tag, the same code built with `Dockerfile.release` was checked
against an aursu.6 server on an internal network (note 09's table):
`perf drive`, `top drive`, `diag`, `profile` and `inspect` work without
registration, and with `--api-key` the SUBNET path is taken.

## After the tag

- aursu/minio #111 pins this release in `buildscripts/install-mc.sh`
  (its note 72). Its default build gives the same version line and
  `vcs.revision`. The server image ships this `mc` from its next release
  on.
