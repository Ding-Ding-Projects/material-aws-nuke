#!/usr/bin/env bash
# Shared engine behind build.sh, build-installer.sh and download-dependencies.sh (Linux and macOS).
# It mirrors build/build.ps1: pinned, checksum-verified Go and Node from build/manifest.tsv
# into the user's cache, then aws-nuke, the app packages, an unsigned package and a receipt.
#
# Usage: build/build.sh <fetch|build|installer> [desktop|cli|web|deploy] [--silent] [--run]
#                       [--no-publish] [--allow-dirty]
set -euo pipefail

ACTION="${1:-build}"; shift || true
TARGET=desktop
SILENT="${SILENT:-0}"
RUN="${RUN_AFTER_BUILD:-0}"
NO_PUBLISH=0
ALLOW_DIRTY=0
for a in "$@"; do
  case "$a" in
    -s|/s|--silent) SILENT=1 ;;
    --run|/run) RUN=1 ;;
    --no-publish) NO_PUBLISH=1 ;;
    --allow-dirty) ALLOW_DIRTY=1 ;;
    --no-elevate) ;;
    desktop|cli|web|deploy) TARGET="$a" ;;
    *) echo "Unknown option: $a" >&2; exit 2 ;;
  esac
done
case "$ACTION" in fetch|build|installer) ;; *) echo "Unknown action: $ACTION" >&2; exit 2 ;; esac

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MANIFEST="$REPO_ROOT/build/manifest.tsv"
TOOL_ROOT="${MATERIAL_AWS_NUKE_TOOLS:-${XDG_CACHE_HOME:-$HOME/.cache}/material-aws-nuke/toolchain}"
STARTED=$(date +%s)
PHASE=""
PHASE_START=0

phase() { done_phase; PHASE="$1"; PHASE_START=$(date +%s); printf '\n==> %s\n' "$1"; }
done_phase() { if [ -n "$PHASE" ]; then printf '    done: %s (%s s)\n' "$PHASE" "$(( $(date +%s) - PHASE_START ))"; PHASE=""; fi; }
info() { printf '    %s\n' "$*"; }
warn() { printf '    warning: %s\n' "$*" >&2; }
fail() {
  printf '\nFAILED: %s\n' "$1" >&2
  shift
  for l in "$@"; do printf '    %s\n' "$l" >&2; done
  [ -n "$PHASE" ] && printf '    while: %s\n' "$PHASE" >&2
  exit 1
}
sha256() { if command -v sha256sum >/dev/null; then sha256sum "$1" | cut -d' ' -f1; else shasum -a 256 "$1" | cut -d' ' -f1; fi; }
filesize() { wc -c < "$1" | tr -d ' '; }

[ -f "$MANIFEST" ] || fail "build manifest is missing" "Expected $MANIFEST"
MANIFEST_SHA=$(sha256 "$MANIFEST")
manifest_path() {
  local k="$1"
  # The deployment app uses its own folder, output folder and executables.
  if [ "$TARGET" = deploy ]; then case "$k" in desktop-dir) k=deploy-dir ;; dist-dir|unpacked-*) k="deploy-$k" ;; esac; fi
  awk -F'\t' -v k="$k" '$1=="path" && $2==k {print $3; exit}' "$MANIFEST"
}
if [ "$TARGET" = deploy ]; then
  APP_NAME="Material AWS Nuke Deploy"; APP_KIND="deployment app"; FILE_PREFIX="Material-AWS-Nuke-Deploy"; TAG_PREFIX=deploy; BUNDLED_REL=source/source.json; BUNDLED_KEY=sourceInfoSha256
else
  APP_NAME="Material AWS Nuke"; APP_KIND="desktop app"; FILE_PREFIX="Material-AWS-Nuke"; TAG_PREFIX=desktop; BUNDLED_REL=bin/aws-nuke; BUNDLED_KEY=awsNukeSha256
fi
manifest_tool() { awk -F'\t' -v n="$1" -v p="$2" '$1=="tool" && $2==n && $4==p {print; exit}' "$MANIFEST"; }

