#!/usr/bin/env bash
# Smoke test of an mc release image (fork/notes/08-release-image.md).
#
# Starts a MinIO server (the aursu/minio release image) on a private Docker
# network and drives it with the mc image under test, the way a user runs
# it: `docker run <image> <mc command>`.
#   ready, mb, pipe (stdin -> object), cat (object -> stdout),
#   stat, ls, admin info                    -> succeed; content round-trips
# The network is internal (no route out). The support commands without
# SUBNET credentials: no SUBNET in the help of mc and `mc support`, and
# `mc support diag` saves its report locally.
# Then the CA bundle: an anonymous `ls` against https://s3.amazonaws.com
# must get an answer from AWS (an error, since it is anonymous), not an
# x509 error; the TLS handshake needs the image's CA bundle. Control: the
# same call with SSL_CERT_FILE pointed at an empty file must fail in TLS.
#
# Usage: image-smoke.sh <image>       e.g. local/mc:ci
# Environment:
#   SERVER_IMAGE   server to test against (default below)
#   SMOKE_PREFIX   name of the network and prefix of the containers
#                  (default image-smoke)
#   SMOKE_SUBNET   subnet of the network (default: Docker chooses)
# Exit status: 0 when all of the above hold.
# Runs where `docker` points (DOCKER_CONTEXT=media-gw for the home server);
# the network and containers are removed at exit.
set -euo pipefail

log_info() { printf '### [INFO] %s\n' "$1"; }
log_err() { printf '### [ERROR] %s\n' "$1" >&2; }
die() {
	log_err "$1"
	exit 1
}

readonly SERVER_IMAGE="${SERVER_IMAGE:-ghcr.io/aursu/minio:RELEASE.2026-11-30T13-28-00Z.aursu.6}"
readonly SMOKE_PREFIX="${SMOKE_PREFIX:-image-smoke}"
readonly SMOKE_SUBNET="${SMOKE_SUBNET:-}"
readonly NETWORK="$SMOKE_PREFIX"
readonly SERVER_CONTAINER="$SMOKE_PREFIX-minio"
# Throwaway credentials of the test server.
readonly ROOT_USER="smokeadmin"
readonly ROOT_PASSWORD="smoke-test-pass-123"
readonly BUCKET="smoke-bucket"

MC_IMAGE=""

# ---------------------------------------------------------------- cleanup

cleanup() {
	docker rm -fv "$SERVER_CONTAINER" >/dev/null 2>&1 || true
	docker network rm "$NETWORK" >/dev/null 2>&1 || true
}

# ------------------------------------------------------------------ steps

# mc in the image under test, with the server as alias `smoke`.
mc_run() {
	docker run --rm -i --network "$NETWORK" \
		-e "MC_HOST_smoke=http://$ROOT_USER:$ROOT_PASSWORD@$SERVER_CONTAINER:9000" \
		"$MC_IMAGE" "$@"
}

start_server() {
	local subnet=()
	[[ -z $SMOKE_SUBNET ]] || subnet=(--subnet "$SMOKE_SUBNET")
	# Internal: no route out (support_without_subnet relies on it).
	docker network create --internal "${subnet[@]}" "$NETWORK" >/dev/null
	docker run -d --name "$SERVER_CONTAINER" --network "$NETWORK" \
		-e "MINIO_ROOT_USER=$ROOT_USER" -e "MINIO_ROOT_PASSWORD=$ROOT_PASSWORD" \
		"$SERVER_IMAGE" server /data >/dev/null
	log_info "server $SERVER_IMAGE started"
}

wait_ready() {
	local attempt
	for attempt in $(seq 1 30); do
		if mc_run ready smoke >/dev/null 2>&1; then
			log_info "server ready (mc ready, attempt $attempt)"
			return 0
		fi
		sleep 1
	done
	docker logs "$SERVER_CONTAINER" >&2 || true
	die "server not ready after 30 s"
}

