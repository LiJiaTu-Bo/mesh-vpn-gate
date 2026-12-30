#!/usr/bin/env bash
set -euo pipefail

if [ -z "${VPN_CONFIG_CONTENT:-}" ]; then
  echo "[ERROR] 缺少 VPN_CONFIG_CONTENT 环境变量（wg0.conf 配置内容）"
  exit 1
fi

mkdir -p /etc/wireguard
printf '%s\n' "$VPN_CONFIG_CONTENT" > /etc/wireguard/wg0.conf
chmod 600 /etc/wireguard/wg0.conf

echo "[WIREGUARD] 正在拉起 wg0 接口..."
wg-quick up wg0

echo "[WIREGUARD] 启动内部 SOCKS5 出口 :${PROXY_PORT:-1080}"
exec microsocks -p "${PROXY_PORT:-1080}"
