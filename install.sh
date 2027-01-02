#!/usr/bin/env bash
# 一条命令安装控制面（Postgres、Redis、control、nginx 控制台）。
# 等价于运维指南里的手工步骤：deploy/.env、试用证书、控制台构建、compose up。
# 不安装 node-agent（节点在独立主机，向本控面注册）。
set -euo pipefail

WITH_PROOF=0
SELF_TEST=0

shield_load_docker_mirror_helpers() {
  local root="$1"
  if [[ -f "$root/deploy/configure-docker-mirror.sh" ]]; then
    # shellcheck disable=SC1091
    source "$root/deploy/configure-docker-mirror.sh"
  fi
}

# 首次 bootstrap 下载源码包时尚未 source configure-docker-mirror.sh；
# CentOS 7 等老 curl 不支持 --retry-all-errors，用手动重试循环。
shield_bootstrap_curl_fetch() {
  local url="$1" dest="$2"
  local tries sleep_sec attempt max_time
  tries="${SHIELD_CURL_RETRIES:-5}"
  sleep_sec="${SHIELD_CURL_RETRY_SLEEP:-15}"
  max_time="${SHIELD_CURL_MAX_TIME:-900}"
  for ((attempt = 1; attempt <= tries; attempt++)); do
    if curl -fsSL --connect-timeout 30 --max-time "$max_time" -o "$dest" "$url"; then
      return 0
    fi
    echo "下载失败（${attempt}/${tries}），${sleep_sec}s 后重试…" >&2
    if [[ "$attempt" -lt "$tries" ]]; then
      sleep "$sleep_sec"
    fi
  done
  return 1
}

usage() {
  cat <<'EOF'
用法（仓库设为 Public 之后，不用安装或登录 Git）:

  curl -fsSL https://github.com/freejbgo/SDK/raw/main/install.sh -o install.sh && chmod +x install.sh && ./install.sh

脚本会自己下载源码包并安装控制面。成功后打印面板地址和运营账号。
节点不在这条命令里装。创建节点后，主控页面会给出那一台机器的安装命令。

支持的系统:
  Ubuntu 22.04、24.04、26.04
  Debian 11、12、13
  CentOS 7.9、CentOS Stream 9、10
  RHEL 8/9/10、Rocky Linux 8/9/10、AlmaLinux 8/9/10
CentOS 7.9 在 /etc/os-release 里的版本号是 7。更早的 CentOS 7 和 CentOS 8 不能用。
CentOS 7.9 不走 Docker 官方安装脚本：那个脚本会安装仓库里没有的 docker-model-plugin。
这里改为安装该仓库还提供的最后一版，并打开 extras 软件源。
官方镜像列表 mirrorlist.centos.org 已经无法解析时，仍指向它的 CentOS 软件源会改到
vault.centos.org。已经在用其他镜像的不动。

选项:
  --with-proof    同时启动实验室证明网（proof/compose.yaml）
  --self-test     不启动服务，只检查口令文件和试用证书
  --help          显示本说明

环境变量（可选）:
  OPERATOR_EMAIL        首次写入 deploy/.env 的运营联系邮箱，默认 admin@example.com
  OPERATOR_LOGIN_NAME   运营控制台登录名，默认 admin（3–32，字母数字下划线）
  OPERATOR_PASSWORD     首次写入的运营密码，8–72 字符；省略则随机生成
  POSTGRES_PASSWORD     首次写入的数据库密码；省略则随机生成
  SHIELD_REBUILD_CONSOLE=1
                        即使已有 console/dist 也重新构建（会先删除旧 dist，构建后打印 index-*.js）
  已用 curl 安装的主控升级源码（不用 Git）:
                        scripts/upgrade-control-source.sh 或见 docs/operator-guide.md「升级已有主控」
  SHIELD_CERT_IPS       额外写入试用证书的 IPv4，逗号分隔。脚本还会写入本机地址；
                        本机若是内网，再向三个来源查询出口公网地址，至少两个一致才写入。
                        已有证书不会改；要重签先删掉 deploy/certs/proxy.crt 和 proxy.key。
                        无效地址会指出是哪一个、哪一段不对，并停止签发。
  INSTALL_DIR           下载后的安装目录，默认 /opt/shield
  SHIELD_REF            下载的分支，默认 main
  SHIELD_ARCHIVE        覆盖源码包地址（默认 GitHub 公开 tar.gz）
  SHIELD_SDK_PREFETCH_URL  预编译全平台 shield-sdk.zip 直链（CI / 内网 Release）
  SHIELD_SDK_RELEASE_TAG   GitHub Release 标签，如 v1.0.0
  SHIELD_SDK_SKIP_FETCH=1  使用 deploy/sdk/shield-sdk.zip（须为 CI 全量包）
  SHIELD_SDK_SKIP_VERIFY=1  跳过 verify-sdk-zip-contents（仅调试）
  SHIELD_SDK_SKIP_REPACK_PC=1  不按主控地址重链 Win/Linux DLL（默认会重链 SessionURL）
  SHIELD_CONSOLE_PUBLIC_URL  控制台登录公网 URL（如 https://panel.example.com）；默认据此推导 PC SessionURL 为 https://api.example.com/v1/session
  SHIELD_PANEL_PUBLIC_URL    直接指定 PC SessionURL 的根（不含 /v1/session）；设了则优先于 api 子域推导
  SHIELD_SDK_USE_API_SUBDOMAIN  为 0 时不从 SHIELD_CONSOLE_PUBLIC_URL 推导 api 子域（默认 1）
  域名变更后可在主控 SSH: cd /opt/shield && export SHIELD_CONSOLE_PUBLIC_URL=https://控制台域名 && sudo -E bash ./scripts/repack-sdk-pc-sessionurl.sh
                        或在运营设置「一键重打包 SDK」（覆盖 deploy/sdk/shield-sdk.zip，不经 GitHub）
  SHIELD_DOCKER_MIRROR_CN    默认 1：写入国内常用 Docker registry-mirrors（海外装主控设 0）
  SHIELD_DOCKER_REGISTRY_MIRRORS  覆盖镜像列表，逗号或空格分隔 URL（设后优先于 SHIELD_DOCKER_MIRROR_CN）
  SHIELD_DOCKER_REGISTRY_MIRROR_FORCE=1  已有 daemon.json 时也覆盖 registry-mirrors
  SHIELD_NPM_REGISTRY        构建控制台时 npm 源（默认在 SHIELD_DOCKER_MIRROR_CN=1 时用 npmmirror）
  SHIELD_DOCKER_PULL_RETRIES / SHIELD_DOCKER_PULL_RETRY_SLEEP  docker pull 次数与间隔（默认 5 / 15s）
  SHIELD_DOCKER_MAX_CONCURRENT_DOWNLOADS  daemon 并发层下载数（默认 3，减轻被限速）
  SHIELD_DOCKER_MAX_DOWNLOAD_ATTEMPTS   daemon 每层下载重试（默认 5）
  SHIELD_NPM_FETCH_TIMEOUT_MS / SHIELD_NPM_FETCH_RETRIES / SHIELD_NPM_MAXSOCKETS  构建控制台 npm
  SHIELD_CURL_RETRIES / SHIELD_CURL_RETRY_SLEEP / SHIELD_CURL_MAX_TIME  下源码包与 SDK zip

已有 deploy/.env 和 deploy/certs 时不会覆盖口令和证书。
安装时会配置 /etc/docker/daemon.json 的 registry-mirrors 与拉取并发/重试，并对 docker pull、curl、npm 做重试。
试用证书不受系统根信任。正式给节点和玩家用时，换成受信任的
deploy/certs/proxy.crt 与 proxy.key，再执行一次本脚本。
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --help|-h)
      usage
      exit 0
      ;;
    --with-proof)
      WITH_PROOF=1
      shift
      ;;
    --self-test)
      SELF_TEST=1
      shift
      ;;
    *)
      echo "未知参数: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

if [[ "${SHIELD_WITH_PROOF:-}" == "1" ]]; then
  WITH_PROOF=1
fi

