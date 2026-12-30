#!/usr/bin/env bash
set -euo pipefail

if [ -z "${VPN_CONFIG_CONTENT:-}" ]; then
  echo "[ERROR] 缺少 VPN_CONFIG_CONTENT 环境变量（.ovpn 配置内容）"
  exit 1
fi

printf '%s\n' "$VPN_CONFIG_CONTENT" > /tmp/client.ovpn
echo "[OPENVPN] 启动内部 SOCKS5 出口 :${PROXY_PORT:-1080}"
microsocks -p "${PROXY_PORT:-1080}" &

echo "[OPENVPN] 正在建立 OpenVPN 隧道..."
exec openvpn --config /tmp/client.ovpn --auth-nocache
