#!/bin/sh
# What changed between two releases, from the commit subjects (Conventional Commits: "feat(dns): ...").
#
#   changelog.sh <tag> [<previous tag>]   one release, in Markdown: the release notes' top half (release.yml, release-ap.yml)
#   changelog.sh --all                    every release of both products, newest first: CHANGELOG.md
#   changelog.sh --previous <tag>         the previous tag of the same product, or nothing (the release workflows use it)
#
# The router (tags v*) and the access point (tags ap-v*) are two series in one repository. A release is compared with the previous
# tag of its own series that its history contains, and only commits that touch its own files are listed: the router leaves out the
# access point's program and board, the access point keeps only what goes into it (its program, the shared code, the web interface,
# its board). Needs the tags: check out with fetch-depth 0.
set -eu

repo="${GITHUB_REPOSITORY:-aj23-code/peakrouteos}"

series_pattern() { case "$1" in ap-*) echo 'ap-v*' ;; *) echo 'v*' ;; esac; }
product() { case "$1" in ap-*) echo 'Frostline AP' ;; *) echo 'Frostline OS' ;; esac; }

# the files a release of this series is built from, as git pathspecs
paths() {
	case "$1" in
	ap-*) echo 'cmd/peakroute-ap internal web image/boards/ubnt-u6plus buildImageU6Plus.sh go.mod go.sum' ;;
	*) echo '. :(exclude)cmd/peakroute-ap :(exclude)image/boards :(exclude)buildImageU6Plus.sh' ;;
	esac
}

# the nearest other tag of the series in the tag's history: on the same commit too (a rebuild for Debian's updates is a new tag on
# the commit of the release it rebuilds)
previous_tag() {
	git describe --tags --abbrev=0 --match "$(series_pattern "$1")" --exclude "$1" "$1" 2>/dev/null || true
}

# one release's changes, grouped by kind. $1 tag, $2 previous tag (may be empty: the first release), $3 heading level of the groups
changes() {
	tag=$1 prev=$2 h=$3
	range=$tag
	[ -n "$prev" ] && range="$prev..$tag"
	# shellcheck disable=SC2046 # the pathspecs are split on purpose
	git log --no-merges --format='%h%x09%s' "$range" -- $(paths "$tag") | awk -F '\t' -v h="$h" '
	function label(s,   u) {
		u = toupper(s)
		if (s ~ /^(ap|api|dhcp|dns|ddns|ipv6|lldp|snmp|sqm|ui|vpn|wan|u6plus)$/) return (s == "u6plus" ? "U6+" : u)
		gsub(/-/, " ", s)
		return toupper(substr(s, 1, 1)) substr(s, 2)
	}
	{
		hash = $1; subj = $2; kind = "other"; scope = ""; text = subj
		if (match(subj, /^[a-z]+(\([^)]*\))?!?: /)) {
			head = substr(subj, 1, RLENGTH - 2); text = substr(subj, RLENGTH + 1)
			sub(/!$/, "", head)
			kind = head; sub(/\(.*/, "", kind)
			if (match(head, /\(.*\)/)) scope = substr(head, RSTART + 1, RLENGTH - 2)
		}
		if (kind == "feat") g = 1; else if (kind == "fix") g = 2; else if (kind == "ui") g = 3; else if (kind == "perf") g = 4
		else if (kind == "docs") g = 5; else g = 6
		text = toupper(substr(text, 1, 1)) substr(text, 2)
		line = "- " (scope != "" ? "**" label(scope) ":** " : "") text " (" hash ")"
		out[g] = out[g] line "\n"; n++
	}
	END {
		if (n == 0) { print "No code changes since the previous release: built again from the same code, with the Debian packages of the day.\n"; exit }
		split("New|Fixes|Interface|Faster|Documentation|Under the hood", name, "|")
		for (g = 1; g <= 6; g++) if (out[g] != "") printf "%s %s\n\n%s\n", h, name[g], out[g]
	}'
}

one() {
	tag=$1 prev=${2:-$(previous_tag "$1")}
	if [ -n "$prev" ]; then
		echo "## What's changed since ${prev#ap-}"
	else
		echo "## What's in it"
	fi
	echo
	changes "$tag" "$prev" '###'
	[ -n "$prev" ] && echo "**Full list of commits:** https://github.com/$repo/compare/$prev...$tag"
	return 0
}

all() {
	cat <<'EOF'
# Changelog

Every release of Frostline OS (the router, tags `v*`) and Frostline AP (the access point, tags `ap-v*`), newest first. Each entry
lists the commits between it and the previous release of the same product. The same text is at the top of each
[GitHub release](https://github.com/aj23-code/peakrouteos/releases).

This file is made from the commit history: `.github/scripts/changelog.sh --all > CHANGELOG.md` (run it after each release).
EOF
	git tag --sort=-creatordate | while read -r tag; do
		prev=$(previous_tag "$tag")
		date=$(git log -1 --format=%cs "$tag")
		echo
		echo "## $(product "$tag") ${tag#ap-} ($date)"
		echo
		if [ -n "$prev" ]; then echo "Since ${prev#ap-}. [Commits](https://github.com/$repo/compare/$prev...$tag)"; echo; fi
		changes "$tag" "$prev" '###' | sed -e '${/^$/d;}'
	done
}

case "${1:-}" in
--all) all ;;
--previous) previous_tag "${2:?usage: $0 --previous <tag>}" ;;
'' | -*) echo "usage: $0 <tag> [<previous tag>] | --all" >&2; exit 2 ;;
*) one "$@" ;;
esac