host_platform() {
  local os arch
  case "$(uname -s)" in Linux) os=linux ;; Darwin) os=darwin ;; *) fail "this operating system is not supported" "$(uname -s); use build.bat on Windows" ;; esac
  case "$(uname -m)" in x86_64|amd64) arch=x64 ;; aarch64|arm64) arch=arm64 ;; *) fail "this processor is not supported" "$(uname -m)" ;; esac
  echo "$os-$arch"
}
PLATFORM=$(host_platform)

need() { command -v "$1" >/dev/null || fail "the system tool '$1' is missing" "$2"; }
need curl 'It is used to download Go and Node.'
need tar 'It is used to unpack Node.'

# ------------------------------------------------------------------ toolchain

tool_ok() { # name dir exe versionCheck archiveSha
  local dir="$2" exe="$2/$3" receipt="$2/.material-aws-nuke-receipt" out
  [ -x "$exe" ] && [ -f "$receipt" ] || return 1
  grep -q "\"archiveSha256\": \"$5\"" "$receipt" || return 1
  grep -q "\"exeSha256\": \"$(sha256 "$exe")\"" "$receipt" || return 1
  if [ "$1" = go ]; then out=$("$exe" version 2>&1) || return 1; else out=$("$exe" --version 2>&1) || return 1; fi
  case "$out" in *"$4"*) return 0 ;; *) return 1 ;; esac
}

