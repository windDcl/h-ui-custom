#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")/.."

if [ ! -f .env ]; then
  cp .env.example .env
fi

public_host="${1:-${SUBSCRIPTION_PUBLIC_HOST:-}}"
if [ -z "$public_host" ]; then
  public_host="$(curl -fsS --max-time 5 https://api.ipify.org 2>/dev/null || true)"
fi

if [ -n "$public_host" ]; then
  if grep -q '^SUBSCRIPTION_PUBLIC_HOST=' .env; then
    sed -i "s/^SUBSCRIPTION_PUBLIC_HOST=.*/SUBSCRIPTION_PUBLIC_HOST=$public_host/" .env
  else
    printf '\nSUBSCRIPTION_PUBLIC_HOST=%s\n' "$public_host" >> .env
  fi
fi

mkdir -p h-ui-data/bin h-ui-data/data h-ui-data/export h-ui-data/logs

docker compose up -d --build

echo "H-UI: http://${public_host:-SERVER_IP}:19867"
echo "Hysteria2 UDP: 443"
