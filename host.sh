#!/usr/bin/env bash
# Runs the Material AWS Nuke web app in a container with Docker Compose.
#   ./host.sh            start (or update) it in the background and open the browser
#   ./host.sh --logs     follow its log until Ctrl+C
#   ./host.sh --status   show whether it is running and healthy
#   ./host.sh --stop     stop it (your data stays in the material-aws-nuke-data volume)
#   ./host.sh --update   pull the newest image and restart it
# Without Docker, ./build.sh web --run serves the same app straight from this source.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"
mode="${1:-start}"
command -v docker >/dev/null || { echo "Docker is not installed. Install Docker Engine or Docker Desktop, or run ./build.sh web --run instead." >&2; exit 1; }
docker info >/dev/null 2>&1 || { echo "Docker is installed but not running. Start it and try again." >&2; exit 1; }
case "$mode" in
  start|--start) docker compose up -d ;;
  --update) docker compose pull && docker compose up -d ;;
  --logs) exec docker compose logs -f --tail 200 ;;
  --status) docker compose ps; exit 0 ;;
  --stop) docker compose down; exit 0 ;;
  -h|--help) sed -n 2,8p "$0"; exit 0 ;;
  *) echo "Unknown option: $mode" >&2; exit 2 ;;
esac
for i in $(seq 1 60); do
  state=$(docker inspect -f '{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' material-aws-nuke 2>/dev/null || echo missing)
  [ "$state" = healthy ] && break
  [ "$state" = unhealthy ] && { echo "The container reports unhealthy. Recent log:"; docker compose logs --tail 50; exit 1; }
  sleep 2
done
[ "$state" = healthy ] || { echo "The web app did not become healthy within 2 minutes (state: $state)."; exit 1; }
echo "Material AWS Nuke is running at http://127.0.0.1:8740 (use --logs to follow it, --stop to stop it)."
command -v xdg-open >/dev/null && xdg-open http://127.0.0.1:8740/ >/dev/null 2>&1 || true
command -v open >/dev/null && [ "$(uname -s)" = Darwin ] && open http://127.0.0.1:8740/ || true
