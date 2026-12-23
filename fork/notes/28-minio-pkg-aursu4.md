# 28 — aursu/minio-pkg v3.1.3-aursu.4

Date: 2026-12-23. aursu.20 plan, M-3 (with the server's S10).

## What

The `replace` of `github.com/minio/pkg/v3` (note 22) moves from
`v3.1.3-aursu.3` to `v3.1.3-aursu.4`. `go mod tidy` changes only that line
and the module's two `go.sum` lines.

## Why

aursu/minio-pkg `aursu.4` brings two changes, notes 04 and 05 there:

- **note 04.** `admin:ForceUnlock` and `admin:InspectData` are known admin
  actions. mc parses an access key's policy itself before sending it:
  - `admin user svcacct add --policy`;
  - `idp ldap accesskey create` and `edit`.
  Until now it refused a policy granting either action with "Resource must
  not be empty", whatever the server would accept.
- **note 05.** `s3:versionid` conditions are compared in canonical form.
  mc does not evaluate policies; it comes along with the version.

The server moves to the same version in aursu.20 (S10, server note 225).

## Alternatives rejected

- **Leave mc on aursu.3.** mc would refuse, on its own side, access-key
  policies that the aursu.20 server accepts.

## Tests

- `go build`, `go vet ./...`.
- Live, against the server S10 branch binary over the aursu.19 image (home
  repo `workspace/minio-fork/tools/aursu20-phase0/s10/mc-svcacct-live.sh`):
  `admin user svcacct add --policy` with both actions:
  - the image's mc (aursu.9, minio-pkg aursu.2): "unable to parse the
    policy document. Resource must not be empty";
  - this branch's mc: the access key is created.

## Files

- `go.mod`, `go.sum`.
