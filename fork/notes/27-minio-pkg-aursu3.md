# 27 — aursu/minio-pkg v3.1.3-aursu.3

Date: 2026-12-21.

## What

The `replace` of `github.com/minio/pkg/v3` (note 22) moves from
`v3.1.3-aursu.2` to `v3.1.3-aursu.3`. `go mod tidy` changes only that line
and the module's two `go.sum` lines.

## Why

aursu/minio-pkg note 03: `env.LookupEnv` sent every value starting with
`env` to its remote fetch, which failed for anything but an `env://` or
`env+tls://` URL, and `env.Get` then returned the default. mc reads its
own settings through `env.Get`: `MC_HOST_<alias>`, `MC_REGION`,
`MC_STS_ENDPOINT_<alias>`, `MC_WEB_IDENTITY_TOKEN_FILE_<alias>`,
`MC_ROLE_ARN_<alias>`, `MC_UPLOAD_MULTIPART_SIZE`,
`MC_UPLOAD_MULTIPART_THREADS` and the minisign key of `mc update`. A value
of these starting with `env` (a relative token file path such as
`env/token` does) was dropped.
The server takes the same version (aursu.20, S10).

## Alternatives rejected

- **Leave mc on aursu.2.** mc and the server would then read the same
  environment value differently.

## Files

- `go.mod`, `go.sum`.