install_tool() { # name -> prints dir
  local row kind name version plat format url sum size root exe check
  row=$(manifest_tool "$1" "$PLATFORM")
  [ -n "$row" ] || fail "the manifest has no $1 for $PLATFORM" "$MANIFEST"
  IFS=$'\t' read -r kind name version plat format url sum size root exe check <<<"$row"
  local dest="$TOOL_ROOT/$name-$version-$plat" downloads="$TOOL_ROOT/downloads"
  mkdir -p "$downloads"
  # One build at a time may unpack tools. mkdir is atomic, so it works as a lock everywhere.
  local lock="$TOOL_ROOT/.lock" waited=0
  until mkdir "$lock" 2>/dev/null; do
    if [ -f "$lock/pid" ] && ! kill -0 "$(< "$lock/pid")" 2>/dev/null; then rm -rf "$lock"; continue; fi
    waited=$((waited + 2)); [ $waited -gt 600 ] && fail "another build is still unpacking tools" "$lock"
    sleep 2
  done
  echo $$ > "$lock/pid"
  trap 'rm -rf "'"$lock"'"' EXIT

  # Recover a move that was interrupted part way.
  if [ -f "$dest.journal" ]; then
    if tool_ok "$name" "$dest" "$exe" "$check" "$sum"; then rm -f "$dest.journal"; rm -rf "$dest.previous"
    elif [ -d "$dest.previous" ] && tool_ok "$name" "$dest.previous" "$exe" "$check" "$sum"; then
      [ -e "$dest" ] && mv "$dest" "$dest.bad-$$"; mv "$dest.previous" "$dest"; rm -f "$dest.journal"
    else mv "$dest.journal" "$dest.journal.bad-$$"; [ -e "$dest" ] && mv "$dest" "$dest.bad-$$"; fi
  fi

  if tool_ok "$name" "$dest" "$exe" "$check" "$sum"; then
    info "$name $version already present and verified at $dest" >&2
  else
    local file="$downloads/${url##*/}"
    if [ -f "$file" ] && [ "$(filesize "$file")" = "$size" ] && [ "$(sha256 "$file")" = "$sum" ]; then
      info "reusing the verified download ${file##*/}" >&2
    else
      rm -f "$file"
      info "downloading $name $version ($(( size / 1048576 )) MB) from $url" >&2
      local part="$file.part-$$" try=0
      until curl -fsSL --retry 3 -o "$part" "$url"; do
        try=$((try + 1)); rm -f "$part"
        [ $try -ge 3 ] && fail "could not download $name $version" "source: $url"
        sleep $((try * 2))
      done
      local got; got=$(sha256 "$part")
      if [ "$(filesize "$part")" != "$size" ] || [ "$got" != "$sum" ]; then
        rm -f "$part"
        fail "$name $version failed its checksum" "source: $url" "expected: $sum ($size bytes)" "received: $got" "Nothing was unpacked."
      fi
      mv "$part" "$file"
      info "SHA-256 verified: $got" >&2
    fi
    local staging="$TOOL_ROOT/staging-$name-$$-$RANDOM"
    mkdir -p "$staging/unpack"
    case "$format" in
      zip) need unzip 'It is used to unpack Go.'; unzip -q "$file" -d "$staging/unpack" ;;
      tar.xz) tar -xJf "$file" -C "$staging/unpack" ;;
      tar.gz) tar -xzf "$file" -C "$staging/unpack" ;;
      *) fail "unsupported archive format $format" "$url" ;;
    esac
    [ -f "$staging/unpack/$root/$exe" ] || fail "the $name archive does not have the expected layout" "expected $root/$exe"
    mv "$staging/unpack/$root" "$staging/tree"
    # Go toolchain zips carry no file modes, so mark its programs executable.
    if [ "$name" = go ]; then chmod +x "$staging/tree/bin/"* "$staging/tree/pkg/tool/"*/* 2>/dev/null || true; fi
    printf '{\n  "name": "%s",\n  "version": "%s",\n  "platform": "%s",\n  "archiveSha256": "%s",\n  "exeSha256": "%s"\n}\n' \
      "$name" "$version" "$plat" "$sum" "$(sha256 "$staging/tree/$exe")" > "$staging/tree/.material-aws-nuke-receipt"
    tool_ok "$name" "$staging/tree" "$exe" "$check" "$sum" || fail "the unpacked $name does not run" "$staging/tree/$exe"
    printf '{"step":"activate","pid":%s}\n' $$ > "$dest.journal"
    [ -e "$dest" ] && mv "$dest" "$dest.previous"
    if ! mv "$staging/tree" "$dest"; then [ -e "$dest.previous" ] && mv "$dest.previous" "$dest"; rm -f "$dest.journal"; fail "could not activate $name" "$dest"; fi
    rm -f "$dest.journal"; rm -rf "$dest.previous" "$staging"
    info "installed $name $version to $dest" >&2
  fi
  rm -rf "$lock"; trap - EXIT
  echo "$dest"
}

setup_toolchain() {
  phase "Fetching pinned, checksum-verified tools (Go and Node)"
  info "manifest: $MANIFEST (${MANIFEST_SHA:0:12})"
  info "tools go to: $TOOL_ROOT"
  local go_dir node_dir
  go_dir=$(install_tool go)
  node_dir=$(install_tool node)
  # Make them visible to this shell right away.
  export PATH="$go_dir/bin:$node_dir/bin:$PATH" GOROOT="$go_dir" GOTOOLCHAIN=local npm_config_update_notifier=false
  info "go:   $(go version)"
  info "node: $(node --version)"
}

# ------------------------------------------------------------------ source state

SRC_IS_GIT=0; SRC_COMMIT=unknown; SRC_TREE=unknown; SRC_DIRTY=""
read_source() {
  if command -v git >/dev/null && [ -e "$REPO_ROOT/.git" ]; then
    SRC_IS_GIT=1
    SRC_COMMIT=$(git -C "$REPO_ROOT" rev-parse HEAD)
    SRC_TREE=$(git -C "$REPO_ROOT" rev-parse 'HEAD^{tree}')
    SRC_DIRTY=$(git -C "$REPO_ROOT" status --porcelain --untracked-files=all)
  fi
}
require_clean() {
  [ $SRC_IS_GIT = 1 ] || { warn "this folder is not a git checkout, so the build cannot be tied to a commit"; return; }
  if [ -n "$SRC_DIRTY" ]; then
    [ $ALLOW_DIRTY = 1 ] && { warn "building with uncommitted changes because --allow-dirty was given ($1)"; return; }
    fail "the source has uncommitted or untracked changes ($1)" "$SRC_DIRTY" "Commit or stash them, or add --allow-dirty to build anyway."
  fi
}

# ------------------------------------------------------------------ steps

build_cli() {
  phase "Building the bundled aws-nuke from this source"
  local out_dir="$REPO_ROOT/$(manifest_path cli-output)"
  mkdir -p "$out_dir"
  # The module download can drop on a flaky network, so it gets a few tries before the build.
  local try
  for try in 1 2 3; do
    (cd "$REPO_ROOT" && go mod download) && break
    [ "$try" -lt 3 ] || fail "the Go modules could not be downloaded after 3 tries"
    echo "Go module download failed, trying again ($try of 3)"
    sleep $((10 * try))
  done
  (cd "$REPO_ROOT" && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X 'github.com/ekristen/aws-nuke/v3/pkg/common.SUMMARY=local-${SRC_COMMIT:0:7}'" -o "$out_dir/aws-nuke" .) \
    || fail "go build failed"
  "$out_dir/aws-nuke" version >/dev/null || fail "the built aws-nuke does not start" "$out_dir/aws-nuke"
  info "built $out_dir/aws-nuke"
}

install_packages() {
  phase "Installing the $APP_KIND packages from its lockfile"
  local cmd; cmd=$(manifest_path install-command)
  (cd "$REPO_ROOT/$(manifest_path desktop-dir)" && $cmd) || fail "npm could not install the app packages"
}

package_app() { # manifest-key extra-args...
  local key="$1"; shift
  local dist="$REPO_ROOT/$(manifest_path dist-dir)" cmd
  [ -d "$dist" ] && { info "clearing the old output folder $dist"; rm -rf "$dist"; }
  export CSC_IDENTITY_AUTO_DISCOVERY=false
  unset CSC_LINK CSC_KEY_PASSWORD CSC_NAME WIN_CSC_LINK WIN_CSC_KEY_PASSWORD APPLE_ID APPLE_APP_SPECIFIC_PASSWORD 2>/dev/null || true
  cmd=$(manifest_path "$key")
  (cd "$REPO_ROOT/$(manifest_path desktop-dir)" && ./node_modules/.bin/${cmd} "$@") || fail "electron-builder could not package the app"
}

unpacked_exe() {
  local key
  case "$PLATFORM" in
    linux-x64) key=unpacked-linux ;; linux-arm64) key=unpacked-linux-arm64 ;;
    darwin-x64) key=unpacked-darwin ;; darwin-arm64) key=unpacked-darwin-arm64 ;;
  esac
  echo "$REPO_ROOT/$(manifest_path dist-dir)/$(manifest_path "$key")"
}

resources_dir() { # exe -> resources dir
  case "$PLATFORM" in darwin-*) echo "$(dirname "$(dirname "$1")")/Resources" ;; *) echo "$(dirname "$1")/resources" ;; esac
}

write_receipt() {
  local exe="$1" res; res=$(resources_dir "$exe")
  for f in "$exe" "$res/app.asar" "$res/$BUNDLED_REL"; do
    [ -s "$f" ] || fail "the packaged app is incomplete" "missing or empty: $f"
  done
  RECEIPT="$REPO_ROOT/$(manifest_path dist-dir)/build-receipt.json"
  tee "$RECEIPT" >/dev/null <<EOF
{
  "schema": 1,
  "commit": "$SRC_COMMIT",
  "tree": "$SRC_TREE",
  "dirty": $([ -n "$SRC_DIRTY" ] && echo true || echo false),
  "manifestSha256": "$MANIFEST_SHA",
  "exe": "$exe",
  "exeSha256": "$(sha256 "$exe")",
  "asarSha256": "$(sha256 "$res/app.asar")",
  "$BUNDLED_KEY": "$(sha256 "$res/$BUNDLED_REL")"
}
EOF
  info "app:      $exe"
  info "app.asar: $(( $(filesize "$res/app.asar") / 1024 )) KB"
  info "receipt:  $RECEIPT"
}

check_receipt() { # prints a problem, or nothing when the build still matches
  local c t d before_dirty
  c=$SRC_COMMIT; t=$SRC_TREE; before_dirty=$([ -n "$SRC_DIRTY" ] && echo true || echo false)
  read_source
  d=$([ -n "$SRC_DIRTY" ] && echo true || echo false)
  grep -q "\"commit\": \"$SRC_COMMIT\"" "$RECEIPT" && grep -q "\"tree\": \"$SRC_TREE\"" "$RECEIPT" || { echo "the source changed after the build"; return; }
  [ "$d" = "$before_dirty" ] || { echo "the working tree changed after the build"; return; }
  grep -q "\"manifestSha256\": \"$(sha256 "$MANIFEST")\"" "$RECEIPT" || { echo "build/manifest.tsv changed after the build"; return; }
  local exe; exe=$(unpacked_exe)
  grep -q "\"exeSha256\": \"$(sha256 "$exe" 2>/dev/null)\"" "$RECEIPT" || echo "the app executable changed after the build"
}

ask() { [ "$SILENT" = 1 ] && return 1; printf '%s [y/N] ' "$1"; read -r a || return 1; case "$a" in y|Y|yes|YES) return 0 ;; esac; return 1; }

app_version() { sed -n 's/^  "version": "\(.*\)",$/\1/p' "$REPO_ROOT/$(manifest_path desktop-dir)/package.json" | head -1; }

check_can_publish() {
  phase "Checking that a GitHub release can be published"
  command -v gh >/dev/null || fail "the GitHub CLI (gh) is not installed" "Install it from https://cli.github.com and sign in with 'gh auth login', or add --no-publish."
  gh auth status >/dev/null 2>&1 || fail "the GitHub CLI is not signed in" "Run 'gh auth login', or add --no-publish."
  [ $SRC_IS_GIT = 1 ] || fail "a release needs a git checkout"
  [ -z "$SRC_DIRTY" ] || fail "a release needs a clean source tree" "$SRC_DIRTY"
  local default remote_head
  default=$(git -C "$REPO_ROOT" symbolic-ref --short refs/remotes/origin/HEAD 2>/dev/null || echo origin/main)
  git -C "$REPO_ROOT" fetch --quiet origin || fail "could not reach the git remote to check the default branch"
  remote_head=$(git -C "$REPO_ROOT" rev-parse "$default")
  [ "$remote_head" = "$SRC_COMMIT" ] || fail "HEAD is not the latest commit on the default branch" "HEAD: $SRC_COMMIT" "$default: $remote_head" "Push or pull first, so the release matches what is on GitHub."
  (cd "$REPO_ROOT" && gh release view "$TAG" >/dev/null 2>&1) && fail "the release $TAG already exists" "Make a new commit first, or add --no-publish."
  info "will publish $TAG at $SRC_COMMIT"
}

publish_release() {
  phase "Publishing the GitHub release $TAG"
  local v; v=$(app_version)
  (cd "$REPO_ROOT" && gh release create "$TAG" "$@" --target "$SRC_COMMIT" --title "$APP_NAME $v (local build ${SRC_COMMIT:0:7})" \
    --notes "$APP_NAME $v built locally with build-installer.sh from ${SRC_COMMIT:0:7}. The packages are not code signed.") || fail "gh could not create the release"
  local json; json=$(cd "$REPO_ROOT" && gh release view "$TAG" --json tagName,isDraft,isPrerelease,assets,url) || fail "the new release could not be read back" "$TAG"
  case "$json" in *'"isDraft":false'*'"isPrerelease":false'*|*'"isPrerelease":false'*'"isDraft":false'*) ;; *) fail "the release came back as a draft or prerelease" "$json" ;; esac
  for f in "$@"; do case "$json" in *"\"name\":\"$(basename "$f")\""*) ;; *) fail "the release is missing a file" "$(basename "$f")" ;; esac; done
  info "published and read back: $(printf '%s' "$json" | sed -n 's/.*"url":"\([^"]*\)".*/\1/p')"
}

