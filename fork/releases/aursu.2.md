Support commands work without a SUBNET subscription

### Support commands

The `mc support` diagnostic commands now work like any other `mc` command (#10). Before this release they required a registration with SUBNET, MinIO's commercial support service, or failed when `subnet.min.io` could not be reached.

- `mc support perf` (object, drive, network, site replication, client): measures, prints the results and saves the report as a local zip file.
- `mc support diag`, `mc support profile`: save the health report or the profile locally.
- `mc support inspect`: saves the raw object data locally, encrypted with a key that is printed next to the file. Before, the data was encrypted for MinIO's support team, so the user could not read it.
- `mc support top api|locks|drive|net|rpc`: run without any registration check. These commands only read live data from the server.

The help no longer mentions SUBNET. The SUBNET-specific commands and flags (`mc license`, `mc support callhome`, `proxy`, `upload`, `--airgap`, `--api-key`) are hidden from help and shell completion, but they still run when typed. If SUBNET credentials are configured (an API key or a licence on the server or in `mc`'s alias configuration, or `--api-key`), the support commands upload to SUBNET as before.

### Build and distribution

- Each release image is now also smoke-tested on an isolated network: the help must not mention SUBNET, and `mc support diag` must save its report locally.
- No dependency changes since `RELEASE.2026-11-30T08-55-22Z.aursu.1`. `govulncheck` reports no vulnerabilities.
