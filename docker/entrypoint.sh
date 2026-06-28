#!/usr/bin/env sh
set -eu

export HUI_DATA="${HUI_DATA:-/h-ui/}"

mkdir -p /h-ui/bin /h-ui/data /h-ui/export /h-ui/logs

cert_path="${HYSTERIA2_TLS_CERT:-/h-ui/bin/selfsigned.crt}"
key_path="${HYSTERIA2_TLS_KEY:-/h-ui/bin/selfsigned.key}"
cert_cn="${HYSTERIA2_CERT_CN:-${SUBSCRIPTION_SNI:-bing.com}}"
cert_days="${HYSTERIA2_SELF_SIGNED_DAYS:-3650}"

if [ "${HYSTERIA2_SELF_SIGNED_CERT:-1}" = "1" ]; then
  if [ ! -s "$cert_path" ] || [ ! -s "$key_path" ]; then
    mkdir -p "$(dirname "$cert_path")" "$(dirname "$key_path")"
    openssl req -x509 -newkey rsa:2048 -nodes \
      -keyout "$key_path" \
      -out "$cert_path" \
      -days "$cert_days" \
      -subj "/CN=$cert_cn" >/dev/null 2>&1
  fi
fi

exec "$@"