# ------------------------------------------------------------------ main

printf '%s: %s (%s)%s%s\n' "$APP_NAME" "$ACTION" "$TARGET" "$([ "$SILENT" = 1 ] && echo ', silent')" "$([ "$RUN" = 1 ] && echo ', run after')"
cd "$REPO_ROOT"
setup_toolchain

if [ "$ACTION" = fetch ]; then
  install_packages
  done_phase
  printf '\nAll build dependencies are ready (%s s).\n' "$(( $(date +%s) - STARTED ))"
  exit 0
fi

phase "Checking the source tree"
read_source
info "source: $SRC_COMMIT"
if [ "$ACTION" = installer ]; then
  require_clean "packages are tied to a commit"
  TAG="$TAG_PREFIX-v$(app_version)-local.${SRC_COMMIT:0:7}"
  [ $NO_PUBLISH = 1 ] || check_can_publish
elif [ "$TARGET" != cli ]; then
  require_clean "the app is launched only from a known commit"
fi

bundle_source() {
  phase "Packing this exact source into the deployment app"
  local flag=""; [ $ALLOW_DIRTY = 1 ] && flag=--allow-dirty
  node "$REPO_ROOT/deploy/scripts/bundle-source.mjs" $flag || fail "the source could not be bundled"
}

if [ "$TARGET" = deploy ]; then bundle_source; else build_cli; fi
if [ "$TARGET" = cli ]; then
  done_phase
  printf '\naws-nuke is built. Run it with: desktop/resources/bin/aws-nuke --help\n'
  exit 0
