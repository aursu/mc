# 25 — `idp ldap accesskey sts-revoke` revokes LDAP sessions; help fixes

Date: 2026-12-21. Reported by the operator and docs fork (Karl, items 1, 2
and 4).

## What

- `mc idp ldap accesskey sts-revoke ALIAS USER` calls `RevokeTokensLDAP`
  (`POST …/revoke-tokens/ldap`) instead of `RevokeTokens`
  (`…/revoke-tokens/builtin`).
- The `--self` examples of `mc admin accesskey sts-revoke` and
  `mc idp ldap accesskey sts-revoke` add `--all`.
- `---expiry-duration` in the examples of `mc admin accesskey edit` and
  `mc idp ldap accesskey edit` loses its third dash.
- The examples of `mc idp openid accesskey enable` and `disable` say
  "OpenID access key", not "LDAP access key".

## Why

The server takes the user of a `builtin` request as written; for `ldap` it
resolves a login name to the user's DN, under which the sessions are
stored. So `mc idp ldap accesskey sts-revoke myminio bobfisher --all`, the
help's own example 2, revoked nothing and printed "Successfully revoked all
STS accounts for user bobfisher". Measured against the published server
aursu.19 with the upstream test directory: after that command from mc
aursu.9 (`fb598dfc`), the LDAP user's session still listed buckets (200);
with this change it is refused (403 `InvalidAccessKeyId`). With the full DN
and with `--self --all` both versions revoke.

`--self` alone fails `checkSTSRevokeSyntax` ("Exactly one of --all or
--token-type must be specified"), so the examples showing it alone could
not be run as written.

## Alternatives rejected

- **Let the server treat `builtin` requests for an LDAP name as LDAP.** The
  provider in the path is how the client says whose user it names; an
  internal user and an LDAP user may share a name.
- **Drop the requirement of `--all` with `--self`.** The server needs one of
  them (`fullRevoke` or a type) for a named user; keeping one rule for both
  forms is simpler to explain.

## Files

- `cmd/idp-ldap-accesskey-sts-revoke.go`: `RevokeTokensLDAP`; example 4.
- `cmd/admin-accesskey-sts-revoke.go`: example 3.
- `cmd/admin-accesskey-edit.go`, `cmd/idp-ldap-accesskey-edit.go`: the
  typo.
- `cmd/idp-openid-accesskey-enable.go`, `cmd/idp-openid-accesskey-disable.go`:
  example text.