script_path() {
  local src="${BASH_SOURCE[0]}"
  if [[ "$src" == /dev/fd/* || "$src" == "bash" || "$src" == "-" || ! -e "$src" ]]; then
    printf ''
    return
  fi
  readlink -f "$src"
}

resolve_root() {
  local path dir
  path="$(script_path)"
  if [[ -z "$path" ]]; then
    printf ''
    return
  fi
  dir="$(cd "$(dirname "$path")" && pwd)"
  if [[ -f "$dir/deploy/compose.yaml" && -f "$dir/deploy/gencerts.sh" ]]; then
    printf '%s' "$dir"
  fi
}

os_value() {
  local key="$1" line
  line="$(grep -E "^${key}=" /etc/os-release | head -n 1 || true)"
  line="${line#"${key}="}"
  line="${line#\"}"
  line="${line%\"}"
  printf '%s' "$line"
}

supported_os_text() {
  printf '%s' "Ubuntu 22.04/24.04/26.04、Debian 11/12/13、CentOS 7.9、CentOS Stream 9/10、RHEL/Rocky/AlmaLinux 8、9 和 10"
}

os_supported() {
  local id="$1" ver="$2"
  case "$id" in
    ubuntu)
      case "$ver" in
        22.04|24.04|26.04) return 0 ;;
      esac
      ;;
    debian)
      case "$ver" in
        11|12|13) return 0 ;;
      esac
      ;;
    centos)
      case "$ver" in
        7|7.*|9|9.*|10|10.*) return 0 ;;
      esac
      ;;
    rhel|rocky|almalinux)
      case "$ver" in
        8|8.*|9|9.*|10|10.*) return 0 ;;
      esac
      ;;
  esac
  return 1
}

# CentOS 7.9 still reports VERSION_ID=7. Distinguish it from earlier 7.x.
centos_79_release() {
  # Match 7.9 as its own version, not 7.90 or 17.9.
  [[ "$1" =~ (^|[^0-9])7\.9([^0-9]|$) ]]
}

centos_79_host() {
  local ver rel=""
  [[ "$(os_value ID)" == "centos" ]] || return 1
  ver="$(os_value VERSION_ID)"
  [[ "$ver" == "7" || "$ver" == 7.* ]] || return 1
  if [[ -r /etc/centos-release ]]; then
    rel="$(< /etc/centos-release)"
  elif [[ -r /etc/redhat-release ]]; then
    rel="$(< /etc/redhat-release)"
  fi
  centos_79_release "$rel"
}

# get.docker.com installs docker-model-plugin on every RPM host. The CentOS 7
# repository never published that package, so the convenience script fails there.
centos79_docker_packages() {
  printf '%s\n' docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
}

# mirrorlist.centos.org no longer resolves. Only repos that still point at it
# are switched to vault; a custom mirror is left alone.
centos7_repo_uses_dead_mirror() {
  grep -q '^mirrorlist=.*mirrorlist\.centos\.org' "$1"
}

rewrite_centos7_repo_file() {
  local file="$1"
  centos7_repo_uses_dead_mirror "$file" || return 1
  sed -i \
    -e 's/^mirrorlist=/#mirrorlist=/' \
    -e 's|^#baseurl=http://mirror.centos.org|baseurl=http://vault.centos.org|' \
    "$file"
}

# CentOS 7.9 may have dnf as well as yum. Rewrite dead mirrors before either runs.
prepare_centos7_repos() {
  [[ "$(os_value ID)" == "centos" ]] || return 0
  centos_79_host || return 0
  point_centos7_repos_at_vault
}

point_centos7_repos_at_vault() {
  local file announced=0
  for file in /etc/yum.repos.d/CentOS-*.repo; do
    [[ -f "$file" ]] || continue
    if rewrite_centos7_repo_file "$file"; then
      if [[ "$announced" -eq 0 ]]; then
        echo "==> CentOS 7 官方镜像列表已经无法解析，改用 vault.centos.org"
        announced=1
      fi
    fi
  done
}

check_centos7_repo_rewrite() {
  local repo custom
  repo="$(mktemp)"
  cat >"$repo" <<'EOF'
[base]
mirrorlist=http://mirrorlist.centos.org/?release=$releasever&arch=$basearch&repo=os
#baseurl=http://mirror.centos.org/centos/$releasever/os/$basearch/
gpgcheck=1
EOF
  if ! rewrite_centos7_repo_file "$repo"; then
    echo "self-test: dead CentOS mirror should be rewritten" >&2
    exit 1
  fi
  if ! grep -q '^#mirrorlist=' "$repo" \
    || ! grep -F -q "baseurl=http://vault.centos.org/centos/\$releasever/os/\$basearch/" "$repo"; then
    echo "self-test: vault baseurl missing" >&2
    exit 1
  fi
  if rewrite_centos7_repo_file "$repo"; then
    echo "self-test: rewritten repo should not change again" >&2
    exit 1
  fi
  custom="$(mktemp)"
  printf '%s\n' "baseurl=https://mirrors.aliyun.com/centos/\$releasever/os/\$basearch/" >"$custom"
  if rewrite_centos7_repo_file "$custom"; then
    echo "self-test: custom CentOS mirror should stay" >&2
    exit 1
  fi
  rm -f "$repo" "$custom"
}

require_supported_os() {
  local id ver rel=""
  if [[ ! -f /etc/os-release ]]; then
    echo "无法识别 Linux 发行版。支持 $(supported_os_text)。" >&2
    exit 1
  fi
  id="$(os_value ID)"
  ver="$(os_value VERSION_ID)"
  if os_supported "$id" "$ver"; then
    if [[ "$id" == "centos" && ( "$ver" == "7" || "$ver" == 7.* ) ]]; then
      if [[ -r /etc/centos-release ]]; then
        rel="$(< /etc/centos-release)"
      elif [[ -r /etc/redhat-release ]]; then
        rel="$(< /etc/redhat-release)"
      fi
      if ! centos_79_release "$rel"; then
        echo "CentOS 7 只接受 7.9。当前是: ${rel:-未知}" >&2
        exit 1
      fi
    fi
    return 0
  fi
  echo "当前系统 ${id:-unknown} ${ver:-} 不在支持范围内。" >&2
  echo "可以安装：$(supported_os_text)。" >&2
  exit 1
}

archive_url() {
  local ref
  if [[ -n "${SHIELD_ARCHIVE:-}" ]]; then
    printf '%s' "$SHIELD_ARCHIVE"
    return
  fi
  ref="${SHIELD_REF:-main}"
  printf '%s' "https://github.com/freejbgo/SDK/archive/refs/heads/${ref}.tar.gz"
}

rand_secret() {
  openssl rand -hex 16
}

validate_email() {
  local email="$1"
  if [[ ${#email} -lt 3 || ${#email} -gt 254 ]]; then
    return 1
  fi
  [[ "$email" =~ ^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+$ ]]
}

validate_login_name() {
  local name="$1"
  if [[ ${#name} -lt 3 || ${#name} -gt 32 ]]; then
    return 1
  fi
  [[ "$name" =~ ^[a-z0-9_]+$ ]]
}

validate_password() {
  local pw="$1"
  if [[ ${#pw} -lt 8 || ${#pw} -gt 72 ]]; then
    echo "密码长度须为 8–72（当前 ${#pw}）。" >&2
    return 1
  fi
  if [[ "$pw" == change-me* ]]; then
    echo "请更换示例密码 change-me* 。" >&2
    return 1
  fi
  # Unquoted deploy/.env values; keep the alphabet free of quotes, spaces, and comment markers.
  if [[ ! "$pw" =~ ^[A-Za-z0-9._@%+-]+$ ]]; then
    echo "密码仅允许字母、数字和 . _ @ % + - 。省略该环境变量则自动生成。" >&2
    return 1
  fi
}

env_get() {
  local key="$1" file="$2" line
  line="$(grep -E "^${key}=" "$file" | tail -n 1 || true)"
  printf '%s' "${line#"${key}="}"
}

detect_ipv4() {
  local ip=""
  if command -v ip >/dev/null 2>&1; then
    ip="$(ip -4 route get 1.1.1.1 2>/dev/null | awk '{
      for (i = 1; i <= NF; i++) if ($i == "src") { print $(i + 1); exit }
    }' || true)"
  fi
  if [[ -z "$ip" ]] && command -v hostname >/dev/null 2>&1; then
    ip="$(hostname -I 2>/dev/null | awk '{ print $1 }' || true)"
  fi
  if valid_ipv4 "$ip"; then
    printf '%s' "$ip"
  fi
}

# Prints why ip cannot be written into a certificate. Empty output means it can.
ipv4_reject_reason() {
  local ip="$1" rest o n=0
  if [[ "$ip" =~ [^0-9.] ]]; then
    printf '%s' "含有数字和点以外的字符"
    return 0
  fi
  rest="$ip"
  while [[ -n "$rest" ]]; do
    if [[ "$rest" == *.* ]]; then
      o="${rest%%.*}"
      rest="${rest#*.}"
    else
      o="$rest"
      rest=""
    fi
    n=$((n + 1))
    if [[ -z "$o" ]]; then
      printf '%s' "第 ${n} 段是空的"
      return 0
    fi
    if [[ "$o" =~ ^0[0-9]+$ ]]; then
      printf '%s' "第 ${n} 段是 ${o}，不能有前导 0"
      return 0
    fi
    if [[ ! "$o" =~ ^[0-9]+$ ]]; then
      printf '%s' "第 ${n} 段「${o}」不是数字"
      return 0
    fi
    if [[ ${#o} -gt 3 || "$o" -gt 255 ]]; then
      printf '%s' "第 ${n} 段是 ${o}，超过 255"
      return 0
    fi
  done
  if [[ "$n" -ne 4 ]]; then
    printf '%s' "有 ${n} 段，IPv4 须是四段"
    return 0
  fi
}

valid_ipv4() {
  [[ -z "$(ipv4_reject_reason "$1")" ]]
}

# Routable on the public internet. Private, link-local, CGNAT, and documentation
# ranges are not, so a cloud host that only has an internal address still needs
# an egress lookup.
is_public_ipv4() {
  local ip="$1" a b c
  valid_ipv4 "$ip" || return 1
  IFS=. read -r a b c _ <<<"$ip"
  if ((10#$a == 0 || 10#$a == 10 || 10#$a == 127 || 10#$a >= 224)); then
    return 1
  fi
  if ((10#$a == 169 && 10#$b == 254)); then
    return 1
  fi
  if ((10#$a == 172 && 10#$b >= 16 && 10#$b <= 31)); then
    return 1
  fi
  if ((10#$a == 192 && 10#$b == 168)); then
    return 1
  fi
  if ((10#$a == 100 && 10#$b >= 64 && 10#$b <= 127)); then
    return 1
  fi
  if ((10#$a == 192 && 10#$b == 0 && 10#$c == 2)); then
    return 1
  fi
  if ((10#$a == 198 && 10#$b == 51 && 10#$c == 100)); then
    return 1
  fi
  if ((10#$a == 203 && 10#$b == 0 && 10#$c == 113)); then
    return 1
  fi
  return 0
}

# stdin: one address per line. Accept an address only when at least two
# answers name it. One reply, or three different replies, is not enough.
pick_egress_vote() {
  local tally winner="" count=0
  tally="$(grep -E '^([0-9]{1,3}\.){3}[0-9]{1,3}$' | sort | uniq -c | sort -nr || true)"
  [[ -n "$tally" ]] || return 1
  winner="$(printf '%s\n' "$tally" | awk 'NR==1 { print $2 }')"
  count="$(printf '%s\n' "$tally" | awk 'NR==1 { print $1 }')"
  if [[ "$count" -lt 2 ]]; then
    return 1
  fi
  if ! is_public_ipv4 "$winner"; then
    return 1
  fi
  printf '%s' "$winner"
}

query_egress_ipv4() {
  local url ip votes=""
  for url in \
    https://checkip.amazonaws.com \
    https://api.ipify.org \
    https://ifconfig.me/ip
  do
    ip="$(curl -4 -fsS --max-time 8 "$url" 2>/dev/null | tr -d '[:space:]' || true)"
    if is_public_ipv4 "$ip"; then
      votes="${votes}${ip}"$'\n'
    fi
  done
  [[ -n "$votes" ]] || return 1
  printf '%s\n' "$votes" | pick_egress_vote
}

resolve_panel_ips() {
  PANEL_LOCAL_IPV4="$(detect_ipv4 || true)"
  PANEL_PUBLIC_IPV4=""
  if is_public_ipv4 "$PANEL_LOCAL_IPV4"; then
    PANEL_PUBLIC_IPV4="$PANEL_LOCAL_IPV4"
    return 0
  fi
  if PANEL_PUBLIC_IPV4="$(query_egress_ipv4)"; then
    echo "==> 本机地址 ${PANEL_LOCAL_IPV4:-无} 不是公网，出口公网地址是 ${PANEL_PUBLIC_IPV4}"
    return 0
  fi
  echo "==> 没有查到一致的出口公网地址。试用证书只写入本机能看到的地址。" >&2
  echo "    面板要从公网打开时，设置 SHIELD_CERT_IPS 后重新签发。" >&2
}

join_cert_ips() {
  local raw item seen="" out=""
  raw="${PANEL_LOCAL_IPV4:-},${PANEL_PUBLIC_IPV4:-},${SHIELD_CERT_IPS:-}"
  local IFS=','
  for item in $raw; do
    item="${item//[[:space:]]/}"
    [[ -n "$item" && "$item" != "127.0.0.1" ]] || continue
    valid_ipv4 "$item" || continue
    case ",${seen}," in
      *,"$item",*) continue ;;
    esac
    seen="${seen},${item}"
    if [[ -n "$out" ]]; then
      out="${out},${item}"
    else
      out="$item"
    fi
  done
  printf '%s' "$out"
}

# Stop before OpenSSL when a requested address cannot be a certificate SAN.
validate_extra_cert_ips() {
  local raw item reason bad=0
  raw="${SHIELD_CERT_IPS:-}"
  [[ -n "$raw" ]] || return 0
  local IFS=','
  for item in $raw; do
    item="${item//[[:space:]]/}"
    [[ -n "$item" ]] || continue
    reason="$(ipv4_reject_reason "$item")"
    if [[ -n "$reason" ]]; then
      echo "SHIELD_CERT_IPS 里的「${item}」不能写入试用证书：${reason}。" >&2
      bad=1
    fi
  done
  [[ "$bad" -eq 0 ]]
}

need_linux() {
  if [[ "$(uname -s)" != "Linux" ]]; then
    echo "install.sh 只支持 Linux。" >&2
    exit 1
  fi
}

maybe_sudo() {
  local path
  if [[ "$(id -u)" -eq 0 ]]; then
    return
  fi
  if command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
    local root="$1"
    if [[ -w "$root/deploy" ]]; then
      return
    fi
  fi
  path="$(script_path)"
  if [[ -z "$path" ]]; then
    echo "请用 root 运行此脚本。" >&2
    exit 1
  fi
  if ! command -v sudo >/dev/null 2>&1; then
    echo "请用 root 运行：bash install.sh" >&2
    exit 1
  fi
  echo "==> 需要 root 安装或写入部署文件，改用 sudo 继续"
  # sudo 的 secure_path 会丢掉当前 PATH，节点已安装的 node/npm 会找不到。
  reexec "$path" sudo -E env "PATH=${PATH}" bash
}

install_base_packages() {
  local missing=0 cmd
  for cmd in curl openssl tar gzip; do
    if ! command -v "$cmd" >/dev/null 2>&1; then
      missing=1
    fi
  done
  if [[ "$missing" -eq 0 ]]; then
    return
  fi
  if [[ "$(id -u)" -ne 0 ]]; then
    echo "缺少 curl、openssl、tar 或 gzip。请用 root 运行以便自动安装。" >&2
    exit 1
  fi
  echo "==> 安装 curl、openssl、tar、gzip"
  # dnf is checked before yum. A CentOS 7 image that has both would otherwise
  # skip the vault rewrite and still use the dead mirror list.
  prepare_centos7_repos
  if command -v apt-get >/dev/null 2>&1; then
    apt-get update -y
    apt-get install -y ca-certificates curl openssl tar gzip
  elif command -v dnf >/dev/null 2>&1; then
    dnf install -y ca-certificates curl openssl tar gzip
  elif command -v yum >/dev/null 2>&1; then
    yum install -y ca-certificates curl openssl tar gzip
  else
    echo "无法识别包管理器。请先安装 curl、openssl、tar、gzip。" >&2
    exit 1
  fi
}

start_docker_daemon() {
  if docker info >/dev/null 2>&1; then
    if [[ "$(id -u)" -eq 0 ]] && command -v systemctl >/dev/null 2>&1 && [[ -d /run/systemd/system ]]; then
      systemctl enable docker >/dev/null 2>&1 || true
    fi
    return
  fi
  if [[ "$(id -u)" -ne 0 ]]; then
    echo "Docker 守护进程未运行，且当前用户无权启动。请用 sudo bash install.sh。" >&2
    exit 1
  fi
  if command -v systemctl >/dev/null 2>&1 && [[ -d /run/systemd/system ]]; then
    systemctl enable --now docker
  elif command -v service >/dev/null 2>&1; then
    service docker start
  elif command -v dockerd >/dev/null 2>&1; then
    mkdir -p /var/log
    nohup dockerd >/var/log/shield-dockerd.log 2>&1 &
  fi
  local attempt=0
  while [[ "$attempt" -lt 15 ]]; do
    attempt=$((attempt + 1))
    if docker info >/dev/null 2>&1; then
      return
    fi
    sleep 2
  done
  echo "Docker 守护进程未能启动。" >&2
  exit 1
}

install_docker() {
  if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
    start_docker_daemon
    if declare -F shield_apply_docker_registry_mirrors >/dev/null 2>&1; then
      shield_apply_docker_registry_mirrors || true
      start_docker_daemon
    fi
    return
  fi
  if [[ "$(id -u)" -ne 0 ]]; then
    echo "未检测到 Docker Compose v2。请用 sudo bash install.sh。" >&2
    exit 1
  fi
  echo "==> 安装 Docker"
  if centos_79_host; then
    echo "==> CentOS 7.9 已停止维护。官方安装脚本会要 docker-model-plugin，仓库里没有，改为安装还提供的最后一版。"
    point_centos7_repos_at_vault
    yum -y install yum-utils
    rm -f /etc/yum.repos.d/docker-ce.repo /etc/yum.repos.d/docker-ce-staging.repo
    yum-config-manager --add-repo https://download.docker.com/linux/centos/docker-ce.repo
    # docker-ce needs container-selinux from the CentOS extras repo.
    yum-config-manager --enable extras || true
    # shellcheck disable=SC2046
    yum -y install $(centos79_docker_packages)
  else
    curl -fsSL https://get.docker.com -o /tmp/shield-get-docker.sh
    sh /tmp/shield-get-docker.sh
    rm -f /tmp/shield-get-docker.sh
  fi
  if ! docker compose version >/dev/null 2>&1; then
    if command -v apt-get >/dev/null 2>&1; then
      apt-get install -y docker-compose-v2 || apt-get install -y docker-compose-plugin
    fi
  fi
  if ! command -v docker >/dev/null 2>&1 || ! docker compose version >/dev/null 2>&1; then
    echo "Docker 或 docker compose 插件安装失败。" >&2
    exit 1
  fi
  start_docker_daemon
  if declare -F shield_apply_docker_registry_mirrors >/dev/null 2>&1; then
    shield_apply_docker_registry_mirrors || true
    start_docker_daemon
  fi
}

# Returns 0 when a legacy bridge rule was inserted. The caller restarts control
# so it can reach postgres. The same script is installed as a docker ExecStartPost
# so a reboot does not drop the rule.
repair_docker_bridge_forward() {
  local root="$1" out
  if [[ "$(id -u)" -ne 0 ]]; then
    return 1
  fi
  if [[ ! -f "$root/deploy/repair-docker-forward.sh" ]]; then
    return 1
  fi
  out="$(bash "$root/deploy/repair-docker-forward.sh" --once || true)"
  if [[ "$out" == *changed* ]]; then
    echo "==> 已放行 Docker 网桥互访（iptables-legacy 原先丢弃）"
    return 0
  fi
  return 1
}

install_docker_forward_hook() {
  local root="$1"
  if [[ "$(id -u)" -ne 0 ]]; then
    return 0
  fi
  if ! command -v systemctl >/dev/null 2>&1 || [[ ! -d /run/systemd/system ]]; then
    return 0
  fi
  if ! systemctl cat docker.service >/dev/null 2>&1; then
    return 0
  fi
  mkdir -p /usr/local/sbin /etc/systemd/system/docker.service.d
  cp "$root/deploy/repair-docker-forward.sh" /usr/local/sbin/shield-repair-docker-forward
  chmod 755 /usr/local/sbin/shield-repair-docker-forward
  cat >/etc/systemd/system/docker.service.d/shield-forward.conf <<'EOF'
[Service]
ExecStartPost=/usr/local/sbin/shield-repair-docker-forward
EOF
  systemctl daemon-reload || true
}

install_control_boot_unit() {
  local root="$1" unit_in unit_out
  if [[ "$(id -u)" -ne 0 ]]; then
    return 0
  fi
  if ! command -v systemctl >/dev/null 2>&1 || [[ ! -d /run/systemd/system ]]; then
    return 0
  fi
  unit_in="$root/deploy/shield-control.service.in"
  if [[ ! -f "$unit_in" || ! -f "$root/scripts/boot-control-stack.sh" ]]; then
    return 0
  fi
  chmod +x "$root/scripts/boot-control-stack.sh" "$root/scripts/compose-reload-proxy-control.sh" || true
  unit_out=/etc/systemd/system/shield-control.service
  sed "s|__SHIELD_ROOT__|${root}|g" "$unit_in" >"$unit_out"
  systemctl daemon-reload || true
  if ! systemctl enable shield-control.service >/dev/null 2>&1; then
    echo "警告: 未能 enable shield-control.service。重启后若 /v1 502，请执行 $root/scripts/compose-reload-proxy-control.sh" >&2
    return 0
  fi
  echo "==> 已设置开机启动 shield-control.service（Docker 起来后按序拉起 proxy+control）"
}

open_panel_firewall() {
  if [[ "$(id -u)" -ne 0 ]]; then
    return
  fi
  if command -v ufw >/dev/null 2>&1 && ufw status 2>/dev/null | grep -q 'Status: active'; then
    ufw allow 80/tcp || true
    ufw allow 443/tcp || true
  fi
  if command -v firewall-cmd >/dev/null 2>&1 && firewall-cmd --state >/dev/null 2>&1; then
    firewall-cmd --permanent --add-service=http || true
    firewall-cmd --permanent --add-service=https || true
    firewall-cmd --reload || true
  fi
}

ensure_compose_install_root_env() {
  local root="$1" env_file line
  env_file="$root/deploy/.env"
  [[ -f "$env_file" ]] || return 0
  if grep -q '^SHIELD_INSTALL_ROOT=' "$env_file" 2>/dev/null; then
    return 0
  fi
  line="SHIELD_INSTALL_ROOT=$root"
  printf '%s\n' "$line" >>"$env_file"
}

write_env() {
  local root="$1" env_file email pg op tmp old_umask
  env_file="$root/deploy/.env"
  FRESH_ENV=0
  if [[ -f "$env_file" ]]; then
    email="$(env_get OPERATOR_EMAIL "$env_file")"
    op="$(env_get OPERATOR_PASSWORD "$env_file")"
    pg="$(env_get POSTGRES_PASSWORD "$env_file")"
    if [[ -z "$email" || -z "$op" || -z "$pg" ]]; then
      echo "deploy/.env 缺少 POSTGRES_PASSWORD、OPERATOR_EMAIL 或 OPERATOR_PASSWORD。" >&2
      return 1
    fi
    PANEL_EMAIL="$email"
    return
  fi

  login_name="${OPERATOR_LOGIN_NAME:-admin}"
  login_name="${login_name,,}"
  login_name="$(printf '%s' "$login_name" | tr -d '[:space:]')"
  if ! validate_login_name "$login_name"; then
    echo "OPERATOR_LOGIN_NAME 无效: ${OPERATOR_LOGIN_NAME:-}" >&2
    return 1
  fi
  email="${OPERATOR_EMAIL:-admin@example.com}"
  email="${email,,}"
  email="$(printf '%s' "$email" | tr -d '[:space:]')"
  if ! validate_email "$email"; then
    echo "OPERATOR_EMAIL 无效: ${OPERATOR_EMAIL:-}" >&2
    return 1
  fi
  if [[ -n "${OPERATOR_PASSWORD:-}" ]]; then
    op="$OPERATOR_PASSWORD"
  else
    op="$(rand_secret)"
  fi
  validate_password "$op" || return 1
  if [[ -n "${POSTGRES_PASSWORD:-}" ]]; then
    pg="$POSTGRES_PASSWORD"
    validate_password "$pg" || return 1
  else
    pg="$(rand_secret)"
  fi

  old_umask="$(umask)"
  umask 077
  tmp="$(mktemp "$root/deploy/.env.XXXXXX")"
  {
    printf 'POSTGRES_PASSWORD=%s\n' "$pg"
    printf 'OPERATOR_EMAIL=%s\n' "$email"
    printf 'OPERATOR_LOGIN_NAME=%s\n' "$login_name"
    printf 'OPERATOR_PASSWORD=%s\n' "$op"
  } >"$tmp"
  mv "$tmp" "$env_file"
  chmod 600 "$env_file"
  umask "$old_umask"
  FRESH_ENV=1
  PANEL_EMAIL="$email"
}

ensure_certs() {
  local root="$1" ips
  if [[ -s "$root/deploy/certs/proxy.crt" && -s "$root/deploy/certs/proxy.key" ]]; then
    if ! validate_extra_cert_ips; then
      echo "已有试用证书，本次没有重新签发。要换地址，先删掉 ${root}/deploy/certs/proxy.crt 和 proxy.key。" >&2
    fi
    return 0
  fi
  validate_extra_cert_ips
  ips="$(join_cert_ips)"
  echo "==> 签发试用证书"
  if [[ -n "$ips" ]]; then
    SHIELD_CERT_IPS="$ips" "$root/deploy/gencerts.sh"
  else
    "$root/deploy/gencerts.sh"
  fi
  chmod 600 "$root/deploy/certs/proxy.key"
  chmod 644 "$root/deploy/certs/proxy.crt"
}

host_node_ok() {
  local major
  command -v node >/dev/null 2>&1 || return 1
  command -v npm >/dev/null 2>&1 || return 1
  major="$(node -p 'process.versions.node.split(".")[0]')"
  [[ "$major" =~ ^[0-9]+$ && "$major" -ge 20 ]]
}

sdk_session_url_for_pack() {
  local root="${SHIELD_INSTALL_ROOT:-}"
  if [[ -z "$root" ]]; then
    root="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
  fi
  if [[ -f "$root/scripts/sdk-session-url.sh" ]]; then
    # shellcheck disable=SC1091
    source "$root/scripts/sdk-session-url.sh"
  fi
  if [[ -n "${SHIELD_SDK_SESSION_URL:-}" ]]; then
    printf '%s' "$SHIELD_SDK_SESSION_URL"
    return 0
  fi
  if [[ -n "${SHIELD_CONSOLE_PUBLIC_URL:-}" && "${SHIELD_SDK_USE_API_SUBDOMAIN:-1}" != "0" ]]; then
    if sdk_session_url_from_console_public_url "$SHIELD_CONSOLE_PUBLIC_URL"; then
      return 0
    fi
  fi
  if [[ -n "${SHIELD_PANEL_PUBLIC_URL:-}" ]]; then
    local base="${SHIELD_PANEL_PUBLIC_URL%/}"
    printf '%s/v1/session' "$base"
    return 0
  fi
  if [[ -n "${PANEL_PUBLIC_IPV4:-}" ]]; then
    printf 'https://%s/v1/session' "$PANEL_PUBLIC_IPV4"
    return 0
  fi
  if [[ -n "${PANEL_LOCAL_IPV4:-}" ]]; then
    printf 'https://%s/v1/session' "$PANEL_LOCAL_IPV4"
    return 0
  fi
  return 1
}

require_pack_sdk_source_trees() {
  local root="$1"
  if [[ -d "$root/sdk-release/linux-x64" && -f "$root/sdk-release/linux-x64/README.txt" \
    && -d "$root/sdk-core" && -d "$root/demo" ]]; then
    return 0
  fi
  echo "源码树不完整（缺 sdk-release / sdk-core / demo），无法做 PC 重链与 SDK 校验。" >&2
  echo "  请运行 upgrade-control-source.sh 覆盖源码（不要只重跑 install.sh）；见 docs/install-upgrade-pitfalls.md" >&2
  return 1
}

repack_sdk_pc_libs() {
  local root="$1" zip_path="$2" session_url
  if [[ "${SHIELD_SDK_SKIP_REPACK_PC:-}" = "1" ]]; then
    return 0
  fi
  require_pack_sdk_source_trees "$root" || return 1
  session_url=""
  if ! session_url="$(sdk_session_url_for_pack)"; then
    echo "    未推断 SessionURL，跳过 PC 库重链（可设 SHIELD_SDK_SESSION_URL）" >&2
    return 0
  fi
  export SHIELD_SDK_SESSION_URL="$session_url"
  export SHIELD_SDK_MERGE_ZIP="$zip_path"
  export SHIELD_SDK_SKIP_MOBILE=1
  echo "==> 将 SessionURL 写入 Win/Linux 库：$session_url"
  if command -v docker >/dev/null 2>&1; then
    local go_image=golang:1.26.12-alpine
    if declare -F shield_docker_pull >/dev/null 2>&1; then
      shield_docker_pull "$go_image"
    else
      docker pull "$go_image"
    fi
    docker run --rm -v "$root:/src" -w /src \
      -e "SHIELD_SDK_SESSION_URL=${SHIELD_SDK_SESSION_URL}" \
      -e "SHIELD_SDK_MERGE_ZIP=/src/deploy/sdk/shield-sdk.zip" \
      -e "SHIELD_SDK_SKIP_MOBILE=1" \
      "$go_image" sh -ce '
        apk add --no-cache zip unzip build-base mingw-w64-gcc
        chmod +x scripts/pack-sdk.sh scripts/build-sdk-release-binaries.sh scripts/stage-sdk-engine-bindings.sh \
          scripts/overlay-sdk-customer-platform-docs.sh scripts/sanitize-sdk-staging-customer.sh \
          scripts/verify-sdk-zip-contents.sh scripts/verify-sdk-zip-customer-leaks.sh \
          scripts/write-shield-sdk-json.sh
        export GOTOOLCHAIN=go1.26.12 CGO_ENABLED=1
        (cd sdk-core && go mod download)
        ./scripts/pack-sdk.sh
      '
  elif [[ -x "$root/scripts/pack-sdk.sh" ]] && command -v go >/dev/null 2>&1 && command -v gcc >/dev/null 2>&1; then
    (cd "$root" && ./scripts/pack-sdk.sh)
  else
    echo "    需要 Docker 或本机 Go+gcc 才能重链 PC 库" >&2
    return 1
  fi
  meta_tmp="$root/deploy/sdk/shield-sdk.json"
  # pack-sdk.sh already refreshed shield-sdk.json (sha256/size); preserve release version when present.
}

verify_sdk_zip_or_exit() {
  local root="$1" zip_path="$2"
  if [[ "${SHIELD_SDK_SKIP_VERIFY:-}" = "1" ]]; then
    return 0
  fi
  if [[ ! -x "$root/scripts/verify-sdk-zip-contents.sh" ]]; then
    return 0
  fi
  "$root/scripts/verify-sdk-zip-contents.sh" "$zip_path" || {
    echo "SDK 包未通过完整性检查（须为 CI 全平台 Release）" >&2
    exit 1
  }
}

pack_sdk() {
  local root="$1" zip_path meta_tmp
  echo "==> 安装 SDK 分发包（CI 全平台 zip → deploy/sdk，控制台下载同一文件）"
  mkdir -p "$root/deploy/sdk" "$root/deploy/backups"
  chmod 700 "$root/deploy/backups"
  zip_path="$root/deploy/sdk/shield-sdk.zip"

  use_existing_sdk_zip() {
    local meta_tmp="$root/deploy/sdk/shield-sdk.json"
    if [[ ! -s "$zip_path" ]]; then
      return 1
    fi
    echo "==> 使用已有 SDK 包：$zip_path（SHIELD_SDK_SKIP_FETCH=1）"
    if [[ ! -s "$meta_tmp" && -x "$root/scripts/write-shield-sdk-json.sh" ]]; then
      SHIELD_SDK_VERSION="${SHIELD_SDK_VERSION:-${SHIELD_SDK_RELEASE_TAG:-${SHIELD_REF:-dev}}}" \
        "$root/scripts/write-shield-sdk-json.sh" "$zip_path" "$meta_tmp"
    fi
    repack_sdk_pc_libs "$root" "$zip_path" || exit 1
    verify_sdk_zip_or_exit "$root" "$zip_path"
    echo "==> SDK 已就位：$zip_path"
    return 0
  }

  if [[ "${SHIELD_SDK_SKIP_FETCH:-}" = "1" ]] \
    && [[ -x "$root/scripts/shield-sdk-metadata-stale.sh" ]] \
    && "$root/scripts/shield-sdk-metadata-stale.sh" "$root"; then
    echo "==> 已有 SDK zip 但元数据占位、版本过旧或布局不符，自动从 GitHub Release 拉取全量包…"
    SHIELD_SDK_SKIP_FETCH=0
  fi

  if [[ "${SHIELD_SDK_SKIP_FETCH:-}" = "1" ]]; then
    if use_existing_sdk_zip; then
      return 0
    fi
    echo "SHIELD_SDK_SKIP_FETCH=1 但缺少 deploy/sdk/shield-sdk.zip（须为 CI 全量包）" >&2
    exit 1
  fi

  if [[ "${SHIELD_SDK_SKIP_FETCH:-}" != "1" && -x "$root/scripts/fetch-sdk-release-zip.sh" ]]; then
    if "$root/scripts/fetch-sdk-release-zip.sh" "$zip_path"; then
      if [[ -x "$root/scripts/fetch-sdk-release-metadata.sh" ]]; then
        "$root/scripts/fetch-sdk-release-metadata.sh" "$root" "$zip_path" || exit 1
      fi
      repack_sdk_pc_libs "$root" "$zip_path" || exit 1
      verify_sdk_zip_or_exit "$root" "$zip_path"
      echo "==> SDK 已就位：$zip_path"
      return 0
    fi
  fi

  echo "未获取全平台 SDK 包（新发版系统须先有 CI Release 全量 zip）。" >&2
  echo "1) 在 GitHub 启用 Actions，打并推送 v* 标签（如 v1.0.0）触发「SDK unified pack」；" >&2
  echo "   或 Actions 页手动 workflow_dispatch 该工作流，再用产物 / Release。" >&2
  echo "2) 装主控时设 SHIELD_SDK_RELEASE_TAG=v1.0.0，或 SHIELD_SDK_PREFETCH_URL=全量 zip 直链。" >&2
  echo "3) 或将 CI 全量 zip 放入 deploy/sdk/ 后 SHIELD_SDK_SKIP_FETCH=1 重跑 install。" >&2
  echo "步骤见仓库 docs/sdk-release-ops.md。" >&2
  exit 1
}

shield_version_is_git_ref_label() {
  case "${1,,}" in
    '' | main | master | dev | head) return 0 ;;
  esac
  return 1
}

shield_sdk_json_version() {
  local root="${1:-}" sdk_json
  sdk_json="$root/deploy/sdk/shield-sdk.json"
  if [[ ! -f "$sdk_json" ]]; then
    return 1
  fi
  sed -n 's/.*"version"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$sdk_json" | head -n 1
}

shield_console_vite_release() {
  local root="${1:-}" v
  if [[ -n "${SHIELD_CONSOLE_RELEASE:-}" ]]; then
    printf '%s' "$SHIELD_CONSOLE_RELEASE"
    return
  fi
  if [[ -n "${SHIELD_SDK_RELEASE_TAG:-}" ]]; then
    printf '%s' "$SHIELD_SDK_RELEASE_TAG"
    return
  fi
  if [[ -n "$root" ]]; then
    v="$(shield_sdk_json_version "$root" || true)"
    if [[ -n "$v" ]] && ! shield_version_is_git_ref_label "$v"; then
      printf '%s' "$v"
      return
    fi
  fi
  if [[ -n "${SHIELD_REF:-}" ]] && [[ "$SHIELD_REF" =~ ^v[0-9A-Za-z._-]+$ ]]; then
    printf '%s' "$SHIELD_REF"
    return
  fi
  printf ''
}

build_console() {
  local root="$1" js vite_release
  if [[ -f "$root/console/dist/index.html" && "${SHIELD_REBUILD_CONSOLE:-}" != "1" ]]; then
    return
  fi
  if [[ "${SHIELD_REBUILD_CONSOLE:-}" == "1" && -d "$root/console/dist" ]]; then
    echo "==> SHIELD_REBUILD_CONSOLE=1：删除旧 console/dist"
    rm -rf "$root/console/dist"
  fi
  vite_release="$(shield_console_vite_release "$root")"
  export VITE_RELEASE="$vite_release"
  if [[ -n "$vite_release" ]]; then
    echo "==> 构建控制台（页脚版本 VITE_RELEASE=${vite_release}）"
  else
    echo "==> 构建控制台（未设置页脚版本；勾选「页脚显示版本号」前请 export SHIELD_CONSOLE_RELEASE=v* 或配置 deploy/sdk）"
  fi
  if host_node_ok; then
    local npm_reg=""
    if declare -F shield_npm_registry_for_build >/dev/null 2>&1; then
      npm_reg="$(shield_npm_registry_for_build 2>/dev/null || true)"
    fi
    local fetch_ms retries maxsock
    fetch_ms="${SHIELD_NPM_FETCH_TIMEOUT_MS:-600000}"
    retries="${SHIELD_NPM_FETCH_RETRIES:-5}"
    maxsock="${SHIELD_NPM_MAXSOCKETS:-2}"
    if [[ -n "$npm_reg" ]]; then
      (cd "$root/console" \
        && npm_config_registry="$npm_reg" npm_config_fetch_timeout="$fetch_ms" \
        npm_config_fetch_retries="$retries" npm_config_maxsockets="$maxsock" npm ci \
        && npm_config_registry="$npm_reg" VITE_RELEASE="$vite_release" npm run build)
    else
      (cd "$root/console" \
        && npm_config_fetch_timeout="$fetch_ms" npm_config_fetch_retries="$retries" \
        npm_config_maxsockets="$maxsock" npm ci && VITE_RELEASE="$vite_release" npm run build)
    fi
  else
  local npm_env=() image=node:20-bookworm-slim line
  if declare -F shield_docker_pull >/dev/null 2>&1; then
    shield_docker_pull "$image"
  else
    docker pull "$image"
  fi
  if declare -F shield_npm_docker_env_flags >/dev/null 2>&1; then
    while IFS= read -r line; do
      [[ -n "$line" ]] && npm_env+=("$line")
    done < <(shield_npm_docker_env_flags)
  fi
    docker run --rm \
    -e npm_config_cache=/tmp/npm-cache \
    -e "VITE_RELEASE=${vite_release}" \
    "${npm_env[@]}" \
    -v "$root/console:/src" \
    -w /src \
    "$image" \
    sh -c 'npm ci && npm run build'
  fi
  if [[ ! -f "$root/console/dist/index.html" ]]; then
    echo "控制台构建失败：缺少 console/dist/index.html" >&2
    exit 1
  fi
  js="$(grep -Eo 'index-[^"]+\.js' "$root/console/dist/index.html" | head -n 1 || true)"
  if [[ -n "$js" ]]; then
    echo "==> 控制台入口脚本: ${js}"
  fi
}

host_port_taken_by_others() {
  local root="$1" port running
  port="$2"
  if ! bash -c "echo >/dev/tcp/127.0.0.1/${port}" 2>/dev/null; then
    return 1
  fi
  running="$(docker compose -f "$root/deploy/compose.yaml" --env-file "$root/deploy/.env" ps --status running --format '{{.Service}}' 2>/dev/null || true)"
  if printf '%s\n' "$running" | grep -qx proxy; then
    return 1
  fi
  return 0
}

wait_health() {
  local root="$1" body crt attempt=0
  crt="$root/deploy/certs/proxy.crt"
  echo "==> 等待 /healthz"
  while [[ "$attempt" -lt 90 ]]; do
    attempt=$((attempt + 1))
    if body="$(curl -fsS --max-time 5 http://127.0.0.1/healthz 2>/dev/null)" && [[ "$body" == "ok" ]]; then
      return 0
    fi
    if body="$(curl -fsS --cacert "$crt" --max-time 5 https://127.0.0.1/healthz 2>/dev/null)" && [[ "$body" == "ok" ]]; then
      return 0
    fi
    if body="$(curl -fsS --cacert "$crt" --resolve localhost:443:127.0.0.1 --max-time 5 https://localhost/healthz 2>/dev/null)" && [[ "$body" == "ok" ]]; then
      return 0
    fi
    sleep 2
  done
  echo "控制面未在预期时间内就绪。最近日志：" >&2
  docker compose -f "$root/deploy/compose.yaml" --env-file "$root/deploy/.env" logs --tail 80 >&2 || true
  echo "可尝试: $root/scripts/compose-reload-proxy-control.sh $root" >&2
  exit 1
}

# OpenSSL 1.0.2 (CentOS 7) has no `x509 -ext`. -text prints the SAN on both
# 1.0.2 and 3.x. Require a delimiter so 1.2.3.4 does not match 1.2.3.40.
cert_has_ip() {
  local crt="$1" ip="$2" text re
  [[ -s "$crt" ]] || return 1
  text="$(openssl x509 -in "$crt" -noout -text 2>/dev/null || true)"
  re="${ip//./\\.}"
  [[ "$text" =~ IP\ Address:${re}(,|[[:space:]]|$) || "$text" =~ IP:${re}(,|[[:space:]]|$) ]]
}

print_banner() {
  local root="$1" email="$2" fresh="$3" panel_pw crt login_name
  echo
  echo "控制面已安装。"
  echo
  echo "  本机面板: https://127.0.0.1/"
  if is_public_ipv4 "${PANEL_PUBLIC_IPV4:-}"; then
    echo "  公网面板: https://${PANEL_PUBLIC_IPV4}/"
  fi
  if [[ -n "${PANEL_LOCAL_IPV4:-}" && "$PANEL_LOCAL_IPV4" != "127.0.0.1" && "$PANEL_LOCAL_IPV4" != "${PANEL_PUBLIC_IPV4:-}" ]]; then
    echo "  内网面板: https://${PANEL_LOCAL_IPV4}/"
  fi
  login_name="$(env_get OPERATOR_LOGIN_NAME "$root/deploy/.env")"
  echo "  运营登录名: ${login_name:-admin}"
  echo "  运营联系邮箱: ${email}"
  if [[ "$fresh" == "1" ]]; then
    panel_pw="$(env_get OPERATOR_PASSWORD "$root/deploy/.env")"
    echo "  运营密码: ${panel_pw}"
    echo
    echo "请马上记下运营密码。它也写在 ${root}/deploy/.env（权限 600）。"
  else
    echo "  运营密码: 沿用已有 ${root}/deploy/.env，本次未改"
  fi
  crt="$root/deploy/certs/proxy.crt"
  if is_public_ipv4 "${PANEL_PUBLIC_IPV4:-}" && [[ -s "$crt" ]] && ! cert_has_ip "$crt" "$PANEL_PUBLIC_IPV4"; then
    echo
    echo "试用证书里没有公网地址 ${PANEL_PUBLIC_IPV4}。"
    echo "删掉 ${crt} 和 ${root}/deploy/certs/proxy.key 后再执行一次，才会写入。"
  fi
  echo
  echo "源站已发布 80（HTTP，给 CDN 回源）和 443（HTTPS + 试用证书，直连调试）。"
  echo "生产建议：域名解析到 CDN，CDN 对外 HTTPS，回源到本机公网 IP 的 80。"
  echo "面板可用 http://公网 IP（80）或 https://域名|IP（CDN 或 443）。"
  echo "创建节点时，安装命令里的 --control-url 固定为 https://当前主机（默认 443），不会写成 http://。"
  echo "经 CDN 时节点校验 CDN 证书；不经 CDN 时连 443 试用证，由 node.sh 建立信任。"
  echo
  echo "不经 CDN 直连源站时，浏览器会提示试用证书不受信任。"
  echo "节点和玩家机器需要系统信任的证书时，替换"
  echo "  ${root}/deploy/certs/proxy.crt"
  echo "  ${root}/deploy/certs/proxy.key"
  echo "然后重新执行: sudo bash install.sh"
  echo
  echo "数据库密码只在 deploy/.env。"
  echo "节点：在本面板创建节点后，页面上有那台机器的一条安装命令。"
  echo "说明: ${root}/docs/operator-guide.md"
  if [[ "$WITH_PROOF" -eq 1 ]]; then
    echo "实验室证明网已按 --with-proof 启动。"
  fi
}

fetch_or_reuse() {
  local dest url tmp src
  dest="${INSTALL_DIR:-/opt/shield}"
  if [[ "$dest" != /* ]]; then
    dest="${PWD}/${dest}"
  fi
  if [[ -f "$dest/deploy/compose.yaml" && -f "$dest/install.sh" ]]; then
    echo "==> 使用已有目录 ${dest}（不会从 GitHub 拉新源码）" >&2
    echo "    要升级控制台/API：任意目录 curl …/scripts/upgrade-control-source.sh 后 sudo ./upgrade-control-source.sh（不必 cd ${dest}）；见 docs/install-upgrade-pitfalls.md" >&2
    reexec "$dest/install.sh" bash
  fi
  if [[ -e "$dest" ]]; then
    echo "目录 ${dest} 已存在，但不是安装目录。换一个 INSTALL_DIR，或清空该目录。" >&2
    exit 1
  fi
  install_base_packages
  url="$(archive_url)"
  echo "==> 下载源码包"
  tmp="$(mktemp -d)"
  if declare -F shield_curl_fetch_large >/dev/null 2>&1; then
    SHIELD_CURL_MAX_TIME="${SHIELD_CURL_MAX_TIME:-900}" shield_curl_fetch_large "$url" "$tmp/src.tar.gz"
  else
    shield_bootstrap_curl_fetch "$url" "$tmp/src.tar.gz"
  fi
  if [[ ! -s "$tmp/src.tar.gz" ]]; then
    rm -rf "$tmp"
    echo "下载失败：${url}" >&2
    echo "仓库需要是公开的。这条命令不安装、也不登录 Git。" >&2
    exit 1
  fi
  tar -xzf "$tmp/src.tar.gz" -C "$tmp"
  src=""
  for src in "$tmp"/*/; do
    src="${src%/}"
    break
  done
  if [[ -z "$src" || ! -f "$src/install.sh" || ! -f "$src/deploy/compose.yaml" ]]; then
    rm -rf "$tmp"
    echo "安装包不完整。" >&2
    exit 1
  fi
  mkdir -p "$(dirname "$dest")"
  mkdir -p "$dest"
  cp -a "$src"/. "$dest"/
  rm -rf "$tmp"
  reexec "$dest/install.sh" bash
}

check_os_matrix() {
  local id ver ok
  while IFS=' ' read -r id ver ok; do
    [[ -n "$id" ]] || continue
    if os_supported "$id" "$ver"; then
      if [[ "$ok" != "yes" ]]; then
        echo "self-test: ${id} ${ver} should be rejected" >&2
        exit 1
      fi
    elif [[ "$ok" != "no" ]]; then
      echo "self-test: ${id} ${ver} should be accepted" >&2
      exit 1
    fi
  done <<'EOF'
ubuntu 22.04 yes
ubuntu 24.04 yes
ubuntu 26.04 yes
ubuntu 20.04 no
debian 11 yes
debian 12 yes
debian 13 yes
debian 10 no
centos 7 yes
centos 7.9 yes
centos 8 no
centos 9 yes
centos 10 yes
centos 6 no
rhel 7 no
rhel 8.10 yes
rhel 10.0 yes
rocky 10 yes
almalinux 10.1 yes
fedora 42 no
EOF
}

self_test() {
  local origin tmp pw mode san_text bad_env
  export SHIELD_DOCKER_MIRROR_CN=0
  origin="$(resolve_root)"
  if [[ -z "$origin" ]]; then
    echo "self-test: install.sh 不在仓库根目录" >&2
    exit 1
  fi
  tmp="$(mktemp -d)"
  mkdir -p "$tmp/deploy"
  unset OPERATOR_PASSWORD POSTGRES_PASSWORD
  OPERATOR_EMAIL="Admin@Example.com"
  write_env "$tmp"
  if [[ "$PANEL_EMAIL" != "admin@example.com" || "$FRESH_ENV" != "1" ]]; then
    echo "self-test: expected generated operator email" >&2
    exit 1
  fi
  mode="$(stat -c '%a' "$tmp/deploy/.env")"
  if [[ "$mode" != "600" ]]; then
    echo "self-test: .env mode ${mode}" >&2
    exit 1
  fi
  pw="$(env_get OPERATOR_PASSWORD "$tmp/deploy/.env")"
  if [[ ${#pw} -ne 32 ]]; then
    echo "self-test: expected 32-char generated password" >&2
    exit 1
  fi
  write_env "$tmp"
  if [[ "$FRESH_ENV" != "0" || "$(env_get OPERATOR_PASSWORD "$tmp/deploy/.env")" != "$pw" ]]; then
    echo "self-test: existing .env was rewritten" >&2
    exit 1
  fi
  rm -f "$tmp/deploy/.env"
  if OPERATOR_PASSWORD="short" write_env "$tmp"; then
    echo "self-test: short password should fail" >&2
    exit 1
  fi

  cp "$origin/deploy/gencerts.sh" "$tmp/gencerts.sh"
  chmod +x "$tmp/gencerts.sh"
  if SHIELD_CERT_IPS='203.0.113.10;x' "$tmp/gencerts.sh" >"$tmp/bad-san.txt" 2>&1; then
    echo "self-test: bad SAN should fail" >&2
    exit 1
  fi
  if ! grep -F '「203.0.113.10;x」' "$tmp/bad-san.txt" | grep -F '数字和点以外的字符' >/dev/null; then
    echo "self-test: bad SAN reason: $(cat "$tmp/bad-san.txt")" >&2
    exit 1
  fi
  if SHIELD_CERT_IPS='999.1.2.3,08.8.8.8,1.2.3' "$tmp/gencerts.sh" >"$tmp/bad-octet.txt" 2>&1; then
    echo "self-test: bad cert octets should fail" >&2
    exit 1
  fi
  if ! grep -F '「999.1.2.3」不能写入试用证书：第 1 段是 999，超过 255。' "$tmp/bad-octet.txt" >/dev/null \
    || ! grep -F '「08.8.8.8」不能写入试用证书：第 1 段是 08，不能有前导 0。' "$tmp/bad-octet.txt" >/dev/null \
    || ! grep -F '「1.2.3」不能写入试用证书：有 3 段，IPv4 须是四段。' "$tmp/bad-octet.txt" >/dev/null; then
    echo "self-test: cert octet reason: $(cat "$tmp/bad-octet.txt")" >&2
    exit 1
  fi
  if [[ -e "$tmp/certs/proxy.crt" ]]; then
    echo "self-test: invalid IP still wrote a certificate" >&2
    exit 1
  fi
  SHIELD_CERT_IPS='203.0.113.10,127.0.0.1' "$tmp/gencerts.sh" >/dev/null
  san_text="$(openssl x509 -in "$tmp/certs/proxy.crt" -noout -text)"
  if [[ "$san_text" != *"localhost"* || "$san_text" != *"127.0.0.1"* || "$san_text" != *"203.0.113.10"* ]]; then
    echo "self-test: SAN missing: ${san_text}" >&2
    exit 1
  fi
  if ! cert_has_ip "$tmp/certs/proxy.crt" 203.0.113.10 || cert_has_ip "$tmp/certs/proxy.crt" 203.0.113.1; then
    echo "self-test: cert ip match" >&2
    exit 1
  fi
  if printf '%s\n' "$(centos79_docker_packages)" | grep -qx docker-model-plugin \
    || ! printf '%s\n' "$(centos79_docker_packages)" | grep -qx docker-compose-plugin; then
    echo "self-test: CentOS 7.9 docker package list" >&2
    exit 1
  fi
  rm -rf "$tmp"
  unset SHIELD_ARCHIVE SHIELD_REF
  check_os_matrix
  if ! centos_79_release "CentOS Linux release 7.9.2009 (Core)"; then
    echo "self-test: 7.9 release text should pass" >&2
    exit 1
  fi
  if centos_79_release "CentOS Linux release 7.6.1810 (Core)" || centos_79_release "" \
    || centos_79_release "CentOS Linux release 7.90 (Core)" || centos_79_release "release 17.9"; then
    echo "self-test: older CentOS 7 should fail" >&2
    exit 1
  fi
  check_centos7_repo_rewrite
  prepare_centos7_repos
  if ! is_public_ipv4 1.1.1.1 || ! is_public_ipv4 172.32.0.1 || ! is_public_ipv4 100.128.0.1; then
    echo "self-test: public ipv4 rejected" >&2
    exit 1
  fi
  if is_public_ipv4 10.1.2.3 || is_public_ipv4 172.16.0.1 || is_public_ipv4 172.31.255.1 \
    || is_public_ipv4 192.168.1.1 || is_public_ipv4 100.64.0.1 || is_public_ipv4 127.0.0.1 \
    || is_public_ipv4 169.254.1.1 || is_public_ipv4 203.0.113.10 || is_public_ipv4 224.0.0.1 \
    || is_public_ipv4 08.8.8.8; then
    echo "self-test: non-public ipv4 accepted" >&2
    exit 1
  fi
  PANEL_LOCAL_IPV4=10.0.0.8
  PANEL_PUBLIC_IPV4=1.2.3.4
  SHIELD_CERT_IPS='1.2.3.4, 203.0.113.9'
  if [[ "$(join_cert_ips)" != "10.0.0.8,1.2.3.4,203.0.113.9" ]]; then
    echo "self-test: cert ip list $(join_cert_ips)" >&2
    exit 1
  fi
  PANEL_LOCAL_IPV4=999.1.2.3
  SHIELD_CERT_IPS=10.1.1.1
  if [[ "$(join_cert_ips)" != "1.2.3.4,10.1.1.1" ]]; then
    echo "self-test: invalid local ip leaked into SAN list: $(join_cert_ips)" >&2
    exit 1
  fi
  bad_env="$(mktemp)"
  if SHIELD_CERT_IPS='999.1.2.3, 08.8.8.8' validate_extra_cert_ips >"$bad_env" 2>&1; then
    echo "self-test: invalid SHIELD_CERT_IPS should fail" >&2
    exit 1
  fi
  if ! grep -F '「999.1.2.3」不能写入试用证书：第 1 段是 999，超过 255。' "$bad_env" >/dev/null \
    || ! grep -F '「08.8.8.8」不能写入试用证书：第 1 段是 08，不能有前导 0。' "$bad_env" >/dev/null; then
    echo "self-test: SHIELD_CERT_IPS reason: $(cat "$bad_env")" >&2
    exit 1
  fi
  rm -f "$bad_env"
  warn_root="$(mktemp -d)"
  mkdir -p "$warn_root/deploy/certs"
  printf 'x\n' >"$warn_root/deploy/certs/proxy.crt"
  printf 'x\n' >"$warn_root/deploy/certs/proxy.key"
  if ! SHIELD_CERT_IPS=999.1.2.3 ensure_certs "$warn_root" >"$warn_root/out" 2>&1; then
    echo "self-test: existing certs should survive a bad SHIELD_CERT_IPS" >&2
    exit 1
  fi
  if ! grep -F '「999.1.2.3」不能写入试用证书：第 1 段是 999，超过 255。' "$warn_root/out" >/dev/null \
    || ! grep -F '已有试用证书，本次没有重新签发。' "$warn_root/out" >/dev/null; then
    echo "self-test: existing cert warning: $(cat "$warn_root/out")" >&2
    exit 1
  fi
  rm -rf "$warn_root"
  unset PANEL_LOCAL_IPV4 PANEL_PUBLIC_IPV4 SHIELD_CERT_IPS
  if [[ "$(printf '%s\n' 1.1.1.1 1.1.1.1 8.8.8.8 | pick_egress_vote)" != "1.1.1.1" ]]; then
    echo "self-test: majority egress vote" >&2
    exit 1
  fi
  if printf '%s\n' 1.1.1.1 | pick_egress_vote >/dev/null; then
    echo "self-test: single egress vote should fail" >&2
    exit 1
  fi
  if printf '%s\n' 1.1.1.1 8.8.8.8 9.9.9.9 | pick_egress_vote >/dev/null; then
    echo "self-test: split egress vote should fail" >&2
    exit 1
  fi
  require_supported_os
  if [[ "$(archive_url)" != "https://github.com/freejbgo/SDK/archive/refs/heads/main.tar.gz" ]]; then
    echo "self-test: unexpected archive url" >&2
    exit 1
  fi
  echo "install.sh self-test ok"
}

reexec() {
  local path="$1"
  shift
  if [[ "$WITH_PROOF" -eq 1 ]]; then
    exec "$@" "$path" --with-proof
  fi
  exec "$@" "$path"
}

main() {
  local root email fresh=0
  need_linux
  require_supported_os
  root="$(resolve_root)"
  if [[ -z "$root" ]]; then
    if [[ "$(id -u)" -ne 0 ]]; then
      local path
      path="$(script_path)"
      if [[ -z "$path" ]]; then
        echo "请先把 install.sh 保存成文件再执行，不要用管道直接喂给 bash。" >&2
        exit 1
      fi
      echo "==> 需要 root，改用 sudo 继续"
      reexec "$path" sudo -E env "PATH=${PATH}" bash
    fi
    fetch_or_reuse
  fi
  maybe_sudo "$root"
  cd "$root"
  shield_load_docker_mirror_helpers "$root"

  install_base_packages
  install_docker
  install_docker_forward_hook "$root"
  open_panel_firewall

  echo "==> 准备 deploy/.env"
  write_env "$root"
  resolve_panel_ips
  email="$PANEL_EMAIL"
  fresh="$FRESH_ENV"

  ensure_certs "$root"
  pack_sdk "$root"
  build_console "$root"

  if host_port_taken_by_others "$root" 80; then
    echo "宿主机 80 已被其他程序占用。控制面需要 80 供 CDN 回源，请先停掉占用进程。" >&2
    exit 1
  fi
  if host_port_taken_by_others "$root" 443; then
    echo "宿主机 443 已被其他程序占用。控制面需要 443，请先停掉占用进程。" >&2
    exit 1
  fi

  if declare -F shield_prefetch_compose_images >/dev/null 2>&1; then
    shield_prefetch_compose_images
  fi

  ensure_compose_install_root_env "$root"

  echo "==> 启动控制面"
  docker compose -f "$root/deploy/compose.yaml" --env-file "$root/deploy/.env" up --build -d
  # control 使用 network_mode: service:proxy；仅 up 时 proxy 可能已重建而 control 仍为 Running，8080 会拒绝连接。
  echo "==> 重建 control 容器（挂载 proxy 网络栈）"
  docker compose -f "$root/deploy/compose.yaml" --env-file "$root/deploy/.env" up -d --no-deps --force-recreate control

  if [[ "$WITH_PROOF" -eq 1 ]]; then
    if [[ ! -s "$root/proof/certs/ca.crt" ]]; then
      echo "==> 签发证明网证书"
      (cd "$root/proof" && ./gencerts.sh)
    fi
    echo "==> 启动证明网"
    docker compose -f "$root/proof/compose.yaml" up --build -d
  fi

  if repair_docker_bridge_forward "$root"; then
    docker compose -f "$root/deploy/compose.yaml" --env-file "$root/deploy/.env" restart control
  fi

  wait_health "$root"
  install_control_boot_unit "$root"
  print_banner "$root" "$email" "$fresh"
}

if [[ "$SELF_TEST" -eq 1 ]]; then
  self_test
else
  main
fi
