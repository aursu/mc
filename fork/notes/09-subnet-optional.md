# 09 — SUBNET only with credentials; the support commands work without it

Date: 2026-11-30. Found by the aursu.6 server release check: in the
published server image, `mc support perf drive` refused to run.

## What

SUBNET is MinIO's commercial support service. `mc` gated its diagnostic
commands behind a SUBNET registration and advertised SUBNET in their help.
Now SUBNET is active only when credentials for it exist. Without them `mc`
neither contacts SUBNET nor mentions it.

**Credentials** (`subnetConfigured`, `cmd/support.go`): an API key given with
`--api-key` (or `_MC_SUBNET_API_KEY`), or an API key or licence in the
server's `subnet` config or in mc's alias config. These are the sources
`getSubnetCreds` already reads. The check never fails: when the server
config cannot be read, mc's own config decides.

**Report commands** (`perf`, `diag`, `inspect`, `profile`) go through
`initSupportReport` (`cmd/support.go`):

- **Without credentials:** they run as with `--airgap`. The report is saved
  locally, there is no connectivity check against SUBNET and no
  registration check.
  - `perf`: the save message no longer says "please upload to SUBNET portal
    manually".
  - `inspect`: no longer encrypts with MinIO's public key, which only
    SUBNET can decrypt. Without a user key in `support_public.pem`, the
    server encrypts with a key it returns, and `mc` prints that key next to
    the file. This is the format `--legacy` selects.
- **With credentials:** unchanged. They upload to SUBNET, and `--airgap`
  keeps them local.

**`support top`** (`api`, `locks`, `drive`, `net`, `rpc`): the registration
check is removed. These commands only read live data from the server and
never talk to SUBNET. Upstream gated them anyway, as a commercial gate.

**Help and completion.** These are hidden; they still run when typed:

- the SUBNET-only commands: `mc license` (register, info, update,
  unregister), `mc support register`, `callhome`, `proxy`, `upload`
  (`mc admin subnet` already was);
- the flags `--airgap` and `--api-key`.

Hidden commands also drop out of shell completion
(`cmd/auto-complete.go` skips them). The descriptions and examples of
`perf`, `diag`, `inspect` and `profile` no longer mention SUBNET or
`--airgap`; "upload …" became "analyze", "generate" or "download".

`fork/test/bin/image-smoke.sh` checks this on every release image. The
server network is internal (no route out). The help of `mc`,
`mc support` and the report and top commands must not mention SUBNET,
and `mc support diag` must save its report locally. The default test
server moves to aursu.6.

## Why

The fork's users have no SUBNET subscription. The gate turned the
diagnostic tools shipped in the server image into error messages:

- `mc support perf drive` and `support top drive` failed with "Please
  register the cluster first by running 'mc license register l'";
- without network access to subnet.min.io, `perf`, `diag`, `profile` and
  `inspect` failed earlier, on the connectivity check;
- the only way around was the hidden `--dev` flag together with `--airgap`.

The old entry point for the drive speedtest, `mc admin speedtest`, is now
only a pointer to `mc support perf`. So the serial drive speedtest that
aursu/minio fixed (its note 66) was out of reach without that hidden flag.

Alexander's requirement (2026-11-30): SUBNET works only when an API key or
a licence exists; otherwise nothing tells the user it exists.

## Alternatives rejected

- **Remove SUBNET from the code** (license commands, callhome, uploader):
  a large deletion, and it buys nothing over hiding. Whoever has a
  subscription keeps a working path, and a later upstream merge stays
  smaller.
- **Show SUBNET help to users who have credentials:** help is printed
  before any alias is known, and a check of mc's config alone would miss
  keys stored on the server. Hidden commands still run when typed, and a
  SUBNET customer knows them.
- **Keep the gate and document `--dev --airgap`:** `--dev` is a hidden
  development switch; documenting it would make every user pass two flags
  to use a built-in tool.

## Tests

On the build server, against `ghcr.io/aursu/minio:RELEASE.2026-11-30T13-28-00Z.aursu.6`
(`server /srv/d{1...4}`), on an internal Docker network (no route to
SUBNET). The old client is `ghcr.io/aursu/mc:…aursu.1`; the new one is this
branch built with `Dockerfile.release`.

| Command | aursu.1 | this branch |
|---|---|---|
| `support perf drive l` (and `--serial`) | "Unable to reach https://subnet.min.io, please use --airgap" | 4 drives measured, "MinIO performance report saved at l-perf_….zip" |
| `support top drive l` | "Please register the cluster first …" | live table of the 4 drives |
| `support diag l` | connectivity error | "MinIO diagnostics report saved at l-health_….json.gz" |
| `support profile --type cpu --duration 3 l` | connectivity error | "Profiling data saved successfully at profile.zip" |
| `support inspect l/…/xl.meta` | connectivity error; with `--dev --airgap`: a file encrypted for MinIO, no key | file plus "Decryption key: …" |
| help lines matching SUBNET terms: `mc`, `support`, `perf`, `diag`, `profile`, `inspect`, `top` | 1, 3, 5, 6, 7, 4, 0 | 0 everywhere |
| `support perf drive --api-key <uuid> l` | — | "Unable to reach https://subnet.min.io …": with credentials the SUBNET path is taken |
| `license info l` (hidden) | — | runs, takes the SUBNET path |

Interactive `perf` and `top` need a terminal (`docker run -t`). `support
top api` needs one even with `--json`; that is upstream behaviour and not
touched here.

`fork/test/bin/image-smoke.sh` passes on this branch's image. Against
aursu.1 it stops at the first help check (`mc --help` lists `license`).
gofmt, `go vet ./...`, `go test ./...`: clean. shellcheck on the smoke
script: clean.
