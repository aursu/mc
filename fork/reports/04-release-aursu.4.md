# 04 — Release RELEASE.2026-12-01T13-56-00Z.aursu.4

Date: 2026-12-01.

| | |
|---|---|
| Tag | `RELEASE.2026-12-01T13-56-00Z.aursu.4` (annotated, "mc update works again, with signed binaries") on `master` `80b0637a` (#19's merge) |
| Image | `ghcr.io/aursu/mc:RELEASE.2026-12-01T13-56-00Z.aursu.4`, also `:latest` |
| Digest | `sha256:5af95936bfb5670d141b257ca892a6abdbc200ec76fdae17746ef1296bb97400` (both tags) |
| Package | public: the manifest is served to an anonymous token (HTTP 200) |
| `mc --version` | `RELEASE.2026-12-01T13-56-00Z.aursu.4 (commit-id=80b0637a726c9bfa54e598bdd3800d35264994d7)` |
| Workflow | "Release image" run `46661685106`, started by the tag push: build, version stamp, smoke test, publish, GitHub Release, then "Release binaries" (build, check on arm64, sign, attach); all green on the first attempt |
| GitHub Release | created by the run, title and text from `fork/releases/aursu.4.md`, latest |
| Binaries | `mc-linux-amd64` (sha256 `f00b4cc4…`), `mc-linux-arm64` (`0a9f4d87…`), each with `.sha256sum` and `.minisig` |
| Since aursu.3 | #15 (binaries, note 11), #16 (binaries for older tags, note 12), #17 (report 03), #18 (`mc update`, note 13), #19 (release text) |

## What is in it

- **`mc update` from the fork** (#18, note 13). The release information
  comes from `aursu.github.io/client/mc/release/<os>-<arch>/mc.sha256sum`,
  and the binary is the GitHub Release asset `mc-<os>-<arch>`. Its minisign
  signature (binary URL + `.minisig`) is always checked, with the fork's
  key `RWTvgOld+/06Lrk1N2l2Xl/dlFuXqfNFB94zvnrREww9vLNQix3OIt16` unless
  `MC_UPDATE_MINISIGN_PUBKEY` names another. A refused update exits 255,
  and messages show the full tag. In a container, mc names
  `docker pull ghcr.io/aursu/mc:<tag>`. aursu.4 is the first release that
  can update itself. aursu.3 and older query `dl.min.io`.
- **Signed Linux binaries** on each Release (#15, #16, #18).
  `mc-linux-amd64` is the image's `/usr/bin/mc`.

No dependency changes: `go.mod` and `go.sum` are aursu.3's.

## Checklist before the tag (`fork/releases/README.md`)

| Check | Result |
|---|---|
| `govulncheck` v1.10.0, `./...`, Go 1.27.4, on `8815ecbe` (#18's merge; #19 adds only Markdown) | **No vulnerabilities found**, none at module or package level |
| OSV, `github.com/minio/mc` | no advisories |
| Library advisories outside OSV | nothing to check: no dependency moved since aursu.3 |
| Base images | the three digests in `Dockerfile.release` resolve in their registries |
| Release text | `fork/releases/aursu.4.md` in `master` with #19 |

CI: #18 and #19 green on every job except "Test on macos-15". On both,
that job got no runner for 15 minutes and was cancelled with no steps run
(the known runner shortage, not a test result). Merges do not wait for it.

## Check of the published release

On the build server, everything downloaded from GitHub and ghcr:

- `:<tag>` and `:latest` resolve to the same digest; the manifest is served
  to an anonymous token. `mc --version` prints the tag and `80b0637a`.
- **Binaries**, by
  `https://github.com/aursu/mc/releases/latest/download/mc-linux-<arch>`:
  `sha256sum -c` OK for both; `minisign -V` with the fork's key: "Signature
  and comment signature verified", trusted comment
  `mc-linux-<arch> RELEASE.2026-12-01T13-56-00Z.aursu.4`.
  `mc-linux-amd64` is byte-identical to `/usr/bin/mc` of the image.
- **The site**: after a Pages run of aursu/aursu.github.io (run
  `46663086085`, by hand), `client/mc/release/linux-{amd64,arm64}/mc.sha256sum`
  name aursu.4 with the binaries' hashes.
- **Self-update, the real path**:
  - the published aursu.4 binary: `mc update` → "You are already running
    the most recent version", exit 0;
  - a build of `master` stamped `…T08-16-46Z.aursu.3` with the new update
    code: `mc update` → downloaded
    `…/releases/download/RELEASE.2026-12-01T13-56-00Z.aursu.4/mc-linux-amd64`,
    signature verified with the fork's key, and `mc --version` then prints
    aursu.4. The binary is byte-identical to the published one (sha256
    `f00b4cc4…`).
  - Before the tag, the same path against aursu.3: a build stamped
    `…aursu.2` updated to the official aursu.3 binary (`97dda951…`), after
    aursu.3 got its signatures by a manual run of `release-binaries.yml`
    (run `46656456619`: binaries "attached, identical", the two `.minisig`
    files uploaded).

## After the tag

- aursu/minio #123 (its note 81): `install-mc.sh` and the mc `replace` pin
  this release. The server ships it from aursu.8.
- aursu/console #35 (its note 23): the console's mc `replace` moves to this
  release.
