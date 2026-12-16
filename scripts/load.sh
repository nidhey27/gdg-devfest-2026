#!/usr/bin/env bash
# "The app just went viral": send traffic in three steps so the number of
# copies climbs on the Cloud Run Metrics page.
# Needs hey: brew install hey
# Usage: URL=https://viral-app-xxxx.a.run.app ./scripts/load.sh
set -euo pipefail
URL="${URL:?set URL to your Cloud Run URL}"

for users in 5 40 100; do
  echo "=== $users users for 60 seconds ==="
  hey -z 60s -c "$users" "$URL/work" | grep -E "Requests/sec|99%% in|responses"
  ./scripts/instances.sh "$URL"
done
