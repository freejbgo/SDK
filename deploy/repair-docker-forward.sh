#!/usr/bin/env bash
# Some hosts program nftables while iptables-legacy FORWARD stays DROP.
# Container-to-container traffic (control -> postgres) is then dropped.
# Insert an ACCEPT for each docker bridge on the legacy DOCKER-FORWARD chain.
# Always exit 0: systemd runs this as docker.service ExecStartPost.
# Prints "changed" when a rule was inserted.
set -u

once=0
if [[ "${1:-}" == "--once" ]]; then
  once=1
fi

if ! command -v iptables-legacy >/dev/null 2>&1 || ! command -v docker >/dev/null 2>&1; then
  exit 0
fi
if ! iptables-legacy -S DOCKER-FORWARD >/dev/null 2>&1; then
  exit 0
fi

apply_once() {
  local id br found=0
  while IFS= read -r id; do
    [[ -n "$id" ]] || continue
    [[ ${#id} -ge 12 ]] || continue
    br="br-${id:0:12}"
    if [[ ! -d "/sys/class/net/${br}" ]]; then
      continue
    fi
    found=1
    if iptables-legacy -C DOCKER-FORWARD -i "$br" -j ACCEPT >/dev/null 2>&1; then
      continue
    fi
    if iptables-legacy -I DOCKER-FORWARD 1 -i "$br" -j ACCEPT; then
      printf 'changed\n'
    fi
  done < <(docker network ls -q 2>/dev/null || true)
  [[ "$found" -eq 1 ]]
}

attempt=0
while [[ "$attempt" -lt 15 ]]; do
  if apply_once; then
    exit 0
  fi
  if [[ "$once" -eq 1 ]]; then
    exit 0
  fi
  attempt=$((attempt + 1))
  sleep 1
done
exit 0
