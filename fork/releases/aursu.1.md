First fork release: Go 1.27.4, dependency security fixes, container image on ghcr.io

The first release of `mc` from this fork. It is based on upstream `master`, which adds two commits to the last upstream release, `RELEASE.2025-08-13T08-35-41Z`:
- the `--ldap-username` and `--ldap-password` flags of `mc idp ldap accesskey create-with-login` (minio/mc#5258);
- code modernisation (minio/mc#5256).

### Security

- **GO-2026-6865 / GHSA-fpmh-frq8-7rj8** (`github.com/klauspost/compress` 1.18.0 → 1.20.5, #5). A crafted zstd response made the decoder panic.
  - `mc` asks servers for zstd-compressed responses and decodes them, except object contents. A hostile S3-compatible endpoint, or anything in the path of a plain-HTTP connection, could therefore crash `mc` with one response to a listing or admin call.
  - Reproduced against the previous dependency version. With this release, `mc` reports `corrupt input` and exits normally.
- Dependency updates that clear the remaining `govulncheck` findings. None of the following can be reached from `mc`:
  - `golang.org/x/net` 0.63.0 and `golang.org/x/text` 0.44.0 with the rest of the `x/` family (#4): GO-2026-6617, GO-2026-6612, GO-2026-6611, GO-2026-6603, GO-2026-5970.
  - `google.golang.org/grpc` 1.84.0 (#6): GO-2026-6348, GO-2026-6061. gRPC is linked only through an etcd client that `mc` never configures.
  - `github.com/prometheus/prometheus` 0.311.3 (#7): GO-2026-5710, GO-2026-5662, GO-2026-5381, GO-2026-5264. These are in the Prometheus server; `mc` uses only its histogram model.

`govulncheck` reports no vulnerabilities for this release.

### Build and distribution

- Built with Go 1.27.4 (#2) and linted with golangci-lint v2.15.0.
- **Container image at `ghcr.io/aursu/mc`** (`linux/amd64`), built from source by `Dockerfile.release` (#8).
  - The layout follows the last official `minio/mc` image: `/usr/bin/mc`, `ENTRYPOINT ["mc"]`, a CA bundle and the licence files.
  - The base is Rocky Linux 9 UBI Micro.
  - Each image is smoke-tested against a MinIO server before it is published.
- Upstream's release pipeline, which downloaded binaries from `dl.min.io`, is removed.
- `mc update` still looks for upstream releases on `dl.min.io`, which no longer serves them. Update by pulling a newer image.
