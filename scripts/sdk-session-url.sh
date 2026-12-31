# shellcheck shell=sh
# Derive PC SDK SessionURL from console (panel) public URL: https://api.{last-two-labels}/v1/session
# POSIX sh — control invokes repack with /bin/sh (Alpine); avoid bash-only <<< and arrays.

sdk_main_domain_from_hostname() {
  host="$1"
  main=""
  host=$(printf '%s' "$host" | tr '[:upper:]' '[:lower:]')
  host=${host%.}
  if printf '%s' "$host" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$'; then
    return 1
  fi
  main=$(printf '%s' "$host" | awk -F. 'NF >= 2 { print $(NF - 1)"."$NF; exit }')
  if [ -z "$main" ]; then
    return 1
  fi
  printf '%s' "$main"
}

sdk_host_from_console_public_url() {
  raw="$1"
  stripped=""
  host=""
  raw=${raw#"${raw%%[![:space:]]*}"}
  raw=${raw%"${raw##*[![:space:]]}"}
  [ -n "$raw" ] || return 1
  stripped=${raw#*://}
  stripped=${stripped%%/*}
  host=${stripped%%:*}
  host=${host%%]*}
  host=${host#[*}
  host=$(printf '%s' "$host" | tr '[:upper:]' '[:lower:]')
  [ -n "$host" ] || return 1
  printf '%s' "$host"
}

sdk_api_host_from_console_url() {
  raw="$1"
  host=""
  main=""
  host=$(sdk_host_from_console_public_url "$raw") || return 1
  main=$(sdk_main_domain_from_hostname "$host") || return 1
  printf 'api.%s' "$main"
}

sdk_session_url_from_console_public_url() {
  raw="$1"
  api_host=""
  api_host=$(sdk_api_host_from_console_url "$raw") || return 1
  printf 'https://%s/v1/session' "$api_host"
}