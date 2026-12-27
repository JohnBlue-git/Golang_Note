#!/usr/bin/env bash
set -euo pipefail
set -x

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd -P)"
IMAGE_NAME="golang-notes-toolchain"

docker build -t "$IMAGE_NAME" "$SCRIPT_DIR"
docker run --rm \
  -v "$REPO_ROOT:/workspace" \
  --user "$(id -u):$(id -g)" \
  --env HOME=/tmp \
  --env GOPATH=/tmp/go \
  --env GOCACHE=/tmp/go-build-cache \
  "$IMAGE_NAME" \
  bash -euc '
    for module in tutorial oop concurrency; do
      printf "\n=== %s: go test ===\n" "$module"
      (cd "/workspace/$module" && go test ./...)
      printf "\n=== %s: go vet ===\n" "$module"
      (cd "/workspace/$module" && go vet ./...)
    done
  '
