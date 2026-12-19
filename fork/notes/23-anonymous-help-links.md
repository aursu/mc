# 23 — `mc anonymous --help` lists `links`

Date: 2026-12-19. Found in the documentation audit of aursu/docs (R4).

## What

The USAGE of `mc anonymous --help` gets the line
`mc anonymous [FLAGS] links TARGET`, after `list TARGET`.

## Why

`mc anonymous links TARGET` works: `checkAnonymousSyntax` accepts it and
`mainAnonymous` runs it (`cmd/anonymous-main.go`). Example 9 of the same help
shows `--recursive links s3/shared/`. Only the USAGE left it out, so the help
contradicted itself. Measured on `master` `fb598dfc`
(`RELEASE.2026-12-15T01-27-25Z.aursu.9`): the USAGE lists `set`, `set-json`,
`get`, `get-json` and `list`.

The documentation page `mc-anonymous-links.rst` already describes the
command, so it does not change.

## Alternatives rejected

- **Leave it to example 9.** A reader of the USAGE does not see that the
  command exists, and the example does not say that it takes one TARGET.

## Files

- `cmd/anonymous-main.go`: one USAGE line in `anonymousCmd`'s help template.
