# shellcheck shell=bash
# Docker Hub 镜像加速与拉取重试（install.sh 在拉镜像前调用）。

shield_docker_mirror_cn_enabled() {
  case "${SHIELD_DOCKER_MIRROR_CN:-1}" in
    0 | false | FALSE | no | NO | off | OFF) return 1 ;;
    *) return 0 ;;
  esac
}

shield_docker_default_cn_mirrors() {
  printf '%s\n' \
    'https://docker.m.daocloud.io' \
    'https://mirror.ccs.tencentyun.com' \
    'https://hub-mirror.c.163.com'
}

shield_docker_default_cn_npm_registry() {
  printf '%s' 'https://registry.npmmirror.com'
}

shield_docker_max_concurrent_downloads() {
  printf '%s' "${SHIELD_DOCKER_MAX_CONCURRENT_DOWNLOADS:-3}"
}

shield_docker_max_download_attempts() {
  printf '%s' "${SHIELD_DOCKER_MAX_DOWNLOAD_ATTEMPTS:-5}"
}

shield_docker_pull_retries() {
  printf '%s' "${SHIELD_DOCKER_PULL_RETRIES:-5}"
}

shield_docker_pull_retry_sleep() {
  printf '%s' "${SHIELD_DOCKER_PULL_RETRY_SLEEP:-15}"
}

# Prints one mirror URL per line (from SHIELD_DOCKER_REGISTRY_MIRRORS or CN defaults).
shield_docker_mirror_urls() {
  local raw part
  if [[ -n "${SHIELD_DOCKER_REGISTRY_MIRRORS:-}" ]]; then
    raw="${SHIELD_DOCKER_REGISTRY_MIRRORS}"
    raw="${raw//,/ }"
    for part in $raw; do
      part="${part//[$'\t\r\n']/}"
      [[ -n "$part" ]] && printf '%s\n' "$part"
    done
    return 0
  fi
  if shield_docker_mirror_cn_enabled; then
    shield_docker_default_cn_mirrors
  fi
}

