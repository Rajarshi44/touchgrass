#!/bin/sh
# Installs touchgrass as $1 for bin/touchgrass. An AI tool can start that several times at once: one
# installs, the others wait for it.
set -u
mkdir -p "$(dirname "$1")"
lock="$(dirname "$1")/.touchgrass-installing" # a link whose target is the number of the process that installs
waited=0
until ln -s $$ "$lock" 2>/dev/null; do
  if [ "$waited" -ge 600 ] || ! kill -0 "$(readlink "$lock")" 2>/dev/null; then rm -f "$lock"; fi
  sleep 1
  waited=$((waited + 1))
done
trap 'rm -f "$lock"' EXIT
if [ ! -x "$1" ]; then
  sh "$(dirname "$0")/../install.sh"
  # Make the data folder now, while nobody else is starting.
  if [ -x "$1" ]; then "$1" mcp </dev/null; fi
fi
