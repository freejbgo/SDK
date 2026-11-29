#!/usr/bin/env bash
# 节点一条命令安装。命令从主控「创建节点」页面复制，不要手写密钥。
# 不安装、不登录 Git。源码、Go 工具链和 GOST v3.3.0 都用 curl 下载。
set -euo pipefail

GO_VER="1.26.10"
GOST_VER="3.3.0"
# https://go.dev/dl/?mode=json&include=all  (go1.26.10)
GO_AMD64_SHA256="ccfe7ae822d2c2f41f4fe7c956199967a4dac22d0ee0d2b2bfdb440aab3b20c5"
GO_ARM64_SHA256="3f4227ce7b206a513e794f1393adb473a07b46e94d18bd15d1c684bbb7319797"
# https://github.com/go-gost/gost/releases/tag/v3.3.0
GOST_AMD64_SHA256="676fb7f78d267b6ae73df719c0c7f2b565dde7147da935cfafbc1e1da558b6d5"
GOST_ARM64_SHA256="d03699e3f385d4ff5dad68046712adfcc7515325a064d2ab046e0bece30f8f8f"

CONTROL_URL=""
NODE_ID=""
SECRET=""
SERVER_CERT_B64=""
SERVER_KEY_B64=""
SELF_TEST=0

usage() {
  cat <<'EOF'
用法（在主控创建节点后，复制页面上的整行到这台节点机器执行）:

  curl -fsSL https://github.com/freejbgo/SDK/raw/main/node.sh -o node.sh && chmod +x node.sh && ./node.sh --control-url 'https://主控' --node-id '...' --secret 'nk_...' --server-cert-b64 '...' --server-key-b64 '...'

支持的系统与主控相同：Ubuntu 22.04/24.04/26.04、Debian 11/12/13、CentOS 7.9、CentOS Stream 9/10、RHEL/Rocky/AlmaLinux 8、9 和 10。
CentOS 7.9 在 /etc/os-release 里的版本号是 7。更早的 CentOS 7 和 CentOS 8 不能用。需要 systemd。架构：x86_64 或 aarch64。
CentOS 7.9 上，节点配置不对或主控拒绝时服务会停住，不会反复重连。
需要 yum 时，仍指向 mirrorlist.centos.org 的软件源会改到 vault.centos.org。

主控若是试用自签证书，脚本会让节点信任这张证书后再启动。
这张证书不是 CA。CentOS、RHEL、Rocky、Alma 的系统信任包只收 CA，
所以节点另外把它放在 /etc/shield/control.crt，启动时用 SSL_CERT_FILE 校验主控。
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --help|-h)
      usage
      exit 0
      ;;
    --self-test)
      SELF_TEST=1
      shift
      ;;
    --control-url)
      CONTROL_URL="${2:-}"
      shift 2
      ;;
    --node-id)
      NODE_ID="${2:-}"
      shift 2
      ;;
    --secret)
      SECRET="${2:-}"
      shift 2
      ;;
    --server-cert-b64)
      SERVER_CERT_B64="${2:-}"
      shift 2
      ;;
    --server-key-b64)
      SERVER_KEY_B64="${2:-}"
      shift 2
      ;;
    *)
      echo "未知参数: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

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
  if [[ "$(uname -s)" != "Linux" ]]; then
    echo "node.sh 只支持 Linux。" >&2
    exit 1
  fi
  if [[ ! -f /etc/os-release ]]; then
    echo "无法识别 Linux 发行版。" >&2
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

