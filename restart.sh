#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$ROOT_DIR"

PID_FILE="$ROOT_DIR/main.pid"
LOG_FILE="$ROOT_DIR/main.log"
BIN_FILE="$ROOT_DIR/bin/template-admin"

# 先编译好再停旧进程，缩短端口空窗，避免前端代理在编译期间打出 500。
mkdir -p "$(dirname "$BIN_FILE")"
echo "building $BIN_FILE"
go build -o "$BIN_FILE" .

"$ROOT_DIR/stop.sh"

# setsid/nohup 脱离当前 shell，避免工具会话结束后把服务一起带走。
if command -v setsid >/dev/null 2>&1; then
  setsid "$BIN_FILE" >>"$LOG_FILE" 2>&1 </dev/null &
else
  nohup "$BIN_FILE" >>"$LOG_FILE" 2>&1 </dev/null &
fi
NEW_PID=$!
echo "$NEW_PID" >"$PID_FILE"

# 等端口起来，最多约 10s；失败把日志尾部打出来方便排查。
PORT="$(awk -F: '/^[[:space:]]*http:[[:space:]]*/ { gsub(/[[:space:]]/, "", $2); print $2; exit }' "$ROOT_DIR/config/config.yaml")"
ok=0
for _ in $(seq 1 50); do
  if lsof -tiTCP:"$PORT" -sTCP:LISTEN >/dev/null 2>&1; then
    ok=1
    break
  fi
  # 进程已挂则不必空等
  if ! kill -0 "$NEW_PID" 2>/dev/null; then
    break
  fi
  sleep 0.2
done

if [[ "$ok" -ne 1 ]]; then
  echo "start failed pid=$NEW_PID port=$PORT, last log:" >&2
  tail -n 40 "$LOG_FILE" >&2 || true
  exit 1
fi

echo "started pid=$NEW_PID port=$PORT, log=$LOG_FILE"
