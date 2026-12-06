# Release texts and checklist

One file per release, `aursu.<N>.md`, for the GitHub Release page of the
tag `RELEASE.<UTC time>.aursu.<N>` (`.github/workflows/github-release.yml`,
note 08):

- line 1: a short summary; the Release title is `<tag> — <summary>`;
- the rest: the Release text, Markdown. The workflow appends the image,
  its digest and a `docker pull` line.

These texts are for people outside the project: say what changed for a
user (CVE, component, behaviour, pull request number). The internal
vocabulary of the maintenance work stays in `fork/notes/` and
`fork/reports/`.

**Order.** The file goes into `master` by pull request **before** the tag:
the workflow reads it from the tagged commit. Without it the Release text
falls back to the tag message. A text changed later is applied with the
workflow run by hand, `update: true`.

**No `[skip ci]` on the tagged commit.** GitHub skips push-triggered
workflows when the head commit's message contains `[skip ci]` (or
`[ci skip]`, `[no ci]`, `[skip actions]`, `[actions skip]`) anywhere,
body included, and a tag push counts: tagging such a commit starts no
`release-image.yml`. Pull-request workflows of a branch whose head commit
carries it do not run either. So the release-text pull request carries the
marker nowhere in its title or commit messages, not even when quoting it. If it happened anyway, run `release-image.yml` by hand on the tag
ref (aursu/minio's `aursu.6` needed that, 2026-11-30).

## Making a release

Push an annotated tag on a `master` commit:

    git tag -a RELEASE.<YYYY-MM-DDTHH-MM-SSZ>.aursu.<N> -m "<summary>" <master commit>
    git push origin RELEASE.<YYYY-MM-DDTHH-MM-SSZ>.aursu.<N>

The tag's time is the release time stamped into the binary; it is chosen
when tagging, not read from the clock. `release-image.yml` builds the
image, checks the version stamp and runs `fork/test/bin/image-smoke.sh`,
pushes `ghcr.io/aursu/mc:<tag>` and `:latest`, then creates the GitHub
Release.

## Before the tag

Each result goes into the release report (`fork/reports/NN-release-aursu.<N>.md`).

1. **Go code:** `govulncheck` v1.10.0 `./...` with Go 1.27.4 on the commit
   to be tagged: no vulnerabilities.
2. **mc advisories:** the OSV query for `github.com/minio/mc`; every
   advisory fixed or stated.
3. **Library advisories outside OSV:** for each dependency moved since the
   last release, its repository's advisories and release notes.
4. **Base images:** the `9-ubi-micro` pin in `Dockerfile.release` is set
   to the digest the tag names now
   (`docker buildx imagetools inspect quay.io/rockylinux/rockylinux:9-ubi-micro`),
   by pull request on the day of the tag. Rocky rebuilds that tag on
   Sundays at about 08:30 UTC and quay drops the old digest (aursu/minio
   note 105, aursu/operator note 18): a tag pushed after a Sunday rebuild
   with the old pin fails to build. Every other pinned digest resolves in
   its registry, not only from a local cache.
5. **Release text:** `fork/releases/aursu.<N>.md` is in `master`.

## After the tag

6. The `Release image` run of the tag is green, its "Release binaries"
   jobs included; `docker pull ghcr.io/aursu/mc:<tag>` works without
   logging in (the package is public) and `mc --version` prints the tag
   and the tagged commit; the Release page has `mc-linux-amd64`,
   `mc-linux-arm64` and their `.sha256sum` and `.minisig` files; the
   release information files `https://aursu.github.io/client/mc/release/linux-{amd64,arm64}/mc.sha256sum`
   name the new tag after the next Pages run of aursu/aursu.github.io (its
   daily schedule, or by hand), so that `mc update` finds it.
7. aursu/minio: `buildscripts/install-mc.sh` pins the new tag and commit,
   by pull request; the server image ships it with its next release.
