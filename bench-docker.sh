#!/bin/sh
# Builds every benchmark in Docker, then runs them one after another, writing results-go.txt, results-other.txt,
# results.md and charts/ into this directory. Arguments are passed to cmd/bench: try -count 1 for a quick run, or
# -outputs to see what each library makes of each kind of post.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
image=bbcode-benchmarks

docker build --tag "$image" "$here"

# With rootless Docker, root in the container is the user running this, so files it writes belong to them. Otherwise,
# the container runs as that user.
user=
if ! docker info --format '{{.SecurityOptions}}' | grep -q rootless; then
	user="--user $(id -u):$(id -g)"
fi

# shellcheck disable=SC2086 # $user is empty or two words.
exec docker run --rm $user --volume "$here:/out" "$image" "$@"
