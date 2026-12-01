etcd client 3.6.17

### Dependencies

- The etcd client moves from 3.5.19 to 3.6.17 (#14), the version the aursu MinIO server and console build. This closes GO-2026-6107 (CVE-2026-73500), a missing TLS handshake deadline in etcd's listener code. `mc` never creates an etcd client or listener, so it was not exposed. `govulncheck` now reports nothing at any level.
- No other changes since `RELEASE.2026-11-30T20-44-49Z.aursu.2`.
