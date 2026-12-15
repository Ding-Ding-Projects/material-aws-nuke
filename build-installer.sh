#!/usr/bin/env bash
# Builds the Linux or macOS packages and publishes them as a GitHub release (--no-publish to skip).
# Flags match the .bat twin: [desktop|cli|web|deploy] [-s|--silent] [--run] [--no-publish] [--allow-dirty].
# Everything it installs goes under ~/.cache/material-aws-nuke and is pinned in build/manifest.tsv.
exec bash "$(dirname "${BASH_SOURCE[0]}")/build/build.sh" installer "$@"
