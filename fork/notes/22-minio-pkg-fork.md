# 22 — minio/pkg replaced by aursu/minio-pkg, as in the server

Date: 2026-12-15.

## What

`go.mod` replaces `github.com/minio/pkg/v3` with
`github.com/aursu/minio-pkg/v3` `v3.1.3-aursu.2`, the version aursu/minio
uses since aursu.16. `go mod tidy` changes nothing else: the diff is the
`replace` line and four `go.sum` lines (the fork's two in, upstream
v3.1.0's two out). The fork's hashes equal aursu/minio's `go.sum`.

## Why

aursu/minio aursu.16 adds the policy action `s3:ForceDeleteObject`
(aursu/minio note 150): a force-delete of an object needs it, and its
release text tells administrators to add it to custom policies. The action
is defined in aursu/minio-pkg only. mc parses policy documents itself, with
`policy.ParseConfig`, in five places:

- before it sends one: `mc admin user svcacct add --policy`,
  `mc idp ldap accesskey create --policy`, `mc idp ldap accesskey edit
  --policy` (and the `mc admin accesskey` commands that share that code);
- when it prints one: `mc admin user svcacct info --policy`,
  `mc admin user sts-info --policy`.

Upstream `minio/pkg` v3.1.0 rejects the action, so mc aursu.8 failed in all
of them as soon as the policy listed it. Measured against
`ghcr.io/aursu/minio:RELEASE.2026-12-14T23-54-00Z.aursu.16` (one drive, a
user policy with `s3:GetObject`, `s3:DeleteObject`, `s3:ForceDeleteObject`
on `b/*`):

| Command | mc aursu.8 (bundled in the image) | this branch |
|---|---|---|
| `admin user svcacct add --policy p.json` | `unable to parse the policy document: unsupported action 's3:ForceDeleteObject'` | access key created |
| `admin user svcacct info --policy` on a key with that policy | `Unable to parse policy. unsupported action 's3:ForceDeleteObject'` | the policy printed |

The server and `mc admin policy create` were never affected: the server
parses with the fork, and `policy create` sends the document unparsed.
Policies that grant `s3:*` were not affected either.

What else the fork brings to mc, against upstream v3.1.0:

- upstream v3.1.1–v3.1.3: the admin actions `admin:GenerateBatchJob`,
  `admin:ClusterInfo`, `admin:PoolList`, `admin:PoolInfo`, `admin:SetInfo`,
  `admin:DriveInfo` become known to the parser; lint and typo changes;
  `net` port helper. mc calls none of the changed functions except the
  policy parser;
- aursu.1: `wildcard.Match` in bounded time with the same results
  (aursu/minio-pkg note 01). mc uses it in `mc find` (`--name`, `--path`)
  and `mc mirror --exclude`/`--exclude-bucket`: patterns with many `*`
  no longer take exponential time on names that do not match;
- aursu.2: `s3:ForceDeleteObject`.

## Alternatives rejected

- **Bump upstream `minio/pkg` instead:** no upstream version defines
  `s3:ForceDeleteObject`; it exists only in this fork's server.
- **Stop parsing in mc and send the document as is:** a larger change to
  five commands, and `--policy` output would lose its validation.
- **Leave mc as it is:** the bundled mc fails on exactly the policies the
  server's release text asks administrators to write.

## Limits

- The server image keeps mc aursu.8 until aursu/minio moves
  `buildscripts/install-mc.sh` to a release with this change.

## Tests

- `cmd/policy-server-actions_test.go` `TestPolicyParseServerActions`:
  parses a policy with `s3:ForceDeleteObject`, and with
  `s3:ForceDeleteBucket` as a control. On master the first subtest fails
  (`unsupported action 's3:ForceDeleteObject'`), the control passes; on
  this branch both pass.
- On media-gw with `golang:1.27.5`: `go test -count=1 ./...` 175 passed,
  0 failed; `go vet ./...` ok; golangci-lint v2.15.0: 0 issues;
  govulncheck v1.10.0: no vulnerabilities; `go mod verify`: all modules
  verified.
- Live: the table above, both mc in the aursu.16 container.