require_args() {
  # Hostname or IPv4, optional :port, optional trailing slash. No path, userinfo, or IPv6.
  if [[ ! "$CONTROL_URL" =~ ^https://[^]/[:space:]@]+(:[0-9]+)?/?$ ]]; then
    echo "--control-url 必须是 https 的主机名或 IPv4，可以带端口，不能带路径。" >&2
    exit 1
  fi
  if [[ ! "$NODE_ID" =~ ^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$ ]]; then
    echo "--node-id 不是 UUID。" >&2
    exit 1
  fi
  if [[ ! "$SECRET" =~ ^nk_[0-9a-f]{64}$ ]]; then
    echo "--secret 格式不对。" >&2
    exit 1
  fi
  if [[ -z "$SERVER_CERT_B64" || -z "$SERVER_KEY_B64" ]]; then
    echo "需要 --server-cert-b64 和 --server-key-b64。" >&2
    exit 1
  fi
}

b64_decode() {
  printf '%s' "$1" | base64 -d
}

write_node_files() {
  local prefix="$1" etc unit pem key
  pem="$(b64_decode "$SERVER_CERT_B64")"
  key="$(b64_decode "$SERVER_KEY_B64")"
  if [[ "$pem" != *"BEGIN CERTIFICATE"* || "$key" != *"PRIVATE KEY"* ]]; then
    echo "证书或私钥内容不对。" >&2
    return 1
  fi
  etc="${prefix}/etc/shield"
  mkdir -p "$etc/client-ca" "${prefix}/etc/systemd/system" "${prefix}/var/empty" "${prefix}/usr/local/bin"
  chmod 755 "$etc/client-ca"
  printf '%s\n' "$SECRET" >"${etc}/node.secret"
  chmod 600 "${etc}/node.secret"
  printf '%s\n' "$pem" >"${etc}/server.crt"
  printf '%s\n' "$key" >"${etc}/server.key"
  chmod 644 "${etc}/server.crt"
  chmod 600 "${etc}/server.key"
  local url
  url="${CONTROL_URL%/}"
  cat >"${etc}/node.json" <<EOF
{
  "controlUrl": "${url}",
  "nodeId": "${NODE_ID}",
  "secretFile": "/etc/shield/node.secret"
}
EOF
  chmod 644 "${etc}/node.json"
  # systemd before 230 ignores RestartPreventExitStatus. Exit 2 is a bad
  # config or a rejected node; on CentOS 7 that would otherwise reconnect
  # every few seconds.
  cat >"${prefix}/usr/local/bin/shield-node-run" <<'EOF'
#!/bin/bash
set -u
bin="${NODE_AGENT_BIN:-/usr/local/bin/node-agent}"
"$bin" run
code=$?
if [[ "$code" -eq 2 ]]; then
  ver="$(systemctl --version 2>/dev/null | awk 'NR==1 { print $2 }')"
  if [[ "$ver" =~ ^[0-9]+$ && "$ver" -lt 230 ]]; then
    exit 0
  fi
fi
exit "$code"
EOF
  chmod 755 "${prefix}/usr/local/bin/shield-node-run"
  unit="${prefix}/etc/systemd/system/shield-node-agent.service"
  # SSL_CERT_FILE is the trial server cert. Go still reads the system
  # cert directories, so a publicly trusted control plane keeps working
  # when this file is absent.
  cat >"$unit" <<'EOF'
[Unit]
Description=Shield node agent
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=/usr/local/bin/shield-node-run
Environment=GOST_BIN=/usr/local/bin/gost
Environment=GOST_WORKDIR=/var/empty
Environment=SSL_CERT_FILE=/etc/shield/control.crt
WorkingDirectory=/var/empty
Restart=on-failure
RestartPreventExitStatus=2
RestartSec=3

[Install]
WantedBy=multi-user.target
EOF
}

install_packages() {
  local missing=0 cmd
  for cmd in curl openssl tar gzip base64; do
    if ! command -v "$cmd" >/dev/null 2>&1; then
      missing=1
    fi
  done
  if [[ "$missing" -eq 0 ]]; then
    return
  fi
  # dnf is checked before yum. A CentOS 7 image that has both would otherwise
  # skip the vault rewrite and still use the dead mirror list.
  prepare_centos7_repos
  if command -v apt-get >/dev/null 2>&1; then
    apt-get update -y
    apt-get install -y ca-certificates curl openssl tar gzip coreutils
  elif command -v dnf >/dev/null 2>&1; then
    dnf install -y ca-certificates curl openssl tar gzip coreutils
  elif command -v yum >/dev/null 2>&1; then
    yum install -y ca-certificates curl openssl tar gzip coreutils
  else
    echo "无法识别包管理器。" >&2
    exit 1
  fi
}

# GOTOOLCHAIN=local so a Go 1.22 binary that auto-switches to 1.26.10
# is not treated as an already-correct toolchain. That switch cannot be
# used with GOSUMDB=off.
go_is_pinned() {
  command -v go >/dev/null 2>&1 || return 1
  GOTOOLCHAIN=local go version 2>/dev/null | grep -q "go${GO_VER} "
}

go_arch() {
  case "$(uname -m)" in
    x86_64) printf 'amd64' ;;
    aarch64|arm64) printf 'arm64' ;;
    *)
      echo "不支持的 CPU 架构: $(uname -m)。需要 x86_64 或 aarch64。" >&2
      return 1
      ;;
  esac
}

