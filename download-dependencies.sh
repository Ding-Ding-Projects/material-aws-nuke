#!/usr/bin/env bash
# Fetches pinned, checksum-verified Go and Node, then the app's npm packages.
# Flags match the .bat twin: [desktop|cli|web|deploy] [-s|--silent] [--run] [--no-publish] [--allow-dirty].
# Everything it installs goes under ~/.cache/material-aws-nuke and is pinned in build/manifest.tsv.
exec bash "$(dirname "${BASH_SOURCE[0]}")/build/build.sh" fetch "$@"
