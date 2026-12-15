#!/usr/bin/env bash
# Gathers the three container images the appliance ships, as archives in one folder:
#   app.tar.gz              the Material AWS Nuke web app (from a server-v* release, or built here)
#   tailscale.tar.gz        Tailscale
#   tailscale-login.tar.gz  the Tailscale sign-in page (built from ./tailscale-login)
# Usage: fetch-images.sh <amd64|arm64> <output folder> [--build-app]
# Needs Docker with buildx. --build-app builds the web app image from this checkout
# instead of downloading the newest published one.
set -euo pipefail
arch=${1:?amd64 or arm64}; out=${2:?output folder}; build_app=${3:-}
here=$(cd "$(dirname "$0")" && pwd); root=$(cd "$here/.." && pwd)
repo=${GITHUB_REPOSITORY:-Ding-Ding-Projects/material-aws-nuke}
# Pinned to one release so every appliance build ships the same Tailscale.
TAILSCALE_IMAGE=${TAILSCALE_IMAGE:-ghcr.io/tailscale/tailscale:v1.106.6}
mkdir -p "$out"
# Signed-in API calls in automated builds avoid the low anonymous rate limit.
api=(curl -fsSL); [ -n "${GH_TOKEN:-}" ] && api+=(-H "Authorization: Bearer $GH_TOKEN")

if [ "$build_app" = "--build-app" ]; then
  version=$(node -p "require('$root/desktop/package.json').version")
  docker buildx build -f "$root/server/Dockerfile" --platform "linux/$arch" --build-arg "APP_VERSION=$version" \
    -t "appliance-build/app:$arch" --output "type=docker,dest=$out/app.tar" "$root"
  gzip -f "$out/app.tar"
else
  tag=$("${api[@]}" "https://api.github.com/repos/$repo/releases?per_page=30" | jq -r '[.[] | select(.draft == false and (.tag_name | startswith("server-v")))][0].tag_name')
  base="https://github.com/$repo/releases/download/$tag"
  asset=$("${api[@]}" "https://api.github.com/repos/$repo/releases/tags/$tag" | jq -r --arg a "$arch" '.assets[] | select(.name | endswith("-docker-" + $a + ".tar.gz")) | .name')
  curl -fsSL "$base/SHA256SUMS" -o "$out/SHA256SUMS.app"
  curl -fsSL "$base/$asset" -o "$out/$asset"
  (cd "$out" && grep " $asset\$" SHA256SUMS.app | sha256sum -c -)
  mv "$out/$asset" "$out/app.tar.gz"; rm "$out/SHA256SUMS.app"
  echo "$tag" > "$out/app.release"
fi

docker pull --platform "linux/$arch" "$TAILSCALE_IMAGE"
docker save "$TAILSCALE_IMAGE" | gzip > "$out/tailscale.tar.gz"

docker buildx build --platform "linux/$arch" --build-arg "TAILSCALE_IMAGE=$TAILSCALE_IMAGE" --build-arg "GO_IMAGE=${GO_IMAGE:-golang:1.24-alpine}" \
  -t "appliance-build/tailscale-login:$arch" --output "type=docker,dest=$out/tailscale-login.tar" "$here/tailscale-login"
gzip -f "$out/tailscale-login.tar"
ls -l "$out"
