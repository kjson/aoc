#!/bin/sh
# usage: ./fetch.sh <year> <day>   (AOC_SESSION from env or .env)
set -e
cd "$(dirname "$0")"
[ -f .env ] && . ./.env
mkdir -p "$1/inputs"
curl -sf -A "aoc-fetch" -b "session=$AOC_SESSION" \
  "https://adventofcode.com/$1/day/$2/input" -o "$1/inputs/$(printf %02d "$2").txt"
