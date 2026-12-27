#!/usr/bin/env bash
set -euo pipefail
set -x

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd -P)"
IMAGE_NAME="golang-notes-toolchain"

docker build -t "$IMAGE_NAME" "$SCRIPT_DIR"

usage() {
  echo "usage: $0 [run <package-dir> [args...] | test [module-dir] [package-pattern]]" >&2
  echo "       $0 with no arguments runs playground/" >&2
  exit 2
}

resolve_directory() {
  local input="$1"
  [ -d "$input" ] || { echo "error: no such directory: $input" >&2; exit 1; }
  local abs
  abs="$(cd "$input" && pwd -P)"
  case "$abs" in
    "$REPO_ROOT"/*) printf '%s\n' "${abs#"$REPO_ROOT"/}" ;;
    *)
      echo "error: $input is outside the repo ($REPO_ROOT)" >&2
      exit 1
      ;;
  esac
}

run_container() {
  local relative_dir="$1"
  shift
  docker run --rm \
    -v "$REPO_ROOT:/workspace" \
    -w "/workspace/$relative_dir" \
    --user "$(id -u):$(id -g)" \
    --env HOME=/tmp \
    --env GOPATH=/tmp/go \
    --env GOCACHE=/tmp/go-build-cache \
    "$IMAGE_NAME" \
    "$@"
}

COMMAND="${1:-playground}"
case "$COMMAND" in
  playground)
    shift || true
    run_container playground go run . "$@"
    ;;
  run)
    [ "$#" -ge 2 ] || usage
    shift
    package_dir="$(resolve_directory "$1")"
    shift
    run_container "$package_dir" go run . "$@"
    ;;
  test)
    shift
    module_dir="${1:-tutorial}"
    package_pattern="${2:-./...}"
    relative_dir="$(resolve_directory "$module_dir")"
    run_container "$relative_dir" go test "$package_pattern"
    ;;
  *)
    usage
    ;;
esac