round_trip() {
	local content read_back
	content="image smoke $(date -u +%Y-%m-%dT%H:%M:%SZ) $RANDOM"
	mc_run mb "smoke/$BUCKET" >/dev/null || die "mc mb failed"
	printf '%s\n' "$content" | mc_run pipe "smoke/$BUCKET/object.txt" >/dev/null ||
		die "mc pipe failed"
	read_back="$(mc_run cat "smoke/$BUCKET/object.txt")" || die "mc cat failed"
	[[ $read_back == "$content" ]] || die "content differs: wrote '$content', read '$read_back'"
	log_info "mb, pipe, cat: content round-trips"
	mc_run stat "smoke/$BUCKET/object.txt" >/dev/null || die "mc stat failed"
	mc_run ls "smoke/$BUCKET" | grep -q 'object.txt' || die "mc ls does not list the object"
	mc_run admin info smoke >/dev/null || die "mc admin info failed"
	log_info "stat, ls, admin info: ok"
}

# An anonymous `ls` against AWS; whatever AWS answers (an access error, a
# redirect), only a TLS failure prints x509/certificate.
aws_ls() {
	docker run --rm -e MC_HOST_aws=https://s3.amazonaws.com "$@" "$MC_IMAGE" ls aws/ 2>&1 || true
}

ca_bundle() {
	local output
	output="$(aws_ls)"
	if grep -qiE 'x509|certificate' <<<"$output"; then
		die "TLS failed, the CA bundle is not found: $output"
	fi
	grep -q 'mc: <ERROR>' <<<"$output" || die "no answer from AWS: $output"
	log_info "CA bundle: TLS to s3.amazonaws.com ok (AWS answered: ${output##*. })"
	# Control: the same call with the bundle hidden must fail in TLS.
	output="$(aws_ls -e SSL_CERT_FILE=/dev/null -e SSL_CERT_DIR=/nonexistent)"
	grep -qiE 'x509|certificate' <<<"$output" ||
		die "control: without a CA bundle TLS did not fail: $output"
	log_info "control: without the CA bundle TLS fails (x509)"
}

# The support commands work without SUBNET credentials, and nothing shows
# SUBNET to a user who has none (fork/notes/09-subnet-optional.md). The
# network is internal: a command that tried to reach SUBNET would fail.
support_without_subnet() {
	local cmd output
	for cmd in "" support "support perf" "support diag" "support profile" \
		"support inspect" "support top"; do
		# shellcheck disable=SC2086 # the command is a word list
		output="$(docker run --rm "$MC_IMAGE" $cmd --help 2>&1)"
		if grep -inE 'subnet|airgap|api-key|callhome|register|^ +license ' <<<"$output"; then
			die "'mc $cmd --help' shows SUBNET"
		fi
	done
	log_info "help: no SUBNET in mc, support, perf, diag, profile, inspect, top"

	output="$(docker run --rm --network "$NETWORK" -w /tmp \
		-e "MC_HOST_smoke=http://$ROOT_USER:$ROOT_PASSWORD@$SERVER_CONTAINER:9000" \
		"$MC_IMAGE" support diag smoke 2>&1)" || die "mc support diag failed: $output"
	grep -q 'diagnostics report saved at' <<<"$output" ||
		die "mc support diag saved no report: $output"
	if grep -qi 'subnet' <<<"$output"; then
		die "mc support diag mentions SUBNET: $output"
	fi
	log_info "support diag without SUBNET: report saved locally"
}

# ------------------------------------------------------------------- main

main() {
	[[ $# -eq 1 ]] || die "usage: image-smoke.sh <image>"
	MC_IMAGE="$1"
	trap cleanup EXIT
	cleanup
	log_info "mc image: $MC_IMAGE"
	docker run --rm "$MC_IMAGE" --version | head -n 1
	start_server
	wait_ready
	round_trip
	support_without_subnet
	ca_bundle
	log_info "image smoke test passed"
}

main "$@"
