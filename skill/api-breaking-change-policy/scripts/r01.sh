#!/bin/sh
# Finds SK090-R01 (removed field, endpoint or enum value) in a changes file.
# Exit 0: no findings, 1: findings, 2: usage error or unreadable file.
if [ "$#" -ne 1 ]; then
  echo "usage: r01.sh <changes-file>" >&2
  exit 2
fi
file=$1
if [ ! -f "$file" ] || [ ! -r "$file" ]; then
  echo "r01.sh: cannot read the changes file" >&2
  exit 2
fi
dir=$(dirname "$0")
awk -v file="$file" -f "$dir/r01.awk" "$file"
