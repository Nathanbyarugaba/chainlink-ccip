#!/usr/bin/env bash
# run_gobra.sh — wrapper to run Gobra over the verification models.
#
# Environment:
#   GOBRA_JAR  path to assembled gobra.jar (default: $HOME/gobra-tools/gobra/target/scala-2.13/gobra.jar)
#   Z3_EXE     path to Z3 4.8.7 executable (default: $HOME/gobra-tools/z3-4.8.7-x64-ubuntu-16.04/bin/z3)
#
# Usage:
#   ./run_gobra.sh                 # verify every models/*.gobra, writing logs/<name>.log
#   ./run_gobra.sh models/foo.gobra [more.gobra ...]   # verify specific files
set -u

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
GOBRA_JAR="${GOBRA_JAR:-$HOME/gobra-tools/gobra/target/scala-2.13/gobra.jar}"
export Z3_EXE="${Z3_EXE:-$HOME/gobra-tools/z3-4.8.7-x64-ubuntu-16.04/bin/z3}"
LOGDIR="$HERE/logs"
mkdir -p "$LOGDIR"

if [[ ! -f "$GOBRA_JAR" ]]; then
  echo "ERROR: gobra.jar not found at $GOBRA_JAR (set GOBRA_JAR)" >&2
  exit 2
fi
if [[ ! -x "$Z3_EXE" ]]; then
  echo "ERROR: z3 not found/executable at $Z3_EXE (set Z3_EXE)" >&2
  exit 2
fi

run_one() {
  local f="$1"
  local name; name="$(basename "$f" .gobra)"
  local log="$LOGDIR/$name.log"
  echo "=== verifying $f ===" | tee "$log"
  # Per-file flags may be embedded via the `// ##(...)` header; we also pass --overflow globally.
  java -Xss128m -jar "$GOBRA_JAR" --overflow -i "$f" 2>&1 | tee -a "$log"
  echo "(exit ${PIPESTATUS[0]})" | tee -a "$log"
}

if [[ $# -gt 0 ]]; then
  for f in "$@"; do run_one "$f"; done
else
  for f in "$HERE"/models/*.gobra; do run_one "$f"; done
fi
