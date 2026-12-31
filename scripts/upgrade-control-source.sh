#!/usr/bin/env bash
# 从 GitHub 公开 tar.gz 覆盖控制面源码（curl 安装的主控，无 git）。
# 保留 deploy/.env、deploy/certs；可选保留 deploy/sdk。然后强制重建控制台并 install.sh。
set -euo pipefail

ROOT="${SHIELD_INSTALL_ROOT:-/opt/shield}"
REF="${SHIELD_REF:-main}"
ARCHIVE_URL="${SHIELD_ARCHIVE:-}"
RUN_INSTALL=1
NO_DOWN=0

usage() {
  cat <<'EOF'
用法（在已用 curl install.sh 装好的主控上升级源码，不用 Git）:

  curl -fsSL https://github.com/freejbgo/SDK/raw/main/scripts/upgrade-control-source.sh -o upgrade-control-source.sh
  chmod +x upgrade-control-source.sh
  sudo ./upgrade-control-source.sh

  可在任意目录执行；默认 SHIELD_INSTALL_ROOT=/opt/shield（不必 cd 到该目录）。

说明:
  - 下载 GitHub main（或 SHIELD_REF）源码包，覆盖 INSTALL_DIR 下的 console、control、scripts、sdk-release、sdk-core、demo、install.sh 等。
  - 不覆盖 deploy/.env、deploy/certs；默认不覆盖 deploy/sdk（本脚本从不删 sdk）。
  - 升级前自动 pg_dump 备份到 /root/shield-backup-*/shield-pre-upgrade.sql；**不执行**整栈 docker compose down（避免旧版未挂卷的 Postgres 容器被删后数据丢失）。
  - 删除 console/dist 与 node_modules，并以 SHIELD_REBUILD_CONSOLE=1 执行 install.sh；若升级后库内无客户/实例且备份存在，会自动尝试恢复。

环境变量:
  SHIELD_INSTALL_ROOT   安装目录，默认 /opt/shield（与 deploy/.env 里 SHIELD_INSTALL_ROOT 一致即可）
  SHIELD_REF            分支名，默认 main
  SHIELD_ARCHIVE        覆盖 tar.gz 地址
  SHIELD_UPGRADE_RUN_INSTALL=0  只覆盖源码，不执行 install.sh（不跑自动恢复；需自行 install 或手动导 SQL）

选项:
  --root PATH           同 SHIELD_INSTALL_ROOT
  --ref NAME            同 SHIELD_REF
  --no-install          只覆盖源码，不跑 install.sh
  --no-down             默认已不整栈 down；加此选项仅少打一行说明日志
  --help                本说明
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --root)
      ROOT="$2"
      shift 2
      ;;
    --ref)
      REF="$2"
      shift 2
      ;;
    --no-install)
      RUN_INSTALL=0
      shift
      ;;
    --no-down)
      NO_DOWN=1
      shift
      ;;
    --help|-h)
      usage
      exit 0
      ;;
    *)
      echo "未知参数: $1" >&2
      usage >&2
      exit 1
      ;;
  esac
done

if [[ "$(id -u)" -ne 0 ]]; then
  echo "请用 root 运行（例如 sudo $0）。" >&2
  exit 1
fi

if [[ ! -f "$ROOT/deploy/compose.yaml" || ! -f "$ROOT/install.sh" ]]; then
  echo "不是控制面安装目录: $ROOT" >&2
  exit 1
fi

if [[ -z "$ARCHIVE_URL" ]]; then
  ARCHIVE_URL="https://github.com/freejbgo/SDK/archive/refs/heads/${REF}.tar.gz"
fi

stamp="$(date +%Y%m%d%H%M%S)"
backup="/root/shield-backup-${stamp}"
mkdir -p "$backup"
cp -a "$ROOT/deploy/.env" "$backup/"
cp -a "$ROOT/deploy/certs" "$backup/"
echo "==> 已备份 deploy/.env 与 deploy/certs 到 ${backup}"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

echo "==> 下载 ${ARCHIVE_URL}"
curl -fsSL --connect-timeout 30 --max-time "${SHIELD_CURL_MAX_TIME:-900}" -o "$tmp/src.tar.gz" "$ARCHIVE_URL"
tar -xzf "$tmp/src.tar.gz" -C "$tmp"

