#!/bin/sh
# Prints the English release notes of one version, for the GitHub release page.
#
#   scripts/release-notes.sh v0.10.1 [RELEASE_NOTES.md]
#
# Fails without output if the version has no entry or an empty one. GitHub
# renders every newline of a release text as a line break, so wrapped lines are
# joined; headings move up one level because the page already has a title.
set -eu

tag=${1:-}
file=${2:-RELEASE_NOTES.md}

if [ -z "$tag" ]; then
	echo "usage: $0 <tag> [file]" >&2
	exit 2
fi
if [ ! -r "$file" ]; then
	echo "$0: cannot read $file" >&2
	exit 1
fi

notes=$(awk -v tag="$tag" '
	# Blank lines before the first text are dropped.
	function out(s) { if (s != "" || started) print s; if (s != "") started = 1 }
	function flush() { if (line != "") out(line); line = "" }

	# Fences come first: a "## " inside one is code, not a heading.
	/^ *```/           { fenced = !fenced; if (wanted) { flush(); out($0) }; next }
	fenced             { if (wanted) out($0); next }
	/^## /             { english = ($0 == "## English Release Notes"); wanted = 0; next }
	!english           { next }
	/^### /            { if (wanted) exit; wanted = ($2 == tag); next }
	!wanted            { next }
	/^---$/            { exit }
	/^[ \t]*$/         { flush(); out(""); next }
	/^#### /           { flush(); out(substr($0, 2)); next }
	/^ *(\||([-*>]|[0-9]+\.) )/ { flush(); line = $0; next }
	                   { sub(/^ +/, ""); line = (line == "" ? $0 : line " " $0) }
	END                { flush() }
' "$file")

# Headings alone are not an entry.
if ! printf '%s\n' "$notes" | grep -qv -e '^$' -e '^#'; then
	echo "$0: $file has no English entry for $tag" >&2
	exit 1
fi
printf '%s\n' "$notes"
