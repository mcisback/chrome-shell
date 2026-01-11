#!/bin/bash
#
set -a          # automatically export all variables
source .env
set +a          # stop auto-exporting

echo "Starting Chrome... $CHROME"
"$CHROME" --remote-debugging-port=9222 \
          --user-data-dir="/tmp/chrome-debug" \
          --no-first-run \
          --no-default-browser-check