fi

install_packages

if [ "$TARGET" = web ]; then
  done_phase
  printf '\nThe web app is ready.\n'
  if [ "$RUN" = 1 ] || ask 'Start the web app now?'; then
    port=$(manifest_path web-port)
    data="${XDG_DATA_HOME:-$HOME/.local/share}/material-aws-nuke/web-data"; mkdir -p "$data"
    info "serving at http://127.0.0.1:$port (data in $data). Press Ctrl+C to stop it."
    cd "$REPO_ROOT/$(manifest_path desktop-dir)"
    PORT=$port HOST=127.0.0.1 DATA_DIR="$data" MATERIAL_AWS_NUKE_BIN="$REPO_ROOT/$(manifest_path cli-output)/aws-nuke" exec node src/server/web.js
  fi
  exit 0
fi

case "$PLATFORM" in linux-*) os_flag=--linux ;; darwin-*) os_flag=--mac ;; esac

if [ "$ACTION" = build ]; then
  phase "Packaging the $APP_KIND (unsigned)"
  package_app package-command-dir "$os_flag"
  phase "Checking the packaged app against this source"
  exe=$(unpacked_exe)
  write_receipt "$exe"
  problem=$(check_receipt); [ -z "$problem" ] || fail "the build receipt does not match" "$problem"
  done_phase
  printf '\nBuilt in %s s: %s\nThis build is not code signed.\n' "$(( $(date +%s) - STARTED ))" "$exe"
  if [ "$RUN" = 1 ] || ask "Start $APP_NAME now?"; then
    problem=$(check_receipt); [ -z "$problem" ] || fail "refusing to start an app that does not match this build" "$problem"
    info "starting $APP_NAME"
    (cd "$(dirname "$exe")" && nohup "$exe" >/dev/null 2>&1 &)
  fi
  exit 0
