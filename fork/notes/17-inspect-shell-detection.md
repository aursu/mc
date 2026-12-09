# 17 — `mc support inspect` no longer exits when the shell cannot be named

Date: 2026-12-09.

## What

- `getShellName` (`cmd/main.go`) names the parent process from
  `/proc/<ppid>/comm` first, then from `ps -p <ppid> -o comm=` as before,
  and returns an empty name when neither answers. It no longer calls
  `fatalIf` itself.
- New `parentProcessName(ppid)` does the lookup; `procRoot` (default
  `/proc`) is a variable so that tests can give it a process table.
- `installAutoCompletion` exits, with the same message as before, when the
  shell is unknown: it needs the shell to install anything.
- `mainSupportInspect` goes on with an unknown shell. Its wildcard hint,
  printed only for a pattern with `*` outside bash, says "Your shell could
  not be determined" instead of naming an empty shell.
- Tests: `cmd/shell-name_test.go`.

## Why

`mc support inspect` asks for the shell only to print a hint about
wildcard patterns, but `getShellName` exited the program when `SHELL` was
not exported and `ps` failed:

```
mc: <ERROR> Failed to enable autocompletion. Cannot determine shell type and no SHELL environment variable found: exec: "ps": executable file not found in $PATH
```

The fork's mc and MinIO release images (Rocky 9 ubi-micro) have no `ps`,
and nothing exports `SHELL` there (bash sets the variable for itself but
does not export it). So `mc support inspect` failed in the release images
before sending a request, whether started by `docker exec` or from a bash
in the container. Same in `aursu.5` and upstream.

Two separate causes, two parts of the fix:

- From a shell, the parent is that shell, and on Linux `/proc/<ppid>/comm`
  names it without `ps`: measured `bash` for `docker exec <ctr> bash -c …`
  and for an interactive bash, `sh` for `/bin/sh -c`.
- Started directly by the container runtime (`docker exec <ctr> mc …`, the
  image's entrypoint as PID 1), the parent is outside the container's PID
  namespace and `getppid()` is 0: no `/proc` entry, nothing to read. No
  lookup can name a shell there, so the only fix for inspect is that an
  unknown shell is not an error.

## Alternatives rejected

- **`/proc` only, keeping the exit:** inspect would still exit under
  `docker exec <ctr> mc …` and `kubectl exec … -- mc …`, the usual way to
  run it in a container.
- **Set `SHELL` in the images (`ENV SHELL=/bin/bash`):** fixes only our
  images, not mc started elsewhere without `SHELL`, and states a shell the
  user may not have.
- **Install procps in the images:** adds a package to a minimal runtime
  image for one hint, and still fails at parent pid 0.
- **Drop the hint:** the hint is upstream's and useful in non-bash shells;
  keeping it costs one branch.

## Checks

- `go build ./...`, `go vet ./cmd/`, `go test -race ./...` (all packages
  pass), golangci-lint v2.15.0: 0 issues; Linux, `golang:1.27.4`.
- New tests: `TestParentProcessNameFromProc` (a process table with no `ps`
  on `PATH`), `TestParentProcessNameNoParent` (parent pid 0),
  `TestGetShellName` (from `SHELL`; from the process table; nothing names
  the parent: empty name, process keeps running).
- Mutations: restoring the exit in `getShellName` makes the test binary
  exit with the old message (FAIL); removing the `/proc` read fails
  `TestParentProcessNameFromProc` and the process-table case of
  `TestGetShellName`.
- Live, against `ghcr.io/aursu/minio:RELEASE.2026-12-09T01-05-51Z.aursu.11`,
  in a container of the mc `aursu.5` image (uid 1000, no `SHELL`), each
  command started by `docker exec` directly and through `bash -c`:

  | Client | Start | `support inspect …/o1/xl.meta` | `support inspect …/o*/xl.meta` | `--autocompletion` |
  |---|---|---|---|---|
  | aursu.5 | direct | exit 1 | exit 1 | exit 1 |
  | aursu.5 | bash | exit 1 | exit 1 | exit 1 |
  | this branch | direct | exit 0, file and key | exit 0, hint "could not be determined", file | exit 1, "Cannot determine shell type …" |
  | this branch | bash | exit 0 | exit 0, no hint (bash) | exit 0, "auto determined as 'bash'" |
