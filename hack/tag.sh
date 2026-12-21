#!/usr/bin/env bash
# Tags main as v<flake version>-pia<upstream commit date>r<n> and pushes the
# tag, which publishes the image. n is one past the highest earlier r<n> of the
# same pair.
set -euo pipefail

git fetch --quiet --tags origin main
commit="$(git rev-parse FETCH_HEAD)"

version="$(git show "$commit:flake.nix" | sed -n 's/^ *version = "\(.*\)";/\1/p')"
rev="$(git show "$commit:Dockerfile" | sed -n 's/^ARG PIA_VERSION=//p')"
date="$(gh api "repos/pia-foss/manual-connections/commits/$rev" --jq '.commit.committer.date[:10]')"

prefix="v$version-pia$date"
last="$(git tag -l "${prefix}r*" | sed 's/.*r//' | sort -n | tail -n1)"
tag="${prefix}r$((${last:--1} + 1))"

git tag "$tag" "$commit"
git push origin "$tag"
echo "$tag"
