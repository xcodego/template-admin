#!/usr/bin/env bash
set -euo pipefail

# 在 cmd/ 下执行代码生成（读 api.yaml，生成 handler/service/swagger 等）。
ROOT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$ROOT_DIR/cmd"

echo "running api codegen in $ROOT_DIR/cmd"
go run .
echo "cmdbuild done"

# 编译前端：产物输出到与 client 同级的 dist/（即 $ROOT_DIR/dist）。
# package.json 的 build 脚本用了 Windows 的 SET，这里直接调 vue-cli-service，避免跨平台问题。
cd "$ROOT_DIR/client"
echo "building client -> $ROOT_DIR/dist"
export NODE_OPTIONS=--openssl-legacy-provider
npx vue-cli-service build --dest ../dist
echo "client build done: $ROOT_DIR/dist"
