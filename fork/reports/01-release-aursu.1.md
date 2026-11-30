# 01 — Release RELEASE.2026-11-30T08-55-22Z.aursu.1

Date: 2026-11-30. The fork's first release.

| | |
|---|---|
| Tag | `RELEASE.2026-11-30T08-55-22Z.aursu.1` (annotated) on `master` `564e9111` (#8's merge) |
| Image | `ghcr.io/aursu/mc:RELEASE.2026-11-30T08-55-22Z.aursu.1`, also `:latest` |
| Digest | `sha256:3e6678ef869a252a0143a8ac06623a4d455a45f52f11b36290ddb9a24813800d` (both tags) |
| Package | public: the manifest is served to an anonymous token (HTTP 200) |
| `mc --version` | `RELEASE.2026-11-30T08-55-22Z.aursu.1 (commit-id=564e91119e0345d38970b03744a497ead67016b5)`, `go1.27.4 linux/amd64` |
| Workflow | "Release image" run `46386278317`: build, version stamp, smoke test against `ghcr.io/aursu/minio:…aursu.5`, publish, GitHub Release; all green |
| GitHub Release | created by the run, title and text from `fork/releases/aursu.1.md` |
| Base | upstream `master` `77f82e18` (two commits after `RELEASE.2025-08-13T08-35-41Z`) |
| Pull requests | #1–#8 |

## What is in it

- **CI** (#1, note 01): Actions enabled, runners pinned, the test server
  from the aursu/minio image.
- **Toolchain** (#2, #3, notes 02, 03): Go 1.27.4, golangci-lint v2.15.0,
  upstream's `tool` block removed, 31 lint findings fixed.
- **Security** (#4–#7, notes 04–07): `govulncheck` 12 → 0.
  - GO-2026-6865 (`klauspost/compress` → 1.20.5) is the one `mc` could
    reach: a hostile endpoint crashed `mc` with one zstd response.
    Reproduced against the old version, refused with the new one (note 05).
  - x/net, x/text (#4), grpc (#6), prometheus (#7): not reachable from
    `mc`; updated so that the gate reads 0.
- **Release image and workflows** (#8, note 08): `Dockerfile.release` from
  source with the last official image's layout; upstream's release
  pipeline removed; README points to the fork's image.

## Checklist before the tag (`fork/releases/README.md`)

| Check | Result |
|---|---|
| `govulncheck` v1.10.0, `./...`, Go 1.27.4 | **No vulnerabilities found** (build server on #7's tree; VulnCheck green on #7 and #8) |
| OSV, `github.com/minio/mc` | no advisories |
| Library advisories outside OSV (GitHub advisories since 2026-06) | `klauspost/compress`: GHSA-fpmh (fixed 1.20.2), GHSA-259r (fixed 1.18.7) — both below 1.20.5. `grpc-go`: GHSA-2v4p (fixed 1.84.0), GHSA-qc2q, GHSA-vp52 (1.83.1), GHSA-hrxh (1.82.1) — all at or below 1.84.0. `prometheus/prometheus`, `client_golang`, `common`: none |
| Base images | the three digests in `Dockerfile.release` resolve in their registries (`docker buildx imagetools inspect`) |
| Release text | `fork/releases/aursu.1.md` in `master` with #8 |

## Check of the published image

On the build server, the image pulled from ghcr:

- `mc --version` prints the tag and `564e9111`; `:latest` is the same
  image.
- Before the tag, the same `Dockerfile.release` built with a test release
  name passed `fork/test/bin/image-smoke.sh` (round trip, admin call, TLS
  to AWS with the image's CA bundle and the control without it) and the
  layout comparison with the 2025-08-13 image (note 08). The release run
  passed the same smoke test.

## After the tag

- aursu/minio #105 pins this release in `buildscripts/install-mc.sh` (its
  note 69), with a fix of that script's version stamp for tags with a
  suffix. The server image ships this `mc` from its next release on.
