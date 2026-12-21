#!/usr/bin/env bash
# Tags main as v<flake version>-pia<upstream commit date>r<n> and pushes the
# tag, which publishes the image. n counts earlier tags of the same pair.
set -euo pipefail

version="$(sed -n 's/^ *version = "\(.*\)";/\1/p' flake.nix)"
rev="$(sed -n 's/^ARG PIA_VERSION=//p' Dockerfile)"
date="$(gh api "repos/pia-foss/manual-connections/commits/$rev" --jq '.commit.committer.date[:10]')"

git fetch --quiet --tags origin main
prefix="v$version-pia$date"
tag="${prefix}r$(git tag -l "${prefix}r*" | wc -l)"

git tag "$tag" origin/main
git push origin "$tag"
echo "$tag"
