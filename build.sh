#!/usr/bin/env bash
# Builds Material AWS Nuke from this source and, with --run, starts it.
# Flags match the .bat twin: [desktop|cli|web|deploy] [-s|--silent] [--run] [--no-publish] [--allow-dirty].
# Everything it installs goes under ~/.cache/material-aws-nuke and is pinned in build/manifest.tsv.
exec bash "$(dirname "${BASH_SOURCE[0]}")/build/build.sh" build "$@"