fi

phase "Building the packages (unsigned)"
package_app package-command-installer "$os_flag"
phase "Checking the packages"
dist="$REPO_ROOT/$(manifest_path dist-dir)"
v=$(app_version)
files=()
while IFS= read -r -d '' f; do files+=("$f"); done < <(find "$dist" -maxdepth 1 -type f \( -name "$FILE_PREFIX-$v*" -o -name "$(printf '%s' "$FILE_PREFIX" | tr 'A-Z' 'a-z')-$v*" -o -name 'latest*.yml' \) -print0)
[ ${#files[@]} -gt 0 ] || fail "no packages were produced" "$dist"
before_commit=$SRC_COMMIT; read_source
[ "$SRC_COMMIT" = "$before_commit" ] || fail "the source changed while the packages were being built"
for f in "${files[@]}"; do
  case "$f" in *.yml) continue ;; esac
  [ "$(filesize "$f")" -gt 20000000 ] || fail "a package is too small to be real" "$f"
  info "$f"
  info "  size $(( $(filesize "$f") / 1048576 )) MB, SHA-256 $(sha256 "$f"), from $SRC_COMMIT"
done
info "These packages are not code signed."
if [ $NO_PUBLISH = 0 ]; then publish_release "${files[@]}"; else info "not publishing (--no-publish)"; fi
done_phase
printf '\nPackages ready in %s s: %s\n' "$(( $(date +%s) - STARTED ))" "$dist"
