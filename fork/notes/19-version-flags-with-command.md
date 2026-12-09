# 19 — -vv, -vvv and --copyright take no command

Date: 2026-12-09. Fixes a gap of note 18 (#29, aursu.6).

## What

`registerBefore` (`cmd/main.go`), the application's `Before`, refuses `-vv`,
`-vvv` and `--copyright` together with a command or any other argument,
before the cli package dispatches it: "`x`: -vv, -vvv and --copyright take no
command or argument", exit 1. Test `TestVersionFlagsWithCommand`
(`cmd/version-output_test.go`).

## Why

An independent check of a review of aursu/minio #169–#180 (which carried the
same version flags, server note 123) ran mc aursu.6:

| Command | aursu.6 | this change |
|---|---|---|
| `mc bogus` | exit 1, "is not a recognized command" | same |
| `mc -vv bogus` (also `-vvv`, `--copyright`) | **exit 0**, version printed, `bogus` ignored | exit 1, takes no command |
| `mc -vv alias list` (also `-vvv`, `--copyright`) | **runs `alias list`**, flag ignored | exit 1, takes no command |

`-vv`, `-vvv` and `--copyright` are flags of mc's own, read in the
application's action, which the cli package runs only when no command
matched; with a command it ran the command, and with an unknown word the
action printed the version and returned before `commandNotFound`. `-v` and
`--version` are handled by the cli package before any command and print
the version (unchanged).

The message appears twice, on standard output (the cli package prints an
error from `Before`) and on standard error (mc's `main` prints the error
`Run` returns), as for any error from `registerBefore`.

Also here: the release workflows' version check (`release-image.yml`, both
checks of `release-binaries.yml`) requires a single line
(`$version != *$'\n'*`): the pattern's `*` matched a newline, so a
multi-line output could pass (same change as aursu/minio note 127).

## Alternatives rejected

- **Print the version and exit, as `-v` does:** the command and its
  arguments would be dropped silently.
- **Check the flags in the action only:** a known command never reaches the
  action.

## Tests

On a Linux build host with `golang:1.27.4`:

- `TestVersionFlagsWithCommand` with `-race`: `-vv bogus`, `-vvv alias list`
  and `--copyright alias list` return the error; the `alias` command's action
  is replaced by a recorder and does not run. `TestVersionOutput` unchanged.
- Mutation: without the check, all three cases fail (no error; for the alias
  cases the command runs).
- The binary: the table's "this change" column, exit codes read directly;
  `-v`, `-vv`, `-vvv`, `--copyright`, `alias list` unchanged (exit 0).
- `go vet ./...`, `go test -race ./...`, golangci-lint v2.15.0: clean;
  actionlint 1.7.7 on both workflows: clean.
