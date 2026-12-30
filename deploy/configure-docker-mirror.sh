# shellcheck shell=bash
# Docker Hub 镜像加速（install.sh 在拉 node/golang 等镜像前调用）。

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

shield_docker_write_mirrors_json() {
  local daemon_json="$1"
  shift
  local -a urls=("$@")
  local py u

  if [[ -f "$daemon_json" ]] && [[ -s "$daemon_json" ]]; then
    if command -v python3 >/dev/null 2>&1; then
      py=python3
    elif command -v python >/dev/null 2>&1; then
      py=python
    else
      echo "已有 ${daemon_json}，合并 registry-mirrors 需要 python 或 python3。" >&2
      return 1
    fi
    "$py" - "$daemon_json" "${urls[@]}" <<'PY'
import json, os, sys
path = sys.argv[1]
mirrors = [u for u in sys.argv[2:] if u]
data = {}
if os.path.isfile(path) and os.path.getsize(path) > 0:
    with open(path, "r") as f:
        data = json.load(f)
data["registry-mirrors"] = mirrors
with open(path, "w") as f:
    json.dump(data, f, indent=2, sort_keys=True)
    f.write("\n")
PY
    return 0
  fi

  {
    printf '{\n  "registry-mirrors": [\n'
    local i=0
    for u in "${urls[@]}"; do
      [[ "$i" -gt 0 ]] && printf ',\n'
      printf '    "%s"' "$u"
      i=$((i + 1))
    done
    printf '\n  ]\n}\n'
  } >"$daemon_json"
}

# 写入 /etc/docker/daemon.json 的 registry-mirrors；需 root。
shield_apply_docker_registry_mirrors() {
  local daemon_json=/etc/docker/daemon.json
  local -a urls=()
  local url restarted=0

  [[ "$(id -u)" -eq 0 ]] || return 0

  while IFS= read -r url; do
    [[ -n "$url" ]] && urls+=("$url")
  done < <(shield_docker_mirror_urls)

  if [[ ${#urls[@]} -eq 0 ]]; then
    return 0
  fi

  if [[ -f "$daemon_json" ]] && grep -q '"registry-mirrors"' "$daemon_json" 2>/dev/null \
    && [[ "${SHIELD_DOCKER_REGISTRY_MIRROR_FORCE:-}" != "1" ]]; then
    echo "==> 已有 Docker registry-mirrors（设 SHIELD_DOCKER_REGISTRY_MIRROR_FORCE=1 可覆盖）"
    return 0
  fi

  echo "==> 配置 Docker registry-mirrors（${#urls[@]} 个，拉 node/golang/postgres 等镜像）"
  mkdir -p /etc/docker
  shield_docker_write_mirrors_json "$daemon_json" "${urls[@]}" || return 1

  if command -v systemctl >/dev/null 2>&1 && systemctl is-active docker >/dev/null 2>&1; then
    systemctl restart docker || return 1
    restarted=1
  fi
  if [[ "$restarted" -eq 1 ]]; then
    local attempt=0
    while [[ "$attempt" -lt 15 ]]; do
      attempt=$((attempt + 1))
      if docker info >/dev/null 2>&1; then
        return 0
      fi
      sleep 2
    done
    echo "Docker 重启后未就绪。" >&2
    return 1
  fi
  return 0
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

shield_docker_pull() {
  local image="$1"
  if docker pull "$image" 2>/dev/null; then
    return 0
  fi
  echo "    拉取 ${image} 失败，配置 registry-mirrors 后重试…" >&2
  shield_apply_docker_registry_mirrors || true
  docker pull "$image"
}