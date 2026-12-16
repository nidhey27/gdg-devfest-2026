#!/usr/bin/env bash
# Send 200 requests, 50 at a time, and count how many different copies answered.
# Each copy puts its own name in the X-Instance header.
# Usage: ./scripts/instances.sh https://viral-app-xxxx.a.run.app
set -euo pipefail
URL="${1:?usage: instances.sh URL}"

n=$(seq 200 | xargs -P 50 -I{} curl -s -o /dev/null -D - "$URL/work" \
      | awk -F': ' 'tolower($1)=="x-instance" {print $2}' | sort -u | wc -l | tr -d ' ')
echo "Copies answering right now: $n"
