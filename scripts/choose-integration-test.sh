#!/usr/bin/env sh
set -eu

# Interactive selector for integration tests in ./integration
# - Lists available tests via `go test -list` (filters to Test*)
# - Prompts for a selection
# - Runs the chosen test with -tags=integration
#
# Usage:
#   bash scripts/choose-integration-test.sh [additional go test flags]
# Examples:
#   bash scripts/choose-integration-test.sh -race
#   DEVICEMGR_API_URL=http://127.0.0.1:8090 bash scripts/choose-integration-test.sh -count=1 -v

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REPO_ROOT="${SCRIPT_DIR%/scripts}"
cd "$REPO_ROOT"

if ! command -v go >/dev/null 2>&1; then
  echo "Error: go is not installed or not in PATH" >&2
  exit 1
fi

PKG="./integration"

# Gather test names using Go's test lister (save to a temp file for portability)
TESTS_FILE="$(mktemp)"
trap 'rm -f "$TESTS_FILE"' EXIT INT TERM
if ! go test -tags=integration -list . "$PKG" 2>/dev/null | awk '/^Test/ {print $1}' >"$TESTS_FILE"; then
  echo "Failed to list tests for $PKG" >&2
  exit 1
fi

NUM_TESTS=$(wc -l <"$TESTS_FILE" | tr -d '[:space:]')
if [ "${NUM_TESTS:-0}" -eq 0 ]; then
  echo "No integration tests found in $PKG."
  exit 1
fi

echo "Available integration tests:" >&2
nl -w2 -s') ' "$TESTS_FILE" >&2

echo
printf "Select a test to run (1-%s or q to quit): " "$NUM_TESTS" >&2
read -r CHOICE || CHOICE=""

case "$CHOICE" in
  q|Q)
    echo "Aborted."
    exit 0
    ;;
esac

# Validate numeric
case "$CHOICE" in
  ''|*[!0-9]*)
    echo "Invalid selection: $CHOICE" >&2
    exit 1
    ;;
esac

if [ "$CHOICE" -lt 1 ] || [ "$CHOICE" -gt "$NUM_TESTS" ]; then
  echo "Invalid selection: $CHOICE (must be 1-$NUM_TESTS)" >&2
  exit 1
fi

SELECTED_TEST=$(sed -n "${CHOICE}p" "$TESTS_FILE")

echo "Running: go test -tags=integration $PKG -run ^${SELECTED_TEST}$ ${*:-}"
echo

# Always disable cache for interactive runs unless user overrides via -count
COUNT_FLAG="-count=1"
for arg in "$@"; do
  case "$arg" in
    -count|-count=*) COUNT_FLAG=""; break ;;
  esac
done

if [ -n "$COUNT_FLAG" ]; then
  exec go test -tags=integration "$PKG" -run "^${SELECTED_TEST}$" "$COUNT_FLAG" "$@" -v
else
  exec go test -tags=integration "$PKG" -run "^${SELECTED_TEST}$" "$@" -v
fi
