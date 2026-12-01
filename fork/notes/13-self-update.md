# 13 — mc update from the fork's releases, signature required

Date: 2026-12-01.

## What

`cmd/update-main.go`:

- **Release information**: `mcReleaseURL` is
  `https://aursu.github.io/client/mc/release/<os>-<arch>/` instead of
  `dl.min.io` (410). The file there, `mc.sha256sum`, keeps dl.min.io's
  format, `<sha256> mc.<release tag>`. aursu/aursu.github.io's Pages
  workflow publishes it from the latest aursu/mc GitHub Release.
- **Release tag check**: `parseReleaseData` accepts only a tag of the
  form `RELEASE.<UTC time>[.<suffix>]{0,2}`, because the tag goes into the
  download URL.
- **Binary**: by default the GitHub Release asset
  `https://github.com/aursu/mc/releases/download/<tag>/mc-<os>-<arch>`.
  With a custom release information URL (`mc update <url>`, a mirror) the
  binary stays next to that file as `mc.<tag>`, as on dl.min.io.
- **Signature**: always checked. It is the binary URL + `.minisig`. For a
  mirror that is the same file dl.min.io's layout had (`mc.<tag>.minisig`).
  The public key defaults to the fork's release key
  (`RWTvgOld+/06Lrk1N2l2Xl/dlFuXqfNFB94zvnrREww9vLNQix3OIt16`, key ID
  `2E3AFDFB5DE980EF`, shared with aursu/minio). `MC_UPDATE_MINISIGN_PUBKEY`
  replaces it, and an empty value does not turn the check off. Before, the
  signature was checked only when that variable was set, which it never was
  by default.
- **In a container**: the update notice and `mc update` name
  `docker pull ghcr.io/aursu/mc:<tag>` (was `minio/mc`), and `mc update`
  stops there. Before, it went on to "download" the text
  `docker pull …` as a URL.
- **Messages and exit status**: the messages name the full tag
  (`…Z.aursu.N`), not the time alone. A refused checksum or signature is an
  error, so mc exits 255. Before, mc printed it as a status line and exited
  1, the same as after a successful update.

`.github/workflows/release-binaries.yml` signs both binaries with minisign
after the image comparison. The secret is `MINISIGN_SECRET_KEY`, which
`release-image.yml` passes with `secrets: inherit`. The trusted comment is
`mc-linux-<arch> <tag>`. The workflow attaches `mc-linux-<arch>.minisig`,
and its download check verifies the signature as well. README: `mc update`
and the signature check. `fork/releases/README.md`: the after-tag check
includes the signatures and the release information files.

## Why

Alexander's go (2026-12-01), together with the server's self-update
(aursu/minio note 78). `mc update` and the start-up update notice queried
`dl.min.io`, which answers 410. Since #15 (note 11) the fork publishes Linux
binaries on its GitHub Releases, so there is something to update to. An
update must be the fork's own binary: the checksum comes from the same
place as the binary, so the signature is what proves it. That is why the
check is no longer optional.

## Alternatives rejected

- **Binaries on the site next to the information file** (dl.min.io's
  layout, no code change for the binary URL): the site would have to
  carry 30 MB binaries per release and architecture. GitHub Releases
  already serve them, and the site stays small. The mirror layout still
  works for a custom URL.
- **Keep the signature optional**: then anyone who can serve the
  information file and the binary (a hijacked mirror or DNS) can replace
  `mc`.
- **A separate key for mc**: Alexander chose one key for aursu/minio and
  aursu/mc.

## Tests

On the build server, `golang:1.27.4`:

- Unit tests (`cmd/update-main_test.go`):
  - `TestParseReleaseDataTag`: the fork's and upstream's tags are
    accepted; a path in the tag, too many fields, another program's name,
    or a bad time is refused;
  - `TestGetDownloadURL`: the GitHub URL by default, the mirror layout for
    a custom URL, and the `ghcr.io/aursu/mc` pull inside a container (run
    both with and without `/.dockerenv`);
  - `TestReleaseInfoURL`.
- `go vet`, `go test ./...`, gofumpt v0.9.2, `make lint` (golangci-lint
  v2.15.0, 0 issues), `govulncheck` v1.10.0 (no vulnerabilities).
- Live, an old build (`…T00-00-00Z.aursu.2`) updated from a local mirror
  serving a newer build (`…T09-00-00Z.aursu.9`), its `mc.sha256sum` and a
  signature made with a test key:

  | case | result |
  |---|---|
  | test key in `MC_UPDATE_MINISIGN_PUBKEY` | updated, `mc --version` prints `…aursu.9`; exit 1 (as upstream after an update) |
  | default key (the fork's) | "signature verification failed", binary unchanged, exit 255 |
  | binary changed after the checksum | "wrong checksum", unchanged, exit 255 |
  | no `.minisig` | "signature loading failed … 404", unchanged, exit 255 |
  | `MC_UPDATE_MINISIGN_PUBKEY=` (empty) | the default key is used: refused, exit 255 |
  | with `/.dockerenv` | prints `docker pull ghcr.io/aursu/mc:…aursu.9`, binary unchanged |
  | default URL | "404 Not Found" for `aursu.github.io/client/mc/release/linux-amd64/mc.sha256sum`: not published yet |

- `actionlint` 1.7.7: both workflows clean.

The path with the real key and the site runs after this merge. A run by
hand of `release-binaries.yml` for aursu.3 attaches the signatures; its
binaries are identical and stay as they are. The site then publishes the
information files, and an older build updates to aursu.3. That run is
recorded in the release report of the next mc release.
