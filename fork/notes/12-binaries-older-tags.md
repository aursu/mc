# 12 — Release binaries for tags made before note 11

Date: 2026-12-01.

## What

`.github/workflows/release-binaries.yml`, job "Build":

1. **The recipe and the source come from different checkouts.**
   `Dockerfile.release` is taken from the ref the run is on (`recipe/`,
   sparse checkout). The source is taken from the tag (`src/`, the build
   context). When `release-image.yml` calls the workflow for a tag push,
   the two are the same commit. When it is run by hand, the recipe is
   `master`'s.
2. **New check "Same as the release image":** `mc-linux-amd64` must be
   byte-identical to `/usr/bin/mc` of the published
   `ghcr.io/aursu/mc:<tag>`. Otherwise the run fails before anything is
   attached.

## Why

The first run (by hand for `RELEASE.2026-12-01T08-16-46Z.aursu.3`, run
46608618313) failed: `target stage "dist" could not be found`. The
workflow built with the tag's own `Dockerfile.release`, and a tag made
before note 11 has no `dist` stage. Note 11 claimed the workflow could
attach binaries to an older release. That claim is corrected there.

Building an old tag with a newer recipe is right only if the result is the
release's own build. The image check proves that for amd64: the binary is
the one users already got in the image. The arm64 binary comes from the
same `go build` with only `GOARCH` changed, and its version stamp is
checked on an arm64 runner.

If a later recipe changes the build (another Go version, other flags), the
amd64 binary of an older tag no longer matches its image. The run then
fails instead of attaching a binary the release never had.

## Alternatives rejected

- **Binaries only from aursu.4 on.** The documentation links to
  `releases/latest/download/`, which would answer 404 until the next
  release.
- **Copy the amd64 binary out of the image instead of building it.** That
  works for amd64 only; arm64 still has to be built, and building both
  the same way keeps one path.

## Tests

On the build server: the aursu.3 tag cloned clean (no changes, nothing
untracked), built with `master`'s `Dockerfile.release` passed separately
(`--target dist`, context = the clone): `mc-linux-amd64` sha256
`97dda951…`, the same as `/usr/bin/mc` in
`ghcr.io/aursu/mc:RELEASE.2026-12-01T08-16-46Z.aursu.3`.

The recipe must stay outside the build context. With `Dockerfile.release`
copied into the clone, Go stamped `vcs.modified=true` and the binary
differed (`09ff2638…`). That is why the workflow checks the recipe out
into its own directory.

actionlint 1.7.7: clean.
