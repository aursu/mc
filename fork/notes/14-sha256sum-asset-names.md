# 14 — release checksum files name the asset

Date: 2026-12-03.

## What

- `.github/workflows/release-binaries.yml`: `mc-linux-<arch>.sha256sum`
  holds `<sha256>  mc-linux-<arch>`, the output of `sha256sum` on the
  asset, instead of `<sha256>  mc`. The download check saves the files
  under their asset names and runs `sha256sum -c` on the checksum file as
  published.
- Note 11 points here.

From the next release (after aursu.4). Published assets are not changed.

## Why

With `<sha256>  mc`, the usual check of a GitHub Release asset fails:

```sh
curl -fLO …/mc-linux-amd64
curl -fLO …/mc-linux-amd64.sha256sum
sha256sum -c mc-linux-amd64.sha256sum   # mc: No such file or directory
```

It passes only after renaming the binary to `mc`.

Note 11 kept `mc` "as upstream's did". That premise was wrong: upstream's
`mc.sha256sum` is the update information, `<sha256> mc.<release tag>`
(`cmd/update-main.go`: "mc.sha256sum holds `<sha256> mc.<release tag>`";
the server image's `/usr/bin/mc.sha256sum`, aursu/minio note 17); after a
download saved as `mc`, `sha256sum -c` on it fails as well.

Nothing automated reads the name in these files: the site
(`aursu.github.io`, `pages.yml`) takes the first field, the hash, and
writes its own `<sha256> mc.<tag>` update information; `mc update` reads
the site's file (note 13); only this workflow's download check renamed
the file to `mc`.

The same change in aursu/minio (its note 90, #134).

## Consequences

- **The site's install instructions** (`downloads/mc/index.md`) rename
  the binary before `sha256sum -c`. They follow the newest release, so
  they change in a pull request to `aursu.github.io` merged after the
  next mc release: download, `sha256sum -c`, then rename.
- **This repository's `README.md`** ("Binary Download") saved the
  checksum file as `mc.sha256sum` and renamed the binary to `mc` before
  `sha256sum -c`: right up to aursu.4, broken from the next release. It
  changes the same way (keep the asset names, check, then rename), in a
  pull request held until the next release. The minisign check below it
  needs no change: the signature covers the content, not the file name.
  (Added 2026-12-05.)

## Client-visible change (for the release notes)

- **The `.sha256sum` files on the Release name the binary as published**
  (`<sha256>  mc-linux-<arch>`): `sha256sum -c mc-linux-<arch>.sha256sum`
  works right after the download. Up to aursu.4 they named it `mc`.

## Alternatives rejected

- **Keep `mc` and document the rename:** it keeps a check that fails by
  default, for a format nothing needs.
- **Rewrite the published checksum files:** the hashes are right, and the
  site's instructions for those releases rename first.

## Tests

The workflow runs only on a tag. The same two steps as in aursu/minio
#134, run on stand-in files: the checksum lines name the assets;
`sha256sum -c` passes on the files as downloaded; the first field is the
hash the site takes; the old format fails the same check.
