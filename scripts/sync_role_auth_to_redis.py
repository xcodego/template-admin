#!/usr/bin/env python3
"""把 x_admin_role.role_data 扁平化后写入 Redis，供鉴权 HGET。

Redis key: {project}:admin:role:auth:{merchant_id}:{role_id}
field: 点分权限路径（仅 auth=1），value: 1
"""

from __future__ import annotations

import json
import sys
from pathlib import Path

import pymysql
import yaml
from redis.cluster import RedisCluster

ROOT = Path(__file__).resolve().parents[1]
PROJECT = "kthird"  # 与 main.go NewOption 第一个参数一致


def load_config() -> dict:
    path = ROOT / "config" / "config.yaml"
    with path.open(encoding="utf-8") as f:
        return yaml.safe_load(f)


def flatten(nodes: list | None, path: str = "") -> dict[str, int]:
    """对齐 sharkauth.Flatten：只收录 Auth==1 的节点路径。"""
    out: dict[str, int] = {}
    if not nodes:
        return out
    for node in nodes:
        if not isinstance(node, dict):
            continue
        name = node.get("name") or ""
        cur = name if not path else f"{path}.{name}"
        if int(node.get("auth") or 0) == 1:
            out[cur] = 1
        out.update(flatten(node.get("children") or [], cur))
    return out


def auth_key(merchant_id: int, role_id: int) -> str:
    return f"{PROJECT}:admin:role:auth:{merchant_id}:{role_id}"


def main() -> int:
    cfg = load_config()
    db_cfg = cfg["db"]
    redis_cfg = cfg["redis"]

    host, port = db_cfg["host"].rsplit(":", 1)
    conn = pymysql.connect(
        host=host,
        port=int(port),
        user=db_cfg["user"],
        password=db_cfg["password"],
        database=db_cfg["database"],
        charset="utf8mb4",
        cursorclass=pymysql.cursors.DictCursor,
    )

    redis_host, redis_port = redis_cfg["host"].rsplit(":", 1)
    r = RedisCluster(
        host=redis_host,
        port=int(redis_port),
        password=redis_cfg.get("password") or None,
        decode_responses=True,
        socket_connect_timeout=5,
    )

    try:
        with conn.cursor() as cur:
            cur.execute(
                "SELECT id, merchant_id, role_name, role_data FROM x_admin_role"
            )
            rows = cur.fetchall()

        ok, skip = 0, 0
        for row in rows:
            role_id = int(row["id"])
            merchant_id = int(row["merchant_id"])
            raw = row["role_data"] or "[]"
            try:
                tree = json.loads(raw) if isinstance(raw, str) else raw
            except json.JSONDecodeError as e:
                print(f"skip role={role_id} invalid json: {e}", file=sys.stderr)
                skip += 1
                continue
            if not isinstance(tree, list):
                print(f"skip role={role_id} role_data not list", file=sys.stderr)
                skip += 1
                continue

            flat = flatten(tree)
            key = auth_key(merchant_id, role_id)
            # 先删再写，避免旧权限字段残留。
            r.delete(key)
            if flat:
                r.hset(key, mapping={k: str(v) for k, v in flat.items()})
            print(
                f"synced merchant={merchant_id} role={role_id} "
                f"name={row['role_name']!r} fields={len(flat)}"
            )
            ok += 1

        print(f"done ok={ok} skip={skip}")
        return 0 if skip == 0 else 1
    finally:
        conn.close()
        r.close()


if __name__ == "__main__":
    raise SystemExit(main())
