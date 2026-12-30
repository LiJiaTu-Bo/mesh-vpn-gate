#!/usr/bin/env bash
set -euo pipefail

# VPN_CONFIG_CONTENT 支持 KEY=VALUE 格式：
# SERVER=https://vpn.example.com
# USERNAME=alice
# PASSWORD=secret
# PROTOCOL=anyconnect (可选: anyconnect / gp / pulse / fortinet)
if [ -z "${VPN_CONFIG_CONTENT:-}" ]; then
  echo "[ERROR] 缺少 VPN_CONFIG_CONTENT 环境变量"
  exit 1
fi

printf '%s\n' "$VPN_CONFIG_CONTENT" > /tmp/oc.env
set -a
# shellcheck disable=SC1091
source /tmp/oc.env
set +a

echo "[OPENCONNECT] 启动内部 SOCKS5 出口 :${PROXY_PORT:-1080}"
microsocks -p "${PROXY_PORT:-1080}" &

echo "[OPENCONNECT] 正在连接 ${SERVER} (protocol=${PROTOCOL:-anyconnect})..."
printf '%s\n' "${PASSWORD:-}" | exec openconnect \
  --protocol="${PROTOCOL:-anyconnect}" \
  --user="${USERNAME:-}" \
  --passwd-on-stdin \
  "${SERVER}"