shield_docker_write_daemon_json() {
  local daemon_json="$1"
  shift
  local -a urls=("$@")
  local py mcd mda

  mcd="$(shield_docker_max_concurrent_downloads)"
  mda="$(shield_docker_max_download_attempts)"

  if [[ -f "$daemon_json" ]] && [[ -s "$daemon_json" ]]; then
    if command -v python3 >/dev/null 2>&1; then
      py=python3
    elif command -v python >/dev/null 2>&1; then
      py=python
    else
      echo "已有 ${daemon_json}，合并配置需要 python 或 python3。" >&2
      return 1
    fi
    export SHIELD_DOCKER_MAX_CONCURRENT_DOWNLOADS="$mcd"
    export SHIELD_DOCKER_MAX_DOWNLOAD_ATTEMPTS="$mda"
    "$py" - "$daemon_json" "${urls[@]}" <<'PY'
import json, os, sys
path = sys.argv[1]
mirrors = [u for u in sys.argv[2:] if u]
data = {}
if os.path.isfile(path) and os.path.getsize(path) > 0:
    with open(path, "r") as f:
        data = json.load(f)
if mirrors:
    data["registry-mirrors"] = mirrors
mcd = int(os.environ.get("SHIELD_DOCKER_MAX_CONCURRENT_DOWNLOADS", "3") or "3")
mda = int(os.environ.get("SHIELD_DOCKER_MAX_DOWNLOAD_ATTEMPTS", "5") or "5")
if mcd > 0:
    data["max-concurrent-downloads"] = mcd
if mda > 0:
    data["max-download-attempts"] = mda
with open(path, "w") as f:
    json.dump(data, f, indent=2, sort_keys=True)
    f.write("\n")
PY
    return 0
  fi

  {
    local i=0 u
    printf '{\n'
    if [[ ${#urls[@]} -gt 0 ]]; then
      printf '  "registry-mirrors": ['
      for u in "${urls[@]}"; do
        [[ "$i" -gt 0 ]] && printf ', '
        printf '"%s"' "$u"
        i=$((i + 1))
      done
      printf '],\n'
    fi
    if [[ "$mcd" -gt 0 ]]; then
      printf '  "max-concurrent-downloads": %s' "$mcd"
      if [[ "$mda" -gt 0 ]]; then
        printf ',\n'
      else
        printf '\n'
      fi
    fi
    if [[ "$mda" -gt 0 ]]; then
      printf '  "max-download-attempts": %s\n' "$mda"
    fi
    printf '}\n'
  } >"$daemon_json"
}

shield_docker_restart_if_running() {
  local attempt=0
  if ! command -v systemctl >/dev/null 2>&1 || ! systemctl is-active docker >/dev/null 2>&1; then
    return 0
  fi
  systemctl restart docker || return 1
  while [[ "$attempt" -lt 15 ]]; do
    attempt=$((attempt + 1))
    if docker info >/dev/null 2>&1; then
      return 0
    fi
    sleep 2
  done
  echo "Docker 重启后未就绪。" >&2
  return 1
}

# 写入 registry-mirrors 与拉取限速/重试相关 daemon 项；需 root。
shield_apply_docker_registry_mirrors() {
  local daemon_json=/etc/docker/daemon.json
  local -a urls=()
  local has_mirrors=0 has_tune=0

  [[ "$(id -u)" -eq 0 ]] || return 0

  while IFS= read -r url; do
    [[ -n "$url" ]] && urls+=("$url")
  done < <(shield_docker_mirror_urls)

  if [[ -f "$daemon_json" ]]; then
    grep -q '"registry-mirrors"' "$daemon_json" 2>/dev/null && has_mirrors=1
    grep -q '"max-concurrent-downloads"' "$daemon_json" 2>/dev/null && has_tune=1
  fi
  if [[ "${SHIELD_DOCKER_REGISTRY_MIRROR_FORCE:-}" != "1" ]] \
    && [[ "$has_mirrors" -eq 1 && "$has_tune" -eq 1 ]]; then
    echo "==> 已有 Docker registry-mirrors / 拉取限速配置（设 SHIELD_DOCKER_REGISTRY_MIRROR_FORCE=1 可覆盖）"
    return 0
  fi

  if [[ ${#urls[@]} -gt 0 ]]; then
    echo "==> 配置 Docker registry-mirrors（${#urls[@]} 个）与拉取并发/重试（防长时间拉取断线）"
  else
    echo "==> 配置 Docker 拉取并发/重试（max-concurrent-downloads=$(shield_docker_max_concurrent_downloads)）"
  fi
  mkdir -p /etc/docker
  shield_docker_write_daemon_json "$daemon_json" "${urls[@]}" || return 1
  shield_docker_restart_if_running
}

shield_npm_registry_for_build() {
  if [[ -n "${SHIELD_NPM_REGISTRY:-}" ]]; then
    printf '%s' "${SHIELD_NPM_REGISTRY}"
    return 0
  fi
  if shield_docker_mirror_cn_enabled; then
    shield_docker_default_cn_npm_registry
    return 0
  fi
  return 1
}

# 构建控制台容器内 npm 超时/重试/并发（-e 传给 docker run）。
shield_npm_docker_env_flags() {
  local reg timeout_ms retries maxsock
  reg="$(shield_npm_registry_for_build 2>/dev/null || true)"
  timeout_ms="${SHIELD_NPM_FETCH_TIMEOUT_MS:-600000}"
  retries="${SHIELD_NPM_FETCH_RETRIES:-5}"
  maxsock="${SHIELD_NPM_MAXSOCKETS:-2}"
  [[ -n "$reg" ]] && printf '%s\n' "-e" "npm_config_registry=${reg}"
  printf '%s\n' "-e" "npm_config_fetch_timeout=${timeout_ms}"
  printf '%s\n' "-e" "npm_config_fetch_retries=${retries}"
  printf '%s\n' "-e" "npm_config_maxsockets=${maxsock}"
}

shield_docker_pull() {
  local image="$1"
  local tries sleep_sec attempt mirrored=0
  tries="$(shield_docker_pull_retries)"
  sleep_sec="$(shield_docker_pull_retry_sleep)"

  for ((attempt = 1; attempt <= tries; attempt++)); do
    if docker pull "$image"; then
      return 0
    fi
    echo "    拉取 ${image} 失败（${attempt}/${tries}）" >&2
    if [[ "$mirrored" -eq 0 ]]; then
      echo "    尝试配置 registry-mirrors 并降低并发下载…" >&2
      shield_apply_docker_registry_mirrors || true
      mirrored=1
    fi
    if [[ "$attempt" -lt "$tries" ]]; then
      echo "    ${sleep_sec}s 后重试（大镜像可稍慢，避免频繁断线重连）…" >&2
      sleep "$sleep_sec"
    fi
  done
  echo "拉取 ${image} 在 ${tries} 次尝试后仍失败。" >&2
  return 1
}

shield_prefetch_compose_images() {
  local img
  for img in postgres:16 redis:7 nginx:1.27; do
    echo "==> 预拉 compose 镜像 ${img}"
    shield_docker_pull "$img"
  done
}

# 大文件 curl：分段重试 + 单次 max-time，减轻慢速/断线。
shield_curl_fetch_large() {
  local url="$1" dest="$2"
  local tries sleep_sec attempt max_time
  tries="${SHIELD_CURL_RETRIES:-5}"
  sleep_sec="${SHIELD_CURL_RETRY_SLEEP:-15}"
  max_time="${SHIELD_CURL_MAX_TIME:-1800}"
  for ((attempt = 1; attempt <= tries; attempt++)); do
    if curl -fsSL --connect-timeout 30 --max-time "$max_time" -o "$dest" "$url"; then
      return 0
    fi
    echo "curl 下载失败（${attempt}/${tries}）: ${url}" >&2
    if [[ "$attempt" -lt "$tries" ]]; then
      sleep "$sleep_sec"
    fi
  done
  return 1
}