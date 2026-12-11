Built with Go 1.27.5 and golang.org/x/net v0.64.0: fixes of vulnerabilities in the Go standard library and x/net

### Security

- **Go 1.27.5** (#34). aursu.7 was built with Go 1.27.4, which has six vulnerabilities in the standard library that Go 1.27.5 fixes: GO-2026-7037, GO-2026-7038, GO-2026-7039, GO-2026-7049, GO-2026-7051 and GO-2026-7052, in `net/http`, its HTTP/2 implementation, `mime/multipart` and `encoding/json`.
- **`golang.org/x/net` v0.64.0** (was v0.63.0), which fixes GO-2026-7051 and GO-2026-7052 in x/net's HTTP/2 code (#34). It brings `golang.org/x/crypto` v0.60.0 (was v0.59.0).

`govulncheck` v1.10.0 finds no vulnerabilities in this release.

The MinIO server image of aursu/minio bundles this `mc` from its next release on.

### Changed

- Nothing else: no command, flag or output changes.
