# 24 — `--expiry-duration` parses its value

Date: 2026-12-21. Reported by the operator and docs fork (Karl, item 3).

## What

`--expiry-duration` of `mc admin accesskey create` and `edit`, and of
`mc idp ldap accesskey create`, `create-with-login` and `edit`, and of
`mc idp openid accesskey edit` (all through `commonAccesskeyCreate`,
`commonAccesskeyEdit` and the create-with-login path), is read
with mc's own `ParseDuration`, which takes the units of Go's
`time.ParseDuration` and also `d`, `w` and `y`. A value that does not parse,
or is zero or negative, ends mc with an error naming the value.

## Why

The flag is a `cli.StringFlag`, read with `ctx.Duration`. `minio/cli`
v1.24.2 parses it with `time.ParseDuration` and returns 0 on any error
(`lookupDuration`), and 0 means "no expiry". So `--expiry-duration 7d`,
the natural way to write a week, made a key that never expires, and on
`edit` left the expiry as it was, both without a word.

Measured against the published server aursu.19 with mc aursu.9
(`fb598dfc`): `create … --expiry-duration 7d` gave a key without
expiration; `edit … --expiry-duration 2d --description edited` changed the
description and not the expiration. With this change: expiration 7 days
and then 2 days ahead. `abc`, `0s` and `-1h` are refused.

## Alternatives rejected

- **Make the flag a `cli.DurationFlag`.** It parses with
  `time.ParseDuration` too: `7d` would then be a parse error of the whole
  command line, and days would still not be accepted.
- **Accept 0 as "no expiry".** Without the flag there is no expiry already;
  an explicit 0 or a negative value is a mistake, and the server would
  refuse a past expiry anyway.

## Files

- `cmd/idp-ldap-accesskey-create.go`: `expiryDuration`, used by
  `accessKeyCreateOpts`.
- `cmd/idp-ldap-accesskey-edit.go`: `accessKeyEditOpts` uses it.
- `cmd/accesskey-expiry-duration_test.go`: the values that parse.
