#!/bin/sh
# ARTEX supervisor start script (Linux / macOS).
#
# Usage:
#   ./start.sh                          foreground (Ctrl-C to stop)
#   nohup ./start.sh >artex.log 2>&1 &  background
#   ./start.sh -addr :9000              extra args are passed through to artex
#
# The script only runs artex and decides whether to relaunch it based on the
# exit code. Downloads, checksum verification, and binary swaps stay in Go
# (selfupdate package) so the shell script stays simple:
#
#   0       normal stop          -> stop loop
#   75      restart requested    -> relaunch immediately (one-click update/rollback)
#   78      startup/config error -> print error and exit (do not loop)
#   other   crash                -> backoff and relaunch (1..60s)
set -u

cd "$(dirname "$0")" || exit 1

BIN=./artex
[ -x "$BIN" ] || {
	echo "[artex] executable not found: $BIN — run 'npm run build' first." >&2
	exit 1
}

# Fail fast with actionable instructions on a fresh machine instead of letting
# the Go binary crash and the watchdog restart it forever.
if [ -z "${ARTEX_PG_DSN:-}" ] && [ -z "${ARTEX_CONFIG:-}" ] && [ ! -f config.json ]; then
	echo "[artex] database config not found (no config.json and ARTEX_PG_DSN is unset)." >&2
	echo "  Create one:  cp config.example.json config.json   # then edit the database section" >&2
	echo "  Or set:      export ARTEX_PG_DSN='postgres://user:pass@127.0.0.1:5432/artex?sslmode=disable'" >&2
	exit 1
fi

RESTART_CODE=75
STARTUP_ERROR_CODE=78
MAX_DELAY=60

child=0
stopping=0

# 转发停止信号给 artex 本体。
#
# 进程管理器（如 systemd）或 `kill` 通常只把 SIGTERM 发给本脚本（PID），不会转发给
# 子进程。不转发的话 artex 收不到信号、做不了优雅关闭，可能在被强杀前把正在跑的
# 任务断在半路。
forward() {
	stopping=1
	if [ "$child" -ne 0 ]; then
		kill -TERM "$child" 2>/dev/null || true
	fi
}
trap forward INT TERM

delay=1
while :; do
	"$BIN" "$@" &
	child=$!

	# 信号会打断 wait 并让它返回 >128。此时子进程其实还在做优雅关闭，
	# 必须再 wait 一次才能拿到它真正的退出码。
	wait "$child"
	code=$?
	if [ "$code" -gt 128 ]; then
		wait "$child"
		code=$?
	fi
	child=0

	if [ "$stopping" -eq 1 ]; then
		echo "[artex] stopped"
		exit 0
	fi

	case "$code" in
		0)
			echo "[artex] exited normally"
			exit 0
			;;
		"$RESTART_CODE")
			# 更新/回滚已就绪：重跑后 artex 会在启动时完成换装（见 selfupdate.Bootstrap）。
			echo "[artex] restart requested (applying new version)..."
			delay=1
			;;
		"$STARTUP_ERROR_CODE")
			echo "[artex] startup failed (database/config/port). Fix the error above, then run 'npm run start' again." >&2
			exit 1
			;;
		*)
			echo "[artex] exited unexpectedly (code=$code), restarting in ${delay}s" >&2
			sleep "$delay"
			delay=$((delay * 2))
			[ "$delay" -gt "$MAX_DELAY" ] && delay=$MAX_DELAY
			;;
	esac
done
