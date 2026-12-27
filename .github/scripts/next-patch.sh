#!/bin/sh
# The next patch version of a release tag, keeping its product prefix and its suffix:
#
#   next-patch.sh v2.0.4-beta      v2.0.5-beta
#   next-patch.sh ap-v1.0.2-beta   ap-v1.0.3-beta
#
# Fails (status 1, no output) for a tag that is not prefix + major.minor.patch. The weekly debian-security workflow names its rebuilds with it.
set -eu
tag="${1:?usage: next-patch.sh TAG}"
case "$tag" in ap-v*) prefix=ap-v ;; v*) prefix=v ;; *) exit 1 ;; esac
rest=${tag#"$prefix"}
ver=$(printf '%s\n' "$rest" | sed -nE 's/^([0-9]+\.[0-9]+\.[0-9]+).*/\1/p')
[ -n "$ver" ] || exit 1
suffix=${rest#"$ver"}
IFS=. read -r major minor patch <<VERSION
$ver
VERSION
echo "${prefix}${major}.${minor}.$((patch + 1))${suffix}"
