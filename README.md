# aws-nuke

[![license](https://img.shields.io/github/license/ekristen/aws-nuke.svg)](https://github.com/ekristen/aws-nuke/blob/main/LICENSE)
[![release](https://img.shields.io/github/release/ekristen/aws-nuke.svg)](https://github.com/ekristen/aws-nuke/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/ekristen/aws-nuke)](https://goreportcard.com/report/github.com/ekristen/aws-nuke)
[![Maintainability](https://api.codeclimate.com/v1/badges/bf05fb12c69f1ea7f257/maintainability)](https://codeclimate.com/github/ekristen/aws-nuke/maintainability)
![GitHub Downloads (all assets, all releases)](https://img.shields.io/github/downloads/ekristen/aws-nuke/total)
![GitHub Downloads (all assets, latest release)](https://img.shields.io/github/downloads/ekristen/aws-nuke/latest/total)



## Overview

Remove all resources from an AWS account.

*aws-nuke* is stable, but it is likely that not all AWS resources are covered by it. Be encouraged to add missing
resources and create a Pull Request or to create an [Issue](https://github.com/ekristen/aws-nuke/issues/new).

## What's New in Version 3

Version 3 is a rewrite of this tool using [libnuke](https://github.com/ekristen/libnuke) with a focus on improving a number of the outstanding things
that I couldn't get done with the original project without separating out the core code into a library. See Goals
below for more.

This is not a comprehensive list, but here are some of the highlights:

* New Feature: Signed Darwin Binaries for macOS
* New Feature: Published Homebrew Tap (ekristen/tap/aws-nuke@3)
* New Feature: Global Filters
* New Feature: Run Against All Enabled Regions
* New Feature: Explain Account and Explain Config Commands
* Upcoming Feature: Filter Groups (**in progress**)
* Breaking Change: `root` command no longer triggers the run, must use subcommand `run` (alias: `nuke`)
* Breaking Change: CloudFormation Stacks now support a hold and wait for parent deletion process
* Breaking Change: Nested CloudFormation Stacks are now eligible for deletion and no longer omitted
* Completely rewrote the core of the tool as a dedicated library [libnuke](https://github.com/ekristen/libnuke)
  * This library has over 95% test coverage which makes iteration and new features easier to implement.
* Semantic Releases with notifications on issues / pull requests
* Context is passed throughout the entire library now, including the listing function and the removal function
  * This is in preparation for supporting AWS SDK Go v2
* New Resources
* Broke away from rebuy-de/aws-nuke project as a fork for reasons outlined in the history section

### Goals

- [x] Easier maintainability and bug fixing, see go report and code climate badges above
- [x] Adding additional tests around the core library
- [ ] Adding more tests around specific resource types
- [x] Adding additional resources and tooling to make adding resources easier
- [x] Adding documentation for adding resources and using the tool
- [ ] Consider adding DAG for dependencies between resource types and individual resources
- [ ] Support for AWS SDK Go v2

## Azure and Google Cloud in the desktop app

The Material AWS Nuke desktop app can also clean up Azure and Google Cloud, through the sibling tools
[azure-nuke](https://github.com/ekristen/azure-nuke) and [gcp-nuke](https://github.com/ekristen/gcp-nuke), which are built on the same libnuke core.
Open **Clouds** and turn the cloud selector:

* **Azure:** the app installs azure-nuke and the Azure CLI for you, signs you in with a device code shown on screen,
  lets you pick the tenant and subscriptions, and saves a service principal for azure-nuke (create one after typing its
  name to confirm, or paste an existing one). The client secret is stored only on this machine and is never shown again.
* **Google Cloud:** the app installs gcp-nuke and the Google Cloud CLI, signs you in through Google's own page with a
  pasted one-time code, and lets you pick the project.

Each cloud keeps its own config in the same studio, and every run starts as a dry run. Full nuke mode is AWS only for now.

## Build from source in one step

On a fresh Windows machine, with nothing installed, open a terminal in this folder and run:

```powershell
.\build.bat --run
```

It downloads pinned Go 1.26.1 and Node 22.24.0 into your user profile (each archive is checked
against the SHA-256 in `build/manifest.tsv`), builds the bundled `aws-nuke.exe`, installs the
desktop app's packages from its lockfile, packages the app, checks it against a receipt tied to the
current commit, and then starts it. No administrator rights are needed for any download; the
script asks once up front because packaging can need permission to create symbolic links. The
build is not code signed.

| Script | What it does |
| --- | --- |
| `build.bat` | Builds the desktop app into `desktop\dist\win-unpacked`. `build.bat cli` builds only `aws-nuke.exe`; `build.bat web` builds and serves the web app at `http://127.0.0.1:8740`. |
| `build-installer.bat` | Builds the setup and portable installers in `desktop\dist`, prints each path and SHA-256, then publishes them as a GitHub release with the GitHub CLI. It refuses before building when `gh` is missing or signed out, the tree has uncommitted changes, `HEAD` is not the latest commit on GitHub, or the release already exists. Add `--no-publish` to only build. |
| `download-dependencies.bat` | Fetches the pinned tools and app packages only. Safe to run again: it re-checks and skips what is already present. |

Every script accepts `/s` (or `--silent`, or `SILENT=1`) for no prompts, and `build.bat` accepts
`/run` (or `--run`, or `RUN_AFTER_BUILD=1`) to start the result after a successful build. On Linux
and macOS use `build.sh`, `build-installer.sh` and `download-dependencies.sh` with the same flags.

### Run the web app in a container

`host.bat` (or `host.sh`) starts the web app with Docker Compose from `compose.yaml`, waits until
it reports healthy and opens `http://127.0.0.1:8740`, where the first visitor creates the owner
account. `--logs` follows its log, `--status` shows it, `--update` pulls the newest image and
`--stop` stops it; data stays in the `material-aws-nuke-data` volume. The image,
`ghcr.io/ding-ding-projects/material-aws-nuke-server`, is built for linux/amd64 and linux/arm64,
and each server release also carries offline archives for `docker load`. Without Docker,
`build.bat web --run` serves the same app from source.

### Deploy it with the portable deployment app

`deploy/` holds **Material AWS Nuke Deploy**, a separate portable app (Windows portable `.exe`,
macOS `.zip`, Linux AppImage, each for x64 and arm64) that sets up and looks after server
instances for you. It checks for Docker and offers to install Docker Desktop if it is missing,
then walks through picking a target, a name, a port and an image source:

- **Registry image**: pulls `ghcr.io/ding-ding-projects/material-aws-nuke-server`.
- **Bundled source**: every build of the deployment app carries the exact source it was built
  from, checked against a SHA-256 in `source.json`. One click builds the server image from it
  locally, with no download and no checkout, or saves the source archive so you can read it.

Targets today are this computer and any Linux host you can reach over SSH with key sign-in. Each
instance gets its own Compose project and data volume, and the app lists, starts, stops,
restarts, updates, shows logs for and removes them. Removing asks you to type the instance name,
and deleting its data needs a separate hold. It only manages instances it created. VirtualBox,
VMware, USB drive, Raspberry Pi and AWS targets are listed but not yet enabled; see
`deploy/ROADMAP.md` for what each one waits on.

Build it with `build.bat deploy` (or `./build.sh deploy`) and `build-installer.bat deploy`.
Releases tagged `portable-v*` carry every platform plus `SHA256SUMS`. The app is not code signed.

## Documentation

All documentation is in the [docs/](docs) directory and is built using [Material for Mkdocs](https://squidfunk.github.io/mkdocs-material/). 

It is hosted at [https://ekristen.github.io/aws-nuke/](https://ekristen.github.io/aws-nuke/).

## History of this Fork

**Important:** this is a full fork of the original tool written by the folks over at [rebuy-de](https://github.com/rebuy-de).
This fork became necessary after attempting to make contributions and respond to issues to learn that the current
maintainers only have time to work on the project about once a month and while receptive to bringing in other 
people to help maintain, made it clear it would take time. Considering the feedback cycle was already weeks on 
initial communications, I had to make the hard decision to fork and maintain it.

### libnuke

I also needed a version of this tool for Azure and GCP, and initially I just copied and altered the code I needed for
Azure, but I didn't want to have to maintain multiple copies of the same code, so I decided to create 
[libnuke](https://github.com/ekristen/libnuke) to abstract all the code that was common between the two tools and write
proper unit tests for it. 

## Attribution, License, and Copyright

The rewrite of this tool to use [libnuke](https://github.com/ekristen/libnuke) would not have been possible without the
hard work that came before me on the original tool by the team and contributors over at [rebuy-de](https://github.com/rebuy-de)
and their original work on [rebuy-de/aws-nuke](https://github.com/rebuy-de/aws-nuke).

This tool is licensed under the MIT license. See the [LICENSE](LICENSE) file for more information. The bulk of this
tool was rewritten to use [libnuke](https://github.com/ekristen/libnuke) which was in part originally sourced from
[rebuy-de/aws-nuke](https://github.com/rebuy-de/aws-nuke).

## Contribute

You can contribute to *aws-nuke* by forking this repository, making your changes and creating a Pull Request against
this repository. If you are unsure how to solve a problem or have other questions about a contributions, please create
a GitHub issue.

## Dim Sum condition

The dim sum code (the dim sum surprise, its switch and the dim sum release code
names) can never be turned off and may not be modified, removed or bypassed
without written permission. See `ADDITIONAL-TERMS.md`.

## Feature conditions

Each feature the software ships is protected by its own condition in `ADDITIONAL-TERMS.md`. No one may modify,
remove, disable or bypass a protected feature without written permission.
