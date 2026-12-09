# 05 — Release RELEASE.2026-12-05T17-47-52Z.aursu.5

Date of the release: 2026-12-05. **Written 2026-12-09, after the fact**:
no report was made at the time. Everything below comes from the tag, the
workflow run, the published artefacts (checked again on 2026-12-09) and
the records of the later server work; what those do not show is said so.

| | |
|---|---|
| Tag | `RELEASE.2026-12-05T17-47-52Z.aursu.5` (annotated, "mc admin prometheus metrics --json works again; checksum files name the asset") on `master` `f10820c7` (#24's merge) |
| Image | `ghcr.io/aursu/mc:RELEASE.2026-12-05T17-47-52Z.aursu.5` |
| Digest | `sha256:5450d29a5168cee9641be519f2d43fccc285fc95ae3859943d452f9f90c558e1` |
| `mc --version` | `mc version RELEASE.2026-12-05T17-47-52Z.aursu.5 (commit-id=f10820c7c25df326a14303c54379b9be25f0283a)` (four lines, as before aursu.6) |
| Workflow | "Release image" run `47549924302`, started by the tag push; Build/check/publish, GitHub Release, Release binaries (Build, Check on arm64, Attach): all green on the first attempt |
| GitHub Release | published 2026-12-05 17:51:17 UTC, text from `fork/releases/aursu.5.md` |
| Binaries | `mc-linux-amd64` (32194720 B, sha256 `9568bc07…`), `mc-linux-arm64` (29622432 B, `24c0cefe…`), each with `.sha256sum` and `.minisig` |
| Since aursu.4 | #20 (report 04), #21 (checksum files name the asset, note 14), #23 (Chinese README points to the English one), #24 (madmin-go and msgp forks, note 15) |

## What is in it

- **`mc admin prometheus metrics <alias> … --json` no longer panics**
  ("Invalid name validation scheme requested: unset") (#24, note 15):
  madmin-go is replaced by `github.com/aursu/minio-madmin-go/v3
  v3.0.110-aursu.1`, whose parser is made with
  `expfmt.NewTextParser(model.UTF8Validation)`; tinylib/msgp by
  `github.com/aursu/msgp v1.6.5-aursu.2` (bounded allocations from claimed
  lengths), which the fork's generated code needs.
- **Checksum files name the asset** (#21, note 14):
  `mc-linux-<arch>.sha256sum` holds `<sha256>  mc-linux-<arch>`, so
  `sha256sum -c` checks the downloaded file without renaming it.
- Docs: #20, #23.

## Checklist before the tag

Not recorded at the time. What the later records show: govulncheck on mc
at `f10820c7` was clean when the server's aursu.10 was checked
(2026-12-08); the run built the image from the pinned bases and every job
passed, so the base digests resolved that day.

## Check of the published release (2026-12-09)

- The image digest above; `/usr/bin/mc` sha256 `9568bc07…` equals
  `mc-linux-amd64`.
- Binaries: `sha256sum -c` OK for both; `minisign -V` with the fork's key
  `RWTvgOld+/06Lrk1N2l2Xl/dlFuXqfNFB94zvnrREww9vLNQix3OIt16`: trusted
  comment `mc-linux-<arch> RELEASE.2026-12-05T17-47-52Z.aursu.5`.
- `--json` metrics: the server images bundle this mc from aursu.9; on
  2026-12-08 mc aursu.4 (server image aursu.8) panicked with exit 2 and mc
  aursu.5 (server image aursu.10) printed the JSON.
- Self-update from this release: on 2026-12-09 the published aursu.5
  binary updated itself to aursu.6 (report 06).

## After the tag

- aursu/console #37 (its note 25) and aursu/minio #152 (its note 101) pin
  this release; the server ships it from aursu.9.
