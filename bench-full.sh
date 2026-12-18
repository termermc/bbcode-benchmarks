#!/bin/sh
cd "$(dirname "$0")" || exit 1

./bench-docker.sh 2>&1 | tee bench.log
