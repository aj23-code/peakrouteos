#!/bin/sh
# Which Debian packages changed between two releases, in Markdown for the release notes:
#
#   package-changes.sh OLD.packages NEW.packages PREVIOUS-TAG
#
# A .packages file has one line "name version" per package (written by buildImage.sh and buildImageU6Plus.sh, attached to every
# release). Prints a section listing the packages whose version changed, were added or were removed, and nothing when none did.
set -eu
old="${1:?usage: package-changes.sh OLD NEW PREVIOUS-TAG}" new="${2:?}" prev="${3:?}"

awk -v prev="${prev#ap-}" '
	NR == FNR { if ($1 != "") was[$1] = $2; next }
	$1 != "" { now[$1] = $2 }
	END {
		for (p in now) {
			if (!(p in was)) lines[++n] = p " " now[p] " (new)"
			else if (was[p] != now[p]) lines[++n] = p " " was[p] " -> " now[p]
		}
		for (p in was) if (!(p in now)) lines[++n] = p " " was[p] " (removed)"
		if (n == 0) exit
		# sorted by name, so the list reads like the package list
		for (i = 2; i <= n; i++) { v = lines[i]; for (j = i - 1; j > 0 && lines[j] > v; j--) lines[j + 1] = lines[j]; lines[j + 1] = v }
		printf "### Debian packages\n\n%d package%s changed since %s (Debian'\''s fixes of the day this was built):\n\n", n, (n == 1 ? "" : "s"), prev
		print "<details><summary>The list</summary>\n\n```"
		for (i = 1; i <= n; i++) print lines[i]
		print "```\n\n</details>\n"
	}' "$old" "$new"
