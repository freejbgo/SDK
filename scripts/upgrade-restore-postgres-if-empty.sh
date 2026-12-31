#!/usr/bin/env bash
# Restore pre-upgrade dump when the DB looks freshly empty (instances/nodes gone).
set -euo pipefail

ROOT="${1:-}"
SQL="${2:-}"

if [[ -z "$ROOT" || ! -s "$SQL" ]]; then
  exit 0
fi
if [[ ! -f "$ROOT/deploy/.env" || ! -f "$ROOT/deploy/compose.yaml" ]]; then
  exit 0
fi

compose=(docker compose -f "$ROOT/deploy/compose.yaml" --env-file "$ROOT/deploy/.env")

if ! "${compose[@]}" ps --status running postgres -q 2>/dev/null | grep -q .; then
  exit 0
fi

psql_shield() {
  "${compose[@]}" exec -T postgres psql -U shield -d shield -tAc "$1" 2>/dev/null | tr -d '[:space:]' || true
}

instances="$(psql_shield "SELECT COUNT(*) FROM instances")"
nodes="$(psql_shield "SELECT COUNT(*) FROM access_nodes")"
customer_users="$(psql_shield "SELECT COUNT(*) FROM users WHERE role='customer'")"
operator_users="$(psql_shield "SELECT COUNT(*) FROM users WHERE role='operator'")"

if [[ -n "$instances" && "$instances" != "0" ]]; then
  exit 0
fi
if [[ -n "$nodes" && "$nodes" != "0" ]]; then
  exit 0
fi
if [[ -n "$customer_users" && "$customer_users" != "0" ]]; then
  exit 0
fi
# 新装主控仅有运营账号、尚无客户/实例/节点时，不要 DROP 库（否则每次升级都会误恢复）。
if [[ -n "$operator_users" && "$operator_users" != "0" ]]; then
  exit 0
fi

echo "==> 检测到库内无客户/实例/节点，正在从升级前备份恢复（将 DROP 并重建 shield 库）…"

if ! "${compose[@]}" exec -T postgres psql -U shield -d postgres -v ON_ERROR_STOP=1 <<'EOSQL'
SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = 'shield' AND pid <> pg_backend_pid();
DROP DATABASE IF EXISTS shield;
CREATE DATABASE shield OWNER shield;
EOSQL
then
  echo "警告: 无法重建 shield 数据库，请手工恢复 ${SQL}。" >&2
  exit 1
fi

restore_out="$(mktemp)"
trap 'rm -f "$restore_out"' EXIT

if "${compose[@]}" exec -T postgres psql -U shield -d shield -v ON_ERROR_STOP=1 <"$SQL" >"$restore_out" 2>&1; then
  instances_after="$(psql_shield "SELECT COUNT(*) FROM instances")"
  nodes_after="$(psql_shield "SELECT COUNT(*) FROM access_nodes")"
  if [[ "$instances_after" == "0" && "$nodes_after" == "0" ]]; then
    echo "警告: 恢复执行完毕但实例与节点仍为 0，备份可能为空或损坏；见 ${SQL} 与 ${restore_out}" >&2
    exit 1
  fi
  echo "==> 已从备份恢复数据库（instances=${instances_after:-?}, nodes=${nodes_after:-?}）"
  "${compose[@]}" restart control 2>/dev/null || true
else
  echo "警告: 自动恢复失败（psql ON_ERROR_STOP）；请手工 DROP DATABASE 后导入 ${SQL}。" >&2
  tail -n 30 "$restore_out" >&2 || true
  exit 1
fi