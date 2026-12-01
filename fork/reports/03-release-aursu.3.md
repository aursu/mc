# 03 — Release RELEASE.2026-12-01T08-16-46Z.aursu.3

Date: 2026-12-01.

| | |
|---|---|
| Tag | `RELEASE.2026-12-01T08-16-46Z.aursu.3` (annotated, "etcd client 3.6.17") on `master` `19557a5c` (#14's merge) |
| Image | `ghcr.io/aursu/mc:RELEASE.2026-12-01T08-16-46Z.aursu.3`, also `:latest` |
| Digest | `sha256:25cd4fc76c224d6ea084c9bbe5f76bdc31f8d42d3a7d6a4b6f49cc950098e8c6` (both tags) |
| Package | public: the manifest is served to an anonymous token (HTTP 200) |
| `mc --version` | `RELEASE.2026-12-01T08-16-46Z.aursu.3 (commit-id=19557a5cc83a7fb25a73c89ddce768bb5f2c492a)` |
| Workflow | "Release image" run `46605491002`, started by the tag push: build, version stamp, smoke test, publish, GitHub Release; all green |
| GitHub Release | created by the run, title and text from `fork/releases/aursu.3.md`, latest |
| Binaries | `mc-linux-amd64`, `mc-linux-arm64` and their `.sha256sum` files, attached after the release (see below) |
| Since aursu.2 | #14 (etcd client 3.6.17, note 10; release text) |

## What is in it

- **etcd client 3.5.19 → 3.6.17** (#14, note 10), the version aursu/minio
  and aursu/console build. It closes GO-2026-6107 (CVE-2026-73500): no TLS
  handshake deadline in etcd's `NewTLSListener`. mc could not reach it,
  because it never creates an etcd client or listener. govulncheck now
  reports nothing at any level. grpc-gateway v2.29.0 (new) and genproto
  2026-08-03 are the minimum etcd 3.6.17 requires.

No code change in mc itself.

## Checklist before the tag (`fork/releases/README.md`)

| Check | Result |
|---|---|
| `govulncheck` v1.10.0, `./...`, Go 1.27.4, on `19557a5c` | **No vulnerabilities found**, none at module level either |
| OSV, `github.com/minio/mc` | no advisories |
| Library advisories outside OSV | etcd-io/etcd: every published advisory is fixed in 3.6.14 or earlier (the newest, GHSA-6vch-q96h-7gc3 and GHSA-xg4h-6gfc-h4m8 of 2026-07-23, affect ≤ 3.6.13); grpc-ecosystem/grpc-gateway: none |
| Base images | the three digests in `Dockerfile.release` resolve in their registries |
| Release text | `fork/releases/aursu.3.md` in `master` with #14 |

CI of #14: all six jobs green, macOS included.

## Check of the published image

On the build server, the image pulled from ghcr: `mc --version` prints
the tag and `19557a5c`; `:latest` has the same digest; the anonymous
manifest request answers 200.

## Release binaries

The release was the first after Alexander's decision (2026-12-01) that
the fork's documentation offers downloads: GitHub Release assets, Linux
amd64 and arm64. #15 (note 11) added them to the release workflow after
this tag was pushed, so aursu.3 got them by a run by hand.

- **First run, failed** (`46608618313`, on `master` after #15):
  `target stage "dist" could not be found`. The workflow built with the
  tag's own `Dockerfile.release`, which has no `dist` stage in aursu.3.
  Nothing was attached.
- **Fix:** #16 (note 12). The recipe is taken from the run's ref and the
  source from the tag. A new check requires `mc-linux-amd64` to be
  byte-identical to `/usr/bin/mc` of the tag's published image. Note 11's
  claim that older tags work is marked as corrected.
- **Second run, green** (`46610719382`, on #16's branch): build, image
  identity (`mc-linux-amd64` = the image's `/usr/bin/mc`, sha256
  `97dda951…`), version stamp on a native arm64 runner, upload, and the
  check of the files downloaded by the Release URL.

Assets on the Release:

| File | Size | sha256 |
|---|---|---|
| `mc-linux-amd64` | 32 080 032 | `97dda951827b2d7563c2563db453069fcb27b6c93d38f51cdc307a9fd6cb5041` |
| `mc-linux-arm64` | 29 556 896 | `a5b7406857f2286c6ec0a5ccb2d1222379523148d83b451f248ed20833144e39` |

Downloaded outside GitHub Actions by
`https://github.com/aursu/mc/releases/latest/download/mc-linux-<arch>`
and `….sha256sum`: both checksums match.

## After the tag

- aursu/minio #113 (its note 75): `install-mc.sh` pins this release, and
  `replace github.com/minio/mc => github.com/aursu/mc` at `19557a5c`, so
  the mc code linked into the server for the console is this release too.
  The server image ships it from its next release (aursu.7).
- aursu/console #34 (its note 22): the console's `replace` of mc moves to
  this release.
