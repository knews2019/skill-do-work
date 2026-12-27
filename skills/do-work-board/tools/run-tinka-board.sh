#!/usr/bin/env bash
set -euo pipefail

if [[ ! -f tinka/app/cli.mjs ]]; then
  if [[ ! -f tinka/setup.mjs ]]; then
    echo "Tinka is not configured in this project. Add Tinka first." >&2
    exit 1
  fi
  node tinka/setup.mjs
fi

# A port change notice can mention the old server. Only use the checked start result.
start_output="$(node tinka/app/cli.mjs start --config tinka/local/config.json)"
printf '%s\n' "$start_output"
checked_address=' on (http://127\.0\.0\.1:[0-9]+/) \(PID [0-9]+\)\. Checked:'
if [[ ! ${start_output##*$'\n'} =~ $checked_address ]]; then
  echo "Tinka did not confirm the project address. Browser left closed." >&2
  exit 1
fi
board_url="${BASH_REMATCH[1]}"
case "$OSTYPE" in
  darwin*) open "$board_url" ;;
  msys*|cygwin*) rundll32.exe url.dll,FileProtocolHandler "$board_url" ;;
  *) xdg-open "$board_url" ;;
esac || echo "Open $board_url in your browser." >&2