install_gost() {
  local arch url tmp sum expect
  arch="$(go_arch)"
  url="https://github.com/go-gost/gost/releases/download/v${GOST_VER}/gost_${GOST_VER}_linux_${arch}.tar.gz"
  tmp="$(mktemp -d)"
  echo "==> 下载 GOST ${GOST_VER}"
  curl -fsSL --retry 3 "$url" -o "$tmp/gost.tar.gz"
  sum="$(sha256sum "$tmp/gost.tar.gz" | awk '{ print $1 }')"
  case "$arch" in
    amd64) expect="$GOST_AMD64_SHA256" ;;
    arm64) expect="$GOST_ARM64_SHA256" ;;
    *)
      echo "不支持的 GOST 架构。" >&2
      rm -rf "$tmp"
      return 1
      ;;
  esac
  if [[ "$sum" != "$expect" ]]; then
    echo "GOST 校验和不匹配。" >&2
    rm -rf "$tmp"
    return 1
  fi
  tar -xzf "$tmp/gost.tar.gz" -C "$tmp"
  if [[ ! -f "$tmp/gost" ]]; then
    echo "GOST 压缩包里没有 gost。" >&2
    rm -rf "$tmp"
    return 1
  fi
  install -m 755 "$tmp/gost" /usr/local/bin/gost
  rm -rf "$tmp"
}

source_root() {
  local src dir
  src="${BASH_SOURCE[0]}"
  if [[ -f "$src" ]]; then
    dir="$(cd "$(dirname "$src")" && pwd)"
    if [[ -f "$dir/node-agent/go.mod" && -d "$dir/testwait" ]]; then
      printf '%s' "$dir"
      return
    fi
  fi
  printf ''
}

cleanup_node_build() {
  if [[ -n "${archive:-}" ]]; then
    rm -rf "$archive"
  fi
  if [[ -n "${gotmp:-}" ]]; then
    rm -rf "$gotmp"
  fi
}

