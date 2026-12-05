# 08 — Release image, release workflows, upstream release pipeline removed

Date: 2026-11-30. Step 4 of the mc maintenance task: the fork's first
release. Follows aursu/minio's notes 17 (image), 18 (workflow) and 56
(GitHub Release).

## Why

The fork has no distribution of its own. Upstream's `Dockerfile.release`
added a binary downloaded from `dl.min.io`, which answers 410; the
`minio/mc` images are gone from Docker Hub and Quay. Alexander asked
(2026-11-30) for an image like the last official one,
`ghcr.io/aursu/minio/mc:RELEASE.2025-08-13T08-35-41Z` (the fork's copy),
with the fork's fixes, at `ghcr.io/aursu/mc:RELEASE.<time>.aursu.1`.

## What

### `Dockerfile.release`, rewritten

Builds `mc` from source and keeps the reference image's runtime as it is.
Compared on the build server (`docker image inspect .Config` and `stat`):

| | reference (2025-08-13) | this image |
|---|---|---|
| Entrypoint, Cmd, WorkingDir, User, Env | `["mc"]`, none, `/`, root, `PATH` only | the same |
| `/usr/bin/mc` | 0711 root | the same |
| CA bundle | `/etc/pki/ca-trust/extracted/pem/tls-ca-bundle.pem` 0444 | the same (from Rocky 9.9) |
| `/licenses/{CREDITS,LICENSE}` | 0664, directory 0755 | the same |
| base | Red Hat `ubi9/ubi-micro` 9.6 | Rocky `9-ubi-micro` (9.9), as the server image |
| size | 116 MB | 76 MB |
| labels | Red Hat's, plus `maintainer: MinIO Inc` | `name`, `version`, `release`, `summary`, `description`, OCI `title`, `description`, `source`, `url`, `licenses`, `version`; the base's OCI `vendor` and `authors` (Rocky's) set empty |

Build stages: `ca` (Rocky 9.9 minimal, the CA bundle), `build`
(`golang:1.27.4`, `CGO_ENABLED=0 go build -tags kqueue -trimpath` as
`make build`), runtime. Every base is pinned by digest; the `golang` digest
is the tag's current index (the server pins an older index of the same tag,
which still resolves).

**Version.** As the server: `RELEASE=RELEASE.<UTC time>.aursu.N` is split
into the time (RFC 3339) and the suffix and handed to
`buildscripts/gen-ldflags.go` as `MC_RELEASE=RELEASE MC_HOTFIX=aursu.N`.
`cmd.Version` gets the bare time, `cmd.ReleaseTag` the full tag, and
`mc --version` prints `mc version RELEASE.<time>.aursu.N (commit-id=…)`.
mc's own parser of release tags (`releaseTagToReleaseTime`,
`cmd/update-main.go`) accepts up to four dot-separated fields, so the
suffix does not break it. gen-ldflags reads the commit from `.git`; the
repository has no `.dockerignore`, so `.git` is in the build context.

### Workflows

- `.github/workflows/release-image.yml`: on a tag
  `RELEASE.*.aursu.*`: check the tag's form, build, check that
  `mc --version` prints exactly the tag and the tagged commit, run
  `fork/test/bin/image-smoke.sh`, push the checked image (not a rebuild)
  as `:<tag>` and `:latest`, then call `github-release.yml`. On a pull
  request touching the image's inputs: build and checks, no push. Actions
  pinned by commit SHA (the job has `packages: write`), the same versions
  as the server's.
- `.github/workflows/github-release.yml`: the server's, with
  `IMAGE: ghcr.io/aursu/mc`. Title and text from
  `fork/releases/aursu.<N>.md`.

### `fork/test/bin/image-smoke.sh`

Starts the server image `ghcr.io/aursu/minio:…aursu.5` and drives it with
the mc image as a user would (`docker run <image> <command>`): `ready`,
`mb`, `pipe` from stdin, `cat` back (content compared), `stat`, `ls`,
`admin info`. Then the CA bundle: an anonymous `ls` against
`https://s3.amazonaws.com` must get an answer from AWS, not an x509
error; the control runs the same call with `SSL_CERT_FILE=/dev/null` and
must fail in TLS, so the check can tell a missing bundle.

### Upstream release pipeline removed

`Dockerfile` (`golang:1.22`, `go install github.com/minio/mc@latest`:
upstream's mc), `Dockerfile.hotfix` and `Dockerfile.release.old_cpu`
(binaries from `dl.min.io`), `docker-buildx.sh` (pushes `minio/mc` and
`quay.io/minio/mc`), `.goreleaser.yml` (upstream's multi-arch pipeline),
and the `Makefile` targets `hotfix*`/`docker-hotfix*` (sign with MinIO's
minisign key, `scp` to `dl-0`/`dl-1.min.io`). None can work for the fork,
and each would build or publish something that is not this fork's code.
`Dockerfile.dev` and `make docker` (an image from a locally built `mc`)
stay.

### `README.md`

A fork notice at the top; the installation sections (Docker Hub images,
`dl.min.io` downloads, Homebrew tap, `go install …@latest`) replaced by the
fork's image, `Dockerfile.release` and building from a clone; links to the
repository's own `CONTRIBUTING.md` and `LICENSE` made relative.

Added 2026-12-05: `README_zh_CN.md` had been left out. It still told
readers to `docker pull minio/mc` (Docker Hub answers 404), download from
`dl.min.io` (410), `brew install minio/stable/mc` or build
`github.com/minio/mc` (both give upstream's archived client), and showed
upstream's Slack, Go Report Card and Docker Hub badges. Its installation
sections are replaced by a pointer to the English README's
"Distribution & Installation Options", with a fork notice at the top
that says the file is upstream's and not maintained here; the badges by
the English README's license badge. The usage sections stay as they
are. Not translated: the English README is the one kept current, and a
second copy of its installation steps would go stale the same way
(the checksum order changes with the next release, note 14). Not deleted
either: the usage part is still right, and links to the file keep
working.

### `fork/releases/`

`README.md`: the release procedure and the checklist before and after the
tag. `aursu.1.md`: the text of the first release, in this pull request
because the GitHub Release workflow reads it from the tagged commit.

## Decisions and alternatives

- **Tag `RELEASE.<time>.aursu.N`** (Alexander, 2026-11-30), as the
  server: aursu/mc carries all of upstream's `RELEASE.<time>` tags, and a
  fork tag without the suffix could not be told from them.
- **`mc update` left pointing at `dl.min.io`.** It fails there (410) and
  changes nothing. Pointing it at this fork's releases needs signed
  binaries and a download location, which the fork does not publish; the
  README says to update by pulling an image. Revisit if binaries are
  published.
- **Not kept "for upstream merges":** upstream is archived; the files
  removed only reach upstream's infrastructure.
- **amd64 only**, as the server image (decided 2026-11-23).

## Tests (build server)

- `docker build -f Dockerfile.release --build-arg
  RELEASE=RELEASE.2026-11-30T00-00-00Z.aursu.1`: `mc --version` prints
  `mc version RELEASE.2026-11-30T00-00-00Z.aursu.1
  (commit-id=a6bb3f62…)`, the commit built.
- `image-smoke.sh` against the image: every step passed; AWS answered
  `307 Temporary Redirect` over TLS; the control failed in TLS (x509).
- The comparison with the reference image above.
- `actionlint` on the two workflows.
- CI of this pull request: the `Release image` job builds and runs the
  checks (no push on a pull request).
