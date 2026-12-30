# shellcheck shell=bash
# Derive PC SDK SessionURL from console (panel) public URL: https://api.{last-two-labels}/v1/session

sdk_main_domain_from_hostname() {
  local host="$1" n
  host="${host,,}"
  host="${host%.}"
  if [[ "$host" =~ ^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    return 1
  fi
  IFS=. read -r -a parts <<<"$host"
  n="${#parts[@]}"
  if [[ "$n" -lt 2 ]]; then
    return 1
  fi
  printf '%s.%s' "${parts[$((n - 2))]}" "${parts[$((n - 1))]}"
}

sdk_host_from_console_public_url() {
  local raw="$1" host stripped
  raw="${raw#"${raw%%[![:space:]]*}"}"
  raw="${raw%"${raw##*[![:space:]]}"}"
  [[ -n "$raw" ]] || return 1
  stripped="${raw#*://}"
  stripped="${stripped%%/*}"
  host="${stripped%%:*}"
  host="${host%%]*}"
  host="${host#[*}"
  host="${host,,}"
  [[ -n "$host" ]] || return 1
  printf '%s' "$host"
}

sdk_api_host_from_console_url() {
  local raw="$1" host main
  if ! host="$(sdk_host_from_console_public_url "$raw")"; then
    return 1
  fi
  if ! main="$(sdk_main_domain_from_hostname "$host")"; then
    return 1
  fi
  printf 'api.%s' "$main"
}

sdk_session_url_from_console_public_url() {
  local raw="$1" api_host
  if ! api_host="$(sdk_api_host_from_console_url "$raw")"; then
    return 1
  fi
  printf 'https://%s/v1/session' "$api_host"
}