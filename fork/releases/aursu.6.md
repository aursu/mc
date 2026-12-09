mc support inspect works in containers; madmin-go and msgp in step with the server

### Fixes

- `mc support inspect` no longer exits with "Failed to enable autocompletion. Cannot determine shell type and no SHELL environment variable found" when `SHELL` is not exported and there is no `ps` (#27). That was the case in this image and in the MinIO server image, so inspect failed there before sending a request, whether started with `docker exec <container> mc …` or from a shell inside the container. mc now reads the parent process name from `/proc` before trying `ps`, and when no shell can be named (mc started directly by the container runtime), inspect goes on; its hint about wildcard patterns then says the shell could not be determined. `mc --autocompletion` still stops when it cannot name the shell, since it needs one.

### Dependencies

- `github.com/minio/madmin-go/v3` replaced by `github.com/aursu/minio-madmin-go/v3 v3.0.110-aursu.2` (was `aursu.1`), and `github.com/tinylib/msgp` by `github.com/aursu/msgp v1.6.5-aursu.3` (was `aursu.2`), the versions the server `RELEASE.2026-12-09T01-05-51Z.aursu.11` uses (#26). The new msgp generator makes slices and maps of recursive types reserve nothing on the word of a length header; madmin-go is regenerated with it. mc reads admin answers as JSON, so no command changes its behaviour.
- The runtime base image `quay.io/rockylinux/rockylinux:9-ubi-micro` is pinned to its current digest.
