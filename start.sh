#!/usr/bin/env bash
# Builds Mock Outages with Docker and starts it. The first time takes a few minutes.
set -euo pipefail
cd "$(dirname "$0")"

fail() { echo "$1" >&2; exit 1; }
command -v docker >/dev/null || fail "Docker is not installed. See https://docs.docker.com/get-started/get-docker/"
docker info >/dev/null 2>&1 || fail "Docker is not running. Start it and try again."
docker buildx version >/dev/null 2>&1 || fail "Docker's buildx plugin is missing. See https://github.com/docker/buildx#installing"

case "$(uname -s)" in
  Darwin) os=darwin ;;
  Linux) os=linux ;;
  *) fail "Run this on macOS or Linux. On Windows, use WSL 2." ;;
esac
case "$(uname -m)" in
  arm64 | aarch64) arch=arm64 ;;
  x86_64 | amd64) arch=amd64 ;;
  *) fail "This processor is not supported: $(uname -m)" ;;
esac

if ! { docker build --quiet --tag mockoutages-base images/base >/dev/null &&
  docker build --quiet --tag mockoutages-kubernetes images/kubernetes >/dev/null &&
  docker build --quiet --build-arg GOOS=$os --build-arg GOARCH=$arch --output type=local,dest=bin . >/dev/null; }; then
  # Without internet Docker may fail to look up its base images, although nothing has changed.
  if [ ! -x bin/mockoutages ] || ! docker image inspect mockoutages-base mockoutages-kubernetes >/dev/null 2>&1; then
    fail "The build failed. See the messages above."
  fi
  echo "The build failed, so this starts the version from last time." >&2
fi

# The program talks to the same Docker as the docker command, such as OrbStack or Colima.
DOCKER_HOST=${DOCKER_HOST:-$(docker context inspect --format '{{.Endpoints.docker.Host}}')}
export DOCKER_HOST
exec bin/mockoutages "$@"
