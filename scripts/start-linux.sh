#!/bin/sh
# 轻量启动器：维护更新后的正常退出会自动拉起；无需 Docker。
set -u
cd "$(dirname "$0")"
CABINET_RUN_DATA="${CABINET_RUN_DATA:-./data}"
child=""
stop() {
    trap - INT TERM
    if [ -n "$child" ]; then
        kill -TERM "$child" 2>/dev/null || true
        wait "$child" 2>/dev/null || true
    fi
    exit 0
}
trap stop INT TERM
while :; do
    ./cabinet-server -data-dir "$CABINET_RUN_DATA" "$@" &
    child=$!
    wait "$child" || true
    child=""
    sleep 2
done
