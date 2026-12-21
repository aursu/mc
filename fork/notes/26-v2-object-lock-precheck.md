# 26 — Object-level retention and legal hold with Signature V2

Date: 2026-12-21. From review 16 of the server's aursu.19 (item 10, D27).

## What

Before `mc retention set|info|clear` and `mc legalhold set|info|clear` act on
objects, mc reads the bucket's object lock configuration
(`GET /<bucket>?object-lock`). When the server answers that read with 400,
mc no longer stops: the status counts as unknown
(`errObjectLockStatusUnknown`), and mc sends the object-level requests
(`?retention`, `?legal-hold`), on which the server decides.

## Why

Since aursu.19 (server #258) the server refuses a Signature V2 request in
the header that carries a subresource V2 does not sign; `object-lock` is
one. The object-level subresources are signed. So through an alias with
`--api S3v2` every `retention` and `legalhold` command ended at the
pre-check, although the requests that do the work would have been
accepted.

Measured against the published server aursu.19 through a V2 alias: with mc
aursu.9 (`fb598dfc`) all six commands on an object of a bucket with object
lock failed (`legalhold`: "Query-string authentication version 4 requires
…"; `retention`: "Remote bucket … does not support locking"). With this
change all six work. On a bucket without object lock the server refuses
the object request ("Bucket is missing ObjectLockConfiguration").

## Limits

- `mc retention set|info|clear --default` work on the bucket's
  configuration itself and still fail with V2.
- `mc legalhold set` on a bucket without object lock through a V2 alias
  prints the server's refusal and exits 0, as it does for any object it
  fails to set. Through a V4 alias the pre-check still refuses first.
- `mc cp` keeps treating an unreadable status as "no lock", as before.

## Alternatives rejected

- **Count the 400 as "no configuration".** `legalhold` then stops with
  "Bucket lock needs to be enabled", so nothing would work.
- **Skip the pre-check for V2 aliases only.** `S3Client` does not keep the
  alias's signature version; and a 400 on that read means the same for any
  client: the bucket's state is not known, and the object request is the
  authority.
- **Have the server accept `?object-lock` in V2.** V2 cannot sign it; the
  refusal is the purpose of #258.

## Files

- `cmd/legalhold-main.go`: `errObjectLockStatusUnknown`, returned by
  `getBucketLockStatus` for a 400.
- `cmd/legalhold-set.go`, `cmd/legalhold-info.go`, `cmd/legalhold-clear.go`:
  an unknown status does not stop the command.
- `cmd/retention-common.go`: `fatalIfBucketLockNotSupported` lets an
  unknown status through.
