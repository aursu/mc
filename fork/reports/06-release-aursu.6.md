# 06 — Release RELEASE.2026-12-09T11-44-12Z.aursu.6

Date: 2026-12-09.

| | |
|---|---|
| Tag | `RELEASE.2026-12-09T11-44-12Z.aursu.6` (annotated, "mc --version is one line; mc support inspect works in containers; madmin-go and msgp in step with the server") on `master` `3f69bc89` (#29's merge) |
| Image | `ghcr.io/aursu/mc:RELEASE.2026-12-09T11-44-12Z.aursu.6`, also `:latest` |
| Digest | `sha256:6ae4a2f17f5baae833bc768c9b29acb88a9a8131f89f2a1727b1d84244e41479` (both tags) |
| Package | public: the manifest is served to an anonymous token (HTTP 200) |
| `mc --version` | `mc version RELEASE.2026-12-09T11-44-12Z.aursu.6 (commit-id=3f69bc89b5d47000e83f5e38e788d99dfad2b78f); go1.27.4 linux/amd64` |
| Workflow | "Release image" run `48294411365`, started by the tag push: Build/check/publish (version stamp and smoke test), GitHub Release, Release binaries (Build, Check on arm64, Attach): all green on the first attempt |
| GitHub Release | published 2026-12-09 11:47:43 UTC, title and text from `fork/releases/aursu.6.md`, latest |
| Binaries | `mc-linux-amd64` (32194720 B, sha256 `36a0caaa…`), `mc-linux-arm64` (29622432 B, `3a2e06e3…`), each with `.sha256sum` and `.minisig` |
| Since aursu.5 | #22, #25 (docs), #26 (note 16), #27 (note 17), #28 (release text, base re-pin), #29 (note 18) |

## What is in it

- **`mc --version` is one line** (#29, note 18):
  `mc version <tag> (commit-id=<commit>); <go> <os>/<arch>`, in one write.
  `-vv` prints the old first two lines, `-vvv` the old four lines byte for
  byte, `--copyright` the copyright and license (alone, or after the
  version). The release checks read the one line without `| head -n 1`;
  that pipe under `pipefail` had failed three runs of "Release image" with
  `write /dev/stdout: broken pipe`.
- **`mc support inspect` works without `SHELL`** (#27, note 17): the shell
  is named from `/proc/<ppid>/comm` before `ps`, and an unknown shell no
  longer ends the command. In this image and the server image (no `ps`,
  no exported `SHELL`) inspect used to exit before any request.
- **madmin-go and msgp in step with the server** (#26, note 16):
  `v3.0.110-aursu.2` and `v1.6.5-aursu.3`. No command changes its
  behaviour: mc reads admin answers as JSON, and msgp's runtime is
  unchanged.
- **Runtime base** `9-ubi-micro` re-pinned to
  `sha256:56beb2865c39f46979f2f200b44001d285ca082c6ef677cd9be87d59217df681`
  (#28), the digest aursu/minio pins.

## Checklist before the tag (`fork/releases/README.md`)

| Check | Result |
|---|---|
| `govulncheck` v1.10.0, `./...`, Go 1.27.4, on `3f69bc89` | **No vulnerabilities found** |
| OSV, `github.com/minio/mc` | no entries |
| Library advisories outside OSV | the moved modules are the forks aursu/minio-madmin-go and aursu/msgp: no repository advisories there or upstream; GitHub Go advisories published since 2026-12-05: none for a module in `go.sum` |
| Base images | `golang:1.27.4@5f1b98fa…`, `9.9-minimal@96aef884…`, `9-ubi-micro@56beb286…` resolve; the old `9-ubi-micro` pin was gone (Sunday rebuild 2026-12-06) and is replaced by #28 |
| Release text | `fork/releases/aursu.6.md` in `master` (#28); no skip-ci marker on the tagged commit |

CI of the merged PRs: every job green in the end; "Test on macos-15" passed on #26
(145 tests) and #29 (161 tests) and got no runner on #27 (twice) and #28
(cancelled after 15 minutes, no steps run; merges do not wait for it). #28's "Release image" failed twice on
the pipe race above (version stamp, then the smoke test) and passed on
rerun; #29 removed the cause.

## Check of the published release

On the build server, everything downloaded from GitHub and ghcr:

- `:<tag>` and `:latest` resolve to the same digest; anonymous manifest
  HTTP 200. `mc --version`, `-vv`, `-vvv`, `--copyright` print as designed.
- **Binaries**: `sha256sum -c` OK for both; `minisign -V` with the fork's
  key: "Signature and comment signature verified", trusted comment
  `mc-linux-<arch> RELEASE.2026-12-09T11-44-12Z.aursu.6`.
  `mc-linux-amd64` equals `/usr/bin/mc` of the image (`36a0caaa…`);
  `releases/latest/download/mc-linux-amd64` serves the same file.
- **The site**: after a Pages run of aursu/aursu.github.io (run
  `48296125906`, by hand), `client/mc/release/linux-{amd64,arm64}/mc.sha256sum`
  name aursu.6 with the binaries' hashes (fetched without a query string).
- **Self-update**: the published aursu.5 binary, `mc update` → "mc updated
  to version RELEASE.2026-12-09T11-44-12Z.aursu.6 successfully" (exit 1
  after an update, as upstream); then `mc --version` prints aursu.6 and the
  file's sha256 is `36a0caaa…`.
- **#27 on the published image**: against server aursu.11, uid 1000, no
  `SHELL`: `mc support inspect …/xl.meta` started directly by `docker exec`
  and through bash with a wildcard, exit 0 both.

## After the tag

- aursu/console #39 (its note 27): the mc `replace` pins this release.
- aursu/minio (its note 124): the mc and console `replace`s and
  `install-mc.sh` pin it; the server image ships it from aursu.12.
