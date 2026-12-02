#!/usr/bin/env bash
# serve-docs.sh — run the Pigeon Hugo docs site locally in the background.
# Usage: serve-docs.sh [start|stop|restart|status|log] [PORT]
# Without an explicit PORT, picks the first free port starting at 1313, so it
# never clashes with other local sites already listening there.
set -euo pipefail

SITE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../site" && pwd)"
PID_FILE="${PID_FILE:-/tmp/pigeon-docs.pid}"
PORT_FILE="${PORT_FILE:-/tmp/pigeon-docs.port}"
LOG_FILE="${LOG_FILE:-/tmp/pigeon-docs.log}"
EXPLICIT_PORT="${2:-${PORT:-}}"
BASE_PORT="${EXPLICIT_PORT:-1313}"

port_free() { ! (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null; }

pick_port() {
    local p="$1" last=$(( $1 + 100 ))
    while (( p <= last )); do
        if port_free "$p"; then echo "$p"; return 0; fi
        p=$(( p + 1 ))
    done
    return 1
}

running() { [ -f "$PID_FILE" ] && kill -0 "$(cat "$PID_FILE")" 2>/dev/null; }
current_port() { cat "$PORT_FILE" 2>/dev/null || echo "$BASE_PORT"; }

port_for_start() {
    if [ -n "$EXPLICIT_PORT" ]; then
        if ! port_free "$EXPLICIT_PORT"; then
            echo "ERROR: port $EXPLICIT_PORT is already in use" >&2
            return 1
        fi
        echo "$EXPLICIT_PORT"
    else
        pick_port "$BASE_PORT" || {
            echo "ERROR: no free port in $BASE_PORT-$((BASE_PORT + 100))" >&2
            return 1
        }
    fi
}

case "${1:-start}" in
    start)
        if running; then
            echo "already running (pid $(cat "$PID_FILE"), http://localhost:$(current_port))"
            exit 0
        fi
        if ! command -v hugo &>/dev/null; then
            echo "ERROR: hugo not found. Install Hugo extended >= 0.168.0" >&2
            exit 1
        fi
        port="$(port_for_start)" || exit 1
        cd "$SITE_DIR"
        nohup hugo server --disableFastRender --port "$port" >"$LOG_FILE" 2>&1 &
        echo $! > "$PID_FILE"
        echo "$port" > "$PORT_FILE"
        for _ in $(seq 1 10); do
            running && break
            sleep 0.3
        done
        if ! running; then
            echo "ERROR: hugo failed to start; last log lines:" >&2
            tail -n 20 "$LOG_FILE" >&2 || true
            rm -f "$PID_FILE" "$PORT_FILE"
            exit 1
        fi
        echo "started (pid $(cat "$PID_FILE")) — http://localhost:$port"
        echo "log: $LOG_FILE"
        ;;
    stop)
        if running; then
            kill "$(cat "$PID_FILE")" && rm -f "$PID_FILE" "$PORT_FILE"
            echo "stopped"
        else
            echo "not running"; rm -f "$PID_FILE" "$PORT_FILE"
        fi
        ;;
    restart)
        "$0" stop
        if [ -n "$EXPLICIT_PORT" ]; then
            exec "$0" start "$EXPLICIT_PORT"
        else
            exec "$0" start
        fi
        ;;
    status)
        if running; then
            echo "running (pid $(cat "$PID_FILE")) — http://localhost:$(current_port)"
        else
            echo "not running"
        fi
        ;;
    log)
        tail -n "${LOG_LINES:-40}" "$LOG_FILE"
        ;;
    *)
        echo "Usage: $0 [start|stop|restart|status|log] [PORT]" >&2
        exit 2
        ;;
esac