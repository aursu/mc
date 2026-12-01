mc update works again, with signed binaries

### mc update

- `mc update` replaces a downloaded `mc` with the latest release again (#18). It reads the release information from `https://aursu.github.io/client/mc/release/<os>-<arch>/mc.sha256sum` and downloads `mc-<os>-<arch>` from this repository's GitHub Release. Then it checks the file's SHA-256 and its minisign signature with the release key `RWTvgOld+/06Lrk1N2l2Xl/dlFuXqfNFB94zvnrREww9vLNQix3OIt16`. Before, `mc update` and the update notice queried `dl.min.io`, which no longer answers.
- The signature check is always on. `MC_UPDATE_MINISIGN_PUBKEY` can name another key, but an empty value does not turn the check off. `mc update <url>` still takes a mirror in the `dl.min.io` layout, and its binary must be signed too.
- `mc update` exits with a non-zero status when the checksum or the signature is refused, and its messages show the full release tag.
- In a container, `mc update` prints `docker pull ghcr.io/aursu/mc:<tag>` and stops.

This is the first release that can update itself: `RELEASE.2026-12-01T08-16-46Z.aursu.3` and older still look for `dl.min.io`, so replace them once by hand.

### Downloads

- Linux binaries for `amd64` and `arm64` are attached to each release: `mc-linux-amd64` and `mc-linux-arm64`, with a `.sha256sum` file and a minisign signature (`.minisig`) each (#15, #16, #18). `mc-linux-amd64` is the same file as `/usr/bin/mc` in the container image. The newest release is always at `https://github.com/aursu/mc/releases/latest/download/mc-linux-<arch>`.

No dependency changes since `RELEASE.2026-12-01T08-16-46Z.aursu.3`.
