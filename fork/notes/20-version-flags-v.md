# 20 — `-v` and `--version` with a command are refused too; version flags need no configuration

Date: 2026-12-10. Follows note 19, and the server's note 128 (aursu/minio),
from an external review of the server (review 07) whose item 1.3 applies to
mc as well.

## What

- **`-v` and `--version` are mc's own flag** (`mcVersionFlag`,
  `app.HideVersion`), like `-vv`, `-vvv` and `--copyright`. The cli package
  printed them before `registerBefore` ran, so note 19's check had a way
  around it. Measured on `master` (`6db72726`): `mc -v alias list`,
  `--version bogus`, `-v -vv alias list`, `-v --copyright alias list` and
  `-v -vvv bogus` printed a version and exited 0 without running anything.
  They now exit 1: "`alias`: -v, -vv, -vvv and --copyright take no command
  or argument". The message is printed twice, as in note 19.
- **The version flags return from `registerBefore` before the
  configuration is set up.** `-vv`, `-vvv` and `--copyright` went through
  `migrate`, `initMC` and `checkConfig`. They created `~/.mc` and failed
  with a read-only home: `mc -vv` exited 1 with "Unable to save new mc
  config … permission denied", while `mc -v` worked. Now none of the
  version flags touches the configuration, and `mc -vv` works with a
  read-only home.
- Without arguments the output is unchanged (note 18's table). In the help,
  `--version, -v` now comes before `--help` instead of after it.

## Why

The version flags print and exit. A command next to one was either
refused (note 19) or silently skipped, depending on which flag was used;
now it is always refused. Printing a version should not need a writable
configuration directory: the old `mc --version` did not, and `-vvv` is
meant to print exactly its output.

## Alternatives rejected

- **Leave `-v` with the cli package:** the check of note 19 keeps a way
  around it.
- **Only refuse in `registerBefore` and keep the set-up for the version
  flags:** `mc -v` would then create `~/.mc` as `-vv` did, and fail with a
  read-only home.

## Files

- `cmd/main.go`:
  - `mcVersionFlag`, `versionAsked`;
  - `registerBefore` refuses a command and returns before the set-up;
  - the action prints for `--version`;
  - `registerApp` sets `HideVersion` and no longer sets `cli.VersionFlag`
    or `cli.VersionPrinter`.
- `cmd/version-output_test.go`:
  - `TestVersionFlagsWithCommand`: five more cases with `-v` and
    `--version`;
  - `TestVersionFlagsNeedNoConfig`: `-v`, `--version`, `-vv`, `-vvv`,
    `--copyright` and `-v --copyright` leave a `--config-dir` that does not
    exist uncreated.

## Tests

On a Linux build host with `golang:1.27.4`:

- The version tests pass. Three mutations are caught:
  - the set-up runs again;
  - `--version` is not counted as a version flag;
  - `HideVersion` is removed, which makes the flag definition panic.
- The built binary:
  - every case above;
  - `mc bogus` and `mc ""` unchanged (exit 1);
  - with a read-only `HOME`, `mc -v` and `mc -vv` exit 0.
- `go vet`; golangci-lint v2.15.0 on `./cmd/...`: 0 issues. typos 1.50.2
  on the changed files: nothing new. Two misspellings in older comments
  of `cmd/main.go` ("accesible", "messges") are left as they are.
