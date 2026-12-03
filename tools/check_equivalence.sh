#!/usr/bin/env bash
# Acceptance check: the built-in 档位1..6 presets must reproduce the
# reference engine pixel for pixel.  Renders into tmp/ only.
#
#   tools/check_equivalence.sh <src_dir> <reference_dir> <level>
#
# Example:
#   tools/check_equivalence.sh path/to/frames path/to/reference_postfx 4
set -euo pipefail
cd "$(dirname "$0")/.."
if [ "$#" -ne 3 ]; then
  echo "usage: tools/check_equivalence.sh <src_dir> <reference_dir> <level>" >&2
  exit 2
fi
src=$1
ref=$2
level=$3
out="tmp/equivalence/level$level"
./bin/postfx.exe render -preset "$level" -o "$out" "$src" > /dev/null
./bin/postfx.exe compare "$out" "$ref"
