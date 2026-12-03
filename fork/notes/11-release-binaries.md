# 11 — Release binaries for Linux amd64 and arm64

Date: 2026-12-01.

## What

1. **`Dockerfile.release`** builds `mc` for `linux/amd64` and
   `linux/arm64` in the `build` stage, with the same ldflags (release
   stamp, commit) and flags (`CGO_ENABLED=0 -tags kqueue -trimpath`) as
   before. The image's `/usr/bin/mc` is the build for the build's own
   architecture, so the image does not change. A new stage `dist` holds
   only the two binaries:

       docker build -f Dockerfile.release --target dist --output type=local,dest=dist .

2. **`.github/workflows/release-binaries.yml`**, for a release tag:
   - **build**: checks out the tag, builds `dist`, checks both files are
     static ELF executables of their architecture, checks that the amd64
     binary prints `mc version <tag> (commit-id=<tagged commit>)`, and
     writes `mc-linux-<arch>.sha256sum` as `<sha256>  mc` (up to aursu.4;
     from the next release `<sha256>  mc-linux-<arch>`, note 14);
   - **check-arm64**: on an `ubuntu-24.04-arm` runner, the same version
     check for the arm64 binary;
   - **attach**: uploads the four files to the tag's GitHub Release, then
     downloads them by the Release URL and checks them with `sha256sum -c`
     and against the built files.

   It is called by `release-image.yml` after the GitHub Release is created,
   ~~and it can be run by hand with a tag for an older release.~~
   **Correction (2026-12-01):** not for a tag made before this change: the workflow
   built with the tag's own `Dockerfile.release`, which has no `dist` stage
   there. The first run, for aursu.3, failed with `target stage "dist" could
   not be found`. Fixed in note 12.
   Attached files that are identical are left alone. If they differ, the
   run fails, unless `replace` is set.
3. **`release-image.yml`**: calls it (job "Release binaries") for a tag.
4. **README**: "Binary Download" with the
   `releases/latest/download/mc-linux-<arch>` commands, and the checksum
   check. **`fork/releases/README.md`**: the after-the-tag check includes
   the binaries.

## Why

Alexander decided on 2026-12-01 that the fork's documentation, published
at aursu.github.io and built from aursu/docs, offers downloads. These are
links to GitHub Release assets by the stable URL
`https://github.com/aursu/<repo>/releases/latest/download/<asset>`. The
platforms are Linux amd64 and arm64 only, with no RPM or DEB. Upstream
served `mc` from `dl.min.io`, which answers 410, so the only way to get the
fork's `mc` without Docker was to build it.

The asset names follow upstream's download layout, so the documented
commands stay familiar. The parallel session agreed them for the
documentation. Upstream's `…/linux-amd64/mc` becomes `mc-linux-amd64`,
because one Release cannot hold two files called `mc`. The `.sha256sum`
file names `mc`, as upstream's did, because the documented install saves
the download as `mc`. (The premise was wrong, and the name changed: note
14.)

## Alternatives rejected

- **A separate build for the binaries** (`make build`, goreleaser). Two
  recipes would drift. The `dist` stage is the image's build, and the amd64
  binary is byte-identical to the image's `/usr/bin/mc` (measured below).
- **Build in `release-image.yml`'s image job and pass the files on.** An
  older tag could then get binaries only by rerunning the image job, which
  pushes the image again. A separate workflow attaches to any tag and
  leaves the image alone. (**Correction (2026-12-01):** any tag only
  since note 12.)
- **arm64 check under QEMU.** A native `ubuntu-24.04-arm` runner is free
  for public repositories and needs no emulation setup.
- **Other platforms** (darwin, windows, other Linux architectures):
  Alexander chose Linux amd64 and arm64 only.

## Found while testing

`mc` names itself after its file: run as `mc-linux-amd64`, it prints
`mc-linux-amd64 version …`. The version checks run each binary as `mc`,
the name the documented install gives it.

## Tests

On the build server, the branch built with
`RELEASE=RELEASE.2026-12-01T08-16-46Z.aursu.3`:

- `--target dist`: two files, `mc-linux-amd64` (32 MB) and `mc-linux-arm64`
  (30 MB). `file`: static ELF x86-64 and ARM aarch64. `go version -m` of
  the arm64 file: `GOARCH=arm64`, `vcs.revision` = the branch commit.
  The amd64 binary prints the tag and the commit.
- The default target (the image) at the same commit: `/usr/bin/mc` has the
  same sha256 as `mc-linux-amd64` (`44fa8a22…`), mode 0711 root, image
  76.8 MB as before, and `mc --version` is unchanged.
- actionlint 1.7.7: both workflows clean.

The workflow itself runs for the first time after the merge: by hand for
`RELEASE.2026-12-01T08-16-46Z.aursu.3`, which then gets its binaries. That
run is recorded in the aursu.3 release report.
**Correction (2026-12-01):** that run failed (see above); note 12.
