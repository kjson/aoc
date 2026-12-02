#!/bin/sh
# usage: ./fetch.sh <year> <day>   (needs AOC_SESSION)
set -e
mkdir -p "$1/inputs"
curl -sf -A "aoc-fetch" -b "session=$AOC_SESSION" \
  "https://adventofcode.com/$1/day/$2/input" -o "$1/inputs/$(printf %02d "$2").txt"