build_node_agent() {
  # Subshell so the EXIT trap cannot leak into the caller, and so a failed
  # download still deletes the temp tree.
  (
    set -euo pipefail
    root=""
    goarch=""
    gobin=""
    sum=""
    expect=""
    archive=""
    gotmp=""
    trap cleanup_node_build EXIT
    root="$(source_root)"
    if [[ -z "$root" ]]; then
      echo "==> 下载节点源码"
      archive="$(mktemp -d)"
      curl -fsSL --retry 3 "https://github.com/freejbgo/SDK/archive/refs/heads/main.tar.gz" -o "$archive/src.tar.gz"
      tar -xzf "$archive/src.tar.gz" -C "$archive"
      root=""
      for root in "$archive"/*/; do
        root="${root%/}"
        break
      done
    fi
    if [[ ! -f "$root/node-agent/go.mod" || ! -d "$root/testwait" ]]; then
      echo "源码包里没有 node-agent。" >&2
      exit 1
    fi
    goarch="$(go_arch)"
    if ! go_is_pinned; then
      echo "==> 下载 Go ${GO_VER}（只用于编译，编译后删除）"
      gotmp="$(mktemp -d)"
      curl -fsSL --retry 3 "https://go.dev/dl/go${GO_VER}.linux-${goarch}.tar.gz" -o "$gotmp/go.tgz"
      sum="$(sha256sum "$gotmp/go.tgz" | awk '{ print $1 }')"
      case "$goarch" in
        amd64) expect="$GO_AMD64_SHA256" ;;
        arm64) expect="$GO_ARM64_SHA256" ;;
        *)
          echo "不支持的 Go 架构。" >&2
          exit 1
          ;;
      esac
      if [[ "$sum" != "$expect" ]]; then
        echo "Go 工具链校验和不匹配。" >&2
        exit 1
      fi
      tar -C "$gotmp" -xzf "$gotmp/go.tgz"
      gobin="$gotmp/go/bin/go"
    else
      gobin="$(command -v go)"
    fi
    echo "==> 编译 node-agent"
    (
      cd "$root/node-agent"
      CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local "$gobin" build -o /usr/local/bin/node-agent ./cmd/node-agent
    )
    chmod 755 /usr/local/bin/node-agent
  )
}

# CentOS 7.9 may have dnf as well as yum. Rewrite dead mirrors before either runs.
prepare_centos7_repos() {
  local ver
  [[ "$(os_value ID)" == "centos" ]] || return 0
  ver="$(os_value VERSION_ID)"
  [[ "$ver" == "7" || "$ver" == 7.* ]] || return 0
  point_centos7_repos_at_vault
}

# First existing bundle, in the same order Go's crypto/x509 uses.
system_ca_bundle() {
  local candidate
  for candidate in \
    /etc/ssl/certs/ca-certificates.crt \
    /etc/pki/tls/certs/ca-bundle.crt \
    /etc/ssl/ca-bundle.pem \
    /etc/pki/ca-trust/extracted/pem/tls-ca-bundle.pem \
    /etc/ssl/cert.pem
  do
    if [[ -s "$candidate" ]]; then
      printf '%s' "$candidate"
      return 0
    fi
  done
  return 1
}

# A long base64 line from the PEM. Used to see whether this cert is already
# in a bundle. openssl x509 and update-ca-certificates keep these lines.
cert_marker() {
  awk '/BEGIN CERTIFICATE/{p=1; next} /END CERTIFICATE/{exit} p && length($0)>40 {print; exit}'
}

append_server_cert() {
  local bundle="$1" pem="$2" marker
  [[ -n "$bundle" && -w "$bundle" ]] || return 1
  marker="$(printf '%s\n' "$pem" | cert_marker)"
  [[ -n "$marker" ]] || return 1
  if grep -F -q -- "$marker" "$bundle"; then
    return 0
  fi
  printf '\n%s\n' "$pem" >>"$bundle"
}

install_trust_anchor() {
  local pem="$1" bundle=""
  # Debian/Ubuntu concatenate every PEM. CentOS/RHEL/Rocky/Alma run
  # update-ca-trust, whose ca-anchors filter keeps only CA:TRUE certificates.
  # The trial cert is a server cert (CA:FALSE), so that extract drops it.
  if [[ -d /usr/local/share/ca-certificates ]] && command -v update-ca-certificates >/dev/null 2>&1; then
    printf '%s\n' "$pem" >/usr/local/share/ca-certificates/shield-master.crt
    update-ca-certificates
  elif [[ -d /etc/pki/ca-trust/source/anchors ]] && command -v update-ca-trust >/dev/null 2>&1; then
    printf '%s\n' "$pem" >/etc/pki/ca-trust/source/anchors/shield-master.crt
    update-ca-trust extract
  else
    echo "找不到系统信任库更新命令。" >&2
    return 1
  fi
  if bundle="$(system_ca_bundle)"; then
    append_server_cert "$bundle" "$pem" || true
  fi
}

# /healthz is the plain text "ok". A portal that returns HTTP 200 is not enough.
healthz_ok() {
  local body="$1"
  body="${body//$'\r'/}"
  body="${body%$'\n'}"
  [[ "$body" == "ok" ]]
}

control_healthz() {
  local url="$1" cacert="${2:-}" body
  if [[ -n "$cacert" ]]; then
    body="$(curl -fsS --cacert "$cacert" --max-time 15 "${url}/healthz" 2>/dev/null || true)"
  else
    body="$(curl -fsS --max-time 15 "${url}/healthz" 2>/dev/null || true)"
  fi
  healthz_ok "$body"
}

# openssl s_client has no connect timeout on CentOS 7. Bound the wait so a
# blackholed control plane cannot stall the install.
fetch_peer_cert() {
  local host="$1" port="$2" pem
  if command -v timeout >/dev/null 2>&1; then
    pem="$(timeout 20 openssl s_client -connect "${host}:${port}" -servername "$host" </dev/null 2>/dev/null | openssl x509 2>/dev/null || true)"
  else
    pem="$(openssl s_client -connect "${host}:${port}" -servername "$host" </dev/null 2>/dev/null | openssl x509 2>/dev/null || true)"
  fi
  printf '%s\n' "$pem"
}

control_host_port() {
  local url="$1" hostport host port
  hostport="${url#https://}"
  hostport="${hostport%%/*}"
  if [[ "$hostport" == *:* ]]; then
    host="${hostport%%:*}"
    port="${hostport##*:}"
  else
    host="$hostport"
    port="443"
  fi
  printf '%s %s\n' "$host" "$port"
}

write_control_cert() {
  local crt="$1" pem="$2"
  mkdir -p /etc/shield
  printf '%s\n' "$pem" >"$crt"
  chmod 644 "$crt"
  if command -v restorecon >/dev/null 2>&1; then
    restorecon "$crt" >/dev/null 2>&1 || true
  fi
}

# When the system store already answers /healthz, keep an existing pin in
# step with the live certificate. The first install of a publicly trusted
# control plane does not create the pin.
refresh_control_cert() {
  local url="$1" crt="$2" host port pem
  read -r host port < <(control_host_port "$url")
  pem="$(fetch_peer_cert "$host" "$port")"
  if [[ "$pem" != *"BEGIN CERTIFICATE"* ]]; then
    return 0
  fi
  write_control_cert "$crt" "$pem"
}

ensure_control_trust() {
  local url host port pem crt
  url="${CONTROL_URL%/}"
  crt="/etc/shield/control.crt"
  if control_healthz "$url"; then
    if [[ -s "$crt" ]]; then
      refresh_control_cert "$url" "$crt" || true
    fi
    return 0
  fi
  echo "==> 主控证书未被系统信任，读取服务器证书"
  read -r host port < <(control_host_port "$url")
  pem="$(fetch_peer_cert "$host" "$port")"
  if [[ "$pem" != *"BEGIN CERTIFICATE"* ]]; then
    echo "连不上 ${url}，也取不到证书。" >&2
    return 1
  fi
  write_control_cert "$crt" "$pem"
  install_trust_anchor "$pem" || true
  if control_healthz "$url"; then
    return 0
  fi
  if ! control_healthz "$url" "$crt"; then
    echo "写入证书后仍连不上 ${url}。" >&2
    return 1
  fi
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

# Print the wrapper's exit code. ver is the fake systemd version, agent_code
# is what the fake node-agent returns.
shield_node_run_exit() {
  local root="$1" ver="$2" agent_code="$3" stub rc
  stub="$(mktemp -d)"
  printf '#!/bin/sh\necho "systemd %s"\n' "$ver" >"$stub/systemctl"
  printf '#!/bin/sh\nexit %s\n' "$agent_code" >"$stub/node-agent"
  chmod 755 "$stub/systemctl" "$stub/node-agent"
  set +e
  PATH="$stub:$PATH" NODE_AGENT_BIN="$stub/node-agent" "$root/usr/local/bin/shield-node-run"
  rc=$?
  set -e
  rm -rf "$stub"
  printf '%s' "$rc"
}

self_test() {
  local tmp mode secret pem bundle sample host port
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
  require_supported_os
  tmp="$(mktemp -d)"
  CONTROL_URL="https://shield.example"
  NODE_ID="11111111-1111-1111-1111-111111111111"
  SECRET="nk_$(printf 'ab%.0s' {1..32})"
  SERVER_CERT_B64="$(printf '%s\n' '-----BEGIN CERTIFICATE-----' 'MIIB' '-----END CERTIFICATE-----' | base64 -w 0 2>/dev/null || printf '%s\n' '-----BEGIN CERTIFICATE-----' 'MIIB' '-----END CERTIFICATE-----' | base64)"
  SERVER_KEY_B64="$(printf '%s\n' '-----BEGIN PRIVATE KEY-----' 'MIIB' '-----END PRIVATE KEY-----' | base64 -w 0 2>/dev/null || printf '%s\n' '-----BEGIN PRIVATE KEY-----' 'MIIB' '-----END PRIVATE KEY-----' | base64)"
  require_args
  write_node_files "$tmp"
  mode="$(stat -c '%a' "$tmp/etc/shield/node.secret")"
  if [[ "$mode" != "600" ]]; then
    echo "self-test: secret mode ${mode}" >&2
    exit 1
  fi
  secret="$(cat "$tmp/etc/shield/node.secret")"
  if [[ "$secret" != "$SECRET" ]]; then
    echo "self-test: secret mismatch" >&2
    exit 1
  fi
  if ! grep -q '"controlUrl": "https://shield.example"' "$tmp/etc/shield/node.json"; then
    echo "self-test: node.json" >&2
    exit 1
  fi
  if ! grep -q 'RestartPreventExitStatus=2' "$tmp/etc/systemd/system/shield-node-agent.service" \
    || ! grep -q 'ExecStart=/usr/local/bin/shield-node-run' "$tmp/etc/systemd/system/shield-node-agent.service" \
    || ! grep -q 'Environment=SSL_CERT_FILE=/etc/shield/control.crt' "$tmp/etc/systemd/system/shield-node-agent.service"; then
    echo "self-test: systemd unit" >&2
    exit 1
  fi
  bundle="$(mktemp)"
  printf '%s\n' 'existing' >"$bundle"
  sample=$'-----BEGIN CERTIFICATE-----\nMIIB\nAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA\n-----END CERTIFICATE-----'
  if ! append_server_cert "$bundle" "$sample"; then
    echo "self-test: append server cert" >&2
    exit 1
  fi
  if [[ "$(grep -c 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA' "$bundle")" -ne 1 ]]; then
    echo "self-test: server cert was not appended once" >&2
    exit 1
  fi
  if ! append_server_cert "$bundle" "$sample"; then
    echo "self-test: second append should succeed" >&2
    exit 1
  fi
  if [[ "$(grep -c 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA' "$bundle")" -ne 1 ]]; then
    echo "self-test: server cert appended twice" >&2
    exit 1
  fi
  rm -f "$bundle"
  bundle="$(system_ca_bundle || true)"
  if [[ ! -s "$bundle" ]]; then
    echo "self-test: system CA bundle missing" >&2
    exit 1
  fi
  if ! healthz_ok "ok" || ! healthz_ok $'ok\n' || healthz_ok "ok " || healthz_ok "unavailable"; then
    echo "self-test: healthz body" >&2
    exit 1
  fi
  read -r host port < <(control_host_port "https://203.0.113.10:8443")
  if [[ "$host" != "203.0.113.10" || "$port" != "8443" ]]; then
    echo "self-test: control host with port" >&2
    exit 1
  fi
  read -r host port < <(control_host_port "https://shield.example/")
  if [[ "$host" != "shield.example" || "$port" != "443" ]]; then
    echo "self-test: control host without port" >&2
    exit 1
  fi
  prepare_centos7_repos
  if [[ "$(shield_node_run_exit "$tmp" 219 2)" != "0" \
    || "$(shield_node_run_exit "$tmp" 252 2)" != "2" \
    || "$(shield_node_run_exit "$tmp" 219 1)" != "1" ]]; then
    echo "self-test: old systemd should not restart exit 2" >&2
    exit 1
  fi
  pem="$(cat "$tmp/etc/shield/server.crt")"
  if [[ "$pem" != *"BEGIN CERTIFICATE"* ]]; then
    echo "self-test: cert" >&2
    exit 1
  fi
  stub="$(mktemp -d)"
  cat >"$stub/go" <<'EOF'
#!/bin/sh
if [ "${GOTOOLCHAIN:-}" = "local" ]; then
  echo "go version go1.22.2 linux/amd64"
else
  echo "go version go1.26.10 linux/amd64"
fi
EOF
  chmod 755 "$stub/go"
  if PATH="$stub:$PATH" go_is_pinned; then
    echo "self-test: wrapper go should not count as ${GO_VER}" >&2
    exit 1
  fi
  cat >"$stub/go" <<EOF
#!/bin/sh
echo "go version go${GO_VER} linux/amd64"
EOF
  chmod 755 "$stub/go"
  if ! PATH="$stub:$PATH" go_is_pinned; then
    echo "self-test: real ${GO_VER} should count" >&2
    exit 1
  fi
  rm -rf "$stub"
  if ( CONTROL_URL='https://[::1]' require_args ); then
    echo "self-test: ipv6 control url should fail" >&2
    exit 1
  fi
  if ! ( CONTROL_URL='https://203.0.113.10:8443' require_args ); then
    echo "self-test: ipv4 with port should pass" >&2
    exit 1
  fi
  if SERVER_CERT_B64="$(printf '%s' 'not-a-cert' | base64 -w 0)" write_node_files "$tmp/bad"; then
    echo "self-test: bad cert should fail" >&2
    exit 1
  fi
  if [[ -e "$tmp/bad/etc/shield/node.secret" ]]; then
    echo "self-test: secret written for a bad cert" >&2
    exit 1
  fi
  rm -rf "$tmp"
  echo "node.sh self-test ok"
}

main() {
  require_supported_os
  if [[ "$(id -u)" -ne 0 ]]; then
    echo "请用 root 运行，或在命令前加 sudo。" >&2
    exit 1
  fi
  if ! command -v systemctl >/dev/null 2>&1; then
    echo "需要 systemd。" >&2
    exit 1
  fi
  require_args
  install_packages
  go_arch >/dev/null
  write_node_files ""
  install_gost
  build_node_agent
  ensure_control_trust
  systemctl daemon-reload
  if ! systemctl enable --now shield-node-agent.service \
    || ! systemctl is-active --quiet shield-node-agent.service; then
    echo "节点服务没有保持运行。最近日志：" >&2
    journalctl -u shield-node-agent.service -n 40 --no-pager >&2 || true
    exit 1
  fi
  echo
  echo "节点已安装并已启动。"
  echo "回到主控页面，等这台节点出现心跳后再点信任。"
}

if [[ "$SELF_TEST" -eq 1 ]]; then
  self_test
else
  main
fi
