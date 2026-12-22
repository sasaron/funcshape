#!/bin/sh
# Counts what each analyzer reports on the standard library and on
# k8s.io/client-go, and keeps the reports for reading.
#
#   scripts/measure.sh [client-go tag] [output dir]
#
# The counts in docs/support-scope.md come from this script.
set -eu

tag=${1:-v0.37.4}
out=${2:-measure-out}
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p "$out"
out=$(CDPATH= cd -- "$out" && pwd)

(cd "$root" && go build -o "$work/funcshape" ./cmd/funcshape)
git clone --quiet --depth 1 --branch "$tag" https://github.com/kubernetes/client-go "$work/client-go" 2>/dev/null

# measure <name> <dir> <pattern>
measure() {
	for a in wholeguard namedshadow unitresult featureenvy branchtail; do
		(cd "$2" && "$work/funcshape" "-$a" "$3" >"$out/$1-$a.txt" 2>&1) || {
			# 3 means it reported something; any other status would count a failure as few or no reports.
			status=$?
			[ "$status" -eq 3 ] || {
				echo "$1 $a: funcshape exited with status $status; see $out/$1-$a.txt" >&2
				exit 1
			}
		}
		n=$(grep -cE '\.go:[0-9]+:[0-9]+: ' "$out/$1-$a.txt" || true)
		echo "$1 $a $n"
	done
}

echo "go $(go env GOVERSION), client-go $tag"
measure std "$root" std
measure client-go "$work/client-go" ./...
