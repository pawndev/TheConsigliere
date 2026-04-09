#!/bin/bash
CUR_DIR="$(dirname "$0")"
cd "$CUR_DIR/TheConsigliere" || exit 1

export CFW=BATOCERA
export LD_LIBRARY_PATH="$CUR_DIR/TheConsigliere/lib:$LD_LIBRARY_PATH"

./theconsigliere

exit 0
