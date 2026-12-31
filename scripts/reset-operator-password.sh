#!/usr/bin/env bash
# Set a new operator console password in Postgres (e.g. after DB restore from pg_dump).
set -euo pipefail

ROOT="${SHIELD_INSTALL_ROOT:-/opt/shield}"
LOGIN="${OPERATOR_LOGIN_NAME:-admin}"
NEW_PASS=""

usage() {
  cat <<'EOF'
用法（主控已安装、Postgres 在跑）:

  sudo SHIELD_INSTALL_ROOT=/opt/shield OPERATOR_LOGIN_NAME=admin \
    ./scripts/reset-operator-password.sh '你的新密码8到72位'

或交互输入（不回显）:

  sudo ./scripts/reset-operator-password.sh

说明:
  - 控制台登录用 **login_name**（运营登录名），不是邮箱。
  - 从备份恢复库后，库内 password_hash 与 deploy/.env 里 OPERATOR_PASSWORD 可能不一致，须用本脚本或文档手工步骤。
  - 不会修改 deploy/.env；需要时可自行改 OPERATOR_PASSWORD 作记录。
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --root)
      ROOT="$2"
      shift 2
      ;;
    --login)
      LOGIN="$2"
      shift 2
      ;;
    --help|-h)
      usage
      exit 0
      ;;
    *)
      if [[ -z "$NEW_PASS" ]]; then
        NEW_PASS="$1"
        shift
      else
        echo "未知参数: $1" >&2
        usage >&2
        exit 1
      fi
      ;;
  esac
done

if [[ "$(id -u)" -ne 0 ]]; then
  echo "请用 root 运行（例如 sudo $0）。" >&2
  exit 1
fi

if [[ ! -f "$ROOT/deploy/.env" || ! -f "$ROOT/deploy/compose.yaml" ]]; then
  echo "不是控制面安装目录: $ROOT" >&2
  exit 1
fi

if [[ -z "$NEW_PASS" ]]; then
  read -r -s -p "新运营密码 (8-72 字节): " NEW_PASS
  echo
  read -r -s -p "再次输入: " NEW_PASS2
  echo
  if [[ "$NEW_PASS" != "$NEW_PASS2" ]]; then
    echo "两次输入不一致。" >&2
    exit 1
  fi
fi

pw_len="${#NEW_PASS}"
if [[ "$pw_len" -lt 8 || "$pw_len" -gt 72 ]]; then
  echo "密码长度须为 8–72（当前 ${pw_len}）。" >&2
  exit 1
fi

compose=(docker compose -f "$ROOT/deploy/compose.yaml" --env-file "$ROOT/deploy/.env")

if ! "${compose[@]}" ps --status running postgres -q 2>/dev/null | grep -q .; then
  echo "Postgres 未在运行。" >&2
  exit 1
fi

hash_password() {
  local plain="$1"
  if command -v go >/dev/null 2>&1 && [[ -d "$ROOT/control/cmd/hashpassword" ]]; then
    (cd "$ROOT/control" && go run ./cmd/hashpassword "$plain")
    return
  fi
  docker run --rm -v "$ROOT/control:/src" -w /src golang:1.26.12-alpine \
    go run -mod=mod ./cmd/hashpassword "$plain"
}

HASH="$(hash_password "$NEW_PASS")"
if [[ -z "$HASH" ]]; then
  echo "生成 password_hash 失败。" >&2
  exit 1
fi

escaped="${HASH//\'/\'\'}"
updated="$("${compose[@]}" exec -T postgres psql -U shield -d shield -v ON_ERROR_STOP=1 -tAc \
  "UPDATE users SET password_hash = '${escaped}' WHERE login_name = '${LOGIN//\'/\'\'}' AND role = 'operator' RETURNING login_name;" 2>&1)" || {
  echo "UPDATE 失败: $updated" >&2
  exit 1
}

if [[ -z "${updated//[[:space:]]/}" ]]; then
  echo "未找到 login_name=${LOGIN} 且 role=operator 的用户；先查询:" >&2
  "${compose[@]}" exec -T postgres psql -U shield -d shield -c \
    "SELECT login_name, email, role FROM users WHERE role = 'operator';"
  exit 1
fi

echo "==> 已重置运营密码: login_name=${LOGIN}"
echo "    请用控制台「登录名」+ 新密码登录（不是邮箱）。"
if "${compose[@]}" ps --status running control -q 2>/dev/null | grep -q .; then
  echo "    若 /v1 曾 502，请执行: ${ROOT}/scripts/compose-reload-proxy-control.sh"
fi