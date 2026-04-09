#!/bin/bash
# HELP: TheConsigliere
# ICON: theconsigliere
# GRID: theconsigliere

. /opt/muos/script/var/func.sh
echo app >/tmp/act_go

GOV_GO="/tmp/gov_go"
[ -e "$GOV_GO" ] && cat "$GOV_GO" >"$(GET_VAR "device" "cpu/governor")"

CUR_DIR="$(dirname "$0")"
cd "$CUR_DIR" || exit 1

export CFW=MUOS
export LD_LIBRARY_PATH=$CUR_DIR/lib:$LD_LIBRARY_PATH

./theconsigliere