src=""
for cand in "$tmp"/*/; do
  cand="${cand%/}"
  if [[ -f "$cand/install.sh" && -f "$cand/deploy/compose.yaml" ]]; then
    src="$cand"
    break
  fi
done
if [[ -z "$src" ]]; then
  echo "源码包结构不对（缺少 install.sh）。" >&2
  exit 1
fi

pg_backup_script=""
if [[ -x "$ROOT/scripts/upgrade-backup-postgres.sh" ]]; then
  pg_backup_script="$ROOT/scripts/upgrade-backup-postgres.sh"
elif [[ -x "$src/scripts/upgrade-backup-postgres.sh" ]]; then
  pg_backup_script="$src/scripts/upgrade-backup-postgres.sh"
fi
if [[ -n "$pg_backup_script" ]]; then
  "$pg_backup_script" "$ROOT" "${backup}/shield-pre-upgrade.sql"
else
  echo "警告: 未找到 upgrade-backup-postgres.sh，本次无法自动备份数据库。" >&2
fi

# 旧版 compose 未给 Postgres 挂卷时，整栈 down 会删掉容器内数据库。升级只覆盖文件并由 install.sh up --build。
if [[ "$NO_DOWN" -eq 0 ]]; then
  echo "==> 不执行 docker compose down（保留正在运行的数据库容器）"
fi

echo "==> 覆盖源码（保留 deploy/.env、deploy/certs、deploy/sdk）"
cp -a "$src/install.sh" "$ROOT/"
cp -a "$src/console" "$src/control" "$src/scripts" "$src/docs" "$ROOT/"
# pack-sdk / PC 重链依赖 demo 引擎目录与 sdk-release 客户文档模板（升级须同步，不能只更新 scripts）
for extra in sdk-release sdk-core demo; do
  if [[ -d "$src/$extra" ]]; then
    rm -rf "${ROOT:?}/$extra"
    cp -a "$src/$extra" "$ROOT/"
  fi
done
if [[ -d "$src/proof" ]]; then
  cp -a "$src/proof" "$ROOT/"
fi
for item in "$src/deploy"/*; do
  base="$(basename "$item")"
  case "$base" in
    .env | certs | sdk) continue ;;
  esac
  cp -a "$item" "$ROOT/deploy/"
done

rm -rf "${ROOT:?}/console/dist" "${ROOT:?}/console/node_modules"
echo "==> 已删除旧 console/dist"

if ! grep -q "noreply{'@'}" "$ROOT/console/src/locales/zh-Hans.json" 2>/dev/null; then
  echo "警告: console 语言包不像最新 main（未找到 noreply{'@'}）；请确认 REF/网络下载是否正确。" >&2
fi

if [[ "$RUN_INSTALL" -eq 1 ]]; then
  echo "==> SHIELD_REBUILD_CONSOLE=1 ./install.sh"
  export SHIELD_REBUILD_CONSOLE=1
  export SHIELD_REF="$REF"
  # install.sh 会在元数据为 main/dev 等占位时自动拉 GitHub Release 全量 zip + shield-sdk.json
  if [[ -f "$ROOT/deploy/sdk/shield-sdk.zip" && "${SHIELD_SDK_SKIP_FETCH:-}" != "1" ]]; then
    export SHIELD_SDK_SKIP_FETCH=1
    if [[ -x "$ROOT/scripts/shield-sdk-metadata-stale.sh" ]] && "$ROOT/scripts/shield-sdk-metadata-stale.sh" "$ROOT"; then
      unset SHIELD_SDK_SKIP_FETCH
      echo "==> SDK 将自动从 GitHub Release 更新（无需手动配置标签）"
    fi
  fi
  install_rc=0
  (cd "$ROOT" && ./install.sh) || install_rc=$?
  if command -v docker >/dev/null 2>&1 && docker compose -f "$ROOT/deploy/compose.yaml" --env-file "$ROOT/deploy/.env" ps --status running proxy -q 2>/dev/null | grep -q .; then
    if [[ "$install_rc" -eq 0 ]]; then
      echo "==> 重载 nginx（新 conf/dist；勿 parallel restart proxy+control）"
      if ! docker compose -f "$ROOT/deploy/compose.yaml" --env-file "$ROOT/deploy/.env" exec -T proxy nginx -s reload; then
        echo "==> nginx reload 失败，改按序重建 proxy+control"
        "$ROOT/scripts/compose-reload-proxy-control.sh" "$ROOT"
      fi
      if [[ -x "$ROOT/scripts/verify-console-root-http.sh" ]] && ! "$ROOT/scripts/verify-console-root-http.sh" "$ROOT"; then
        echo "==> 控制台 / 未返回 200，按序重建 proxy+control"
        "$ROOT/scripts/compose-reload-proxy-control.sh" "$ROOT"
        "$ROOT/scripts/verify-console-root-http.sh" "$ROOT" || echo "警告: GET / 仍非 200，见 docs/install-upgrade-pitfalls.md（403 / 静态页）。" >&2
      fi
    else
      echo "==> install 未成功，按序重建 proxy+control"
      "$ROOT/scripts/compose-reload-proxy-control.sh" "$ROOT"
    fi
  fi
  if [[ "$install_rc" -ne 0 ]]; then
    exit "$install_rc"
  fi
  if [[ -x "$ROOT/scripts/upgrade-restore-postgres-if-empty.sh" && -s "${backup}/shield-pre-upgrade.sql" ]]; then
    "$ROOT/scripts/upgrade-restore-postgres-if-empty.sh" "$ROOT" "${backup}/shield-pre-upgrade.sql" \
      || echo "警告: 自动恢复未成功，见 docs/operator-guide.md 手工 DROP DATABASE 后导入备份 SQL。" >&2
  fi
  if [[ -f "$ROOT/deploy/sdk/shield-sdk.json" ]]; then
    sdk_ver="$(sed -n 's/.*"version"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$ROOT/deploy/sdk/shield-sdk.json" | head -n 1)"
    case "${sdk_ver,,}" in
      '' | main | master | dev | head) ;;
      *) echo "==> 客户下载 SDK 版本（shield-sdk.json）: ${sdk_ver}" ;;
    esac
  fi
  js="$(grep -Eo 'index-[^"]+\.js' "$ROOT/console/dist/index.html" 2>/dev/null | head -n 1 || true)"
  echo "==> 本机 dist 入口: ${js:-（未找到）}"
  echo "    自检: curl -sI http://127.0.0.1/ | head -1  （期望 HTTP/1.1 200）"
  echo "         curl -sk https://127.0.0.1/ | grep -o 'index-[^\"]*\\.js'"
else
  echo "==> 已跳过 install.sh（可用 SHIELD_REBUILD_CONSOLE=1 ${ROOT}/install.sh 完成构建与启动）"
fi