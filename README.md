# VPN-MANAGE 多项目 VPN 统一管控平台

将不同项目所需的各类 VPN（OpenVPN、WireGuard、Cisco AnyConnect/OpenConnect、FortiClient、深信服 EasyConnect/aTrust 等）集中在公司服务器的 Docker 容器或外置虚拟机中运行，通过统一鉴权转发网关与轻量化桌面端（Windows / macOS）实现「一次登录、按权限分发、多项目并发分流」。

## 目录结构

- `server/` — Go 管控服务端（REST API + RBAC 权限管理 + Docker 容器调度 + 单端口 HTTP CONNECT/SOCKS5 统一鉴权转发网关 + `sing-box` 配置动态生成器）
- `agent/` — Go 外置虚拟机代理节点（用于纳管深信服 aTrust / 华为 SecoClient 等带强设备检测的客户端）
- `vpn-images/` — 标准化 VPN Docker 镜像模板（`openvpn` / `wireguard` / `openconnect`，内置 `microsocks` 出口）
- `web/` — Vue 3 + TypeScript + Tailwind CSS 管理员 Web 控制台
- `desktop/` — Tauri v2 + Vue 3 + `sing-box` 跨平台轻量化桌面客户端（支持 Windows / macOS）

## 快速启动

### 1. 构建标准 VPN 镜像（在部署 Docker 的 Linux 服务器上执行）

```bash
docker build -t vpn-manage/openvpn:latest ./vpn-images/openvpn
docker build -t vpn-manage/wireguard:latest ./vpn-images/wireguard
docker build -t vpn-manage/openconnect:latest ./vpn-images/openconnect
```

### 2. 启动管控服务端与统一转发网关

```bash
# 生产环境请务必设置强随机 JWT_SECRET 与 64 位十六进制 ENCRYPTION_KEY_HEX
PUBLIC_HOST=你的中转服务器IP docker compose up -d --build
```

默认初始化管理员账号：`admin` / `Admin@123456`（首次登录后请立即修改）。
- REST API：`http://<server>:8080`
- 统一鉴权转发网关：`http/socks5://<server>:10800`

### 3. 启动 Web 管理后台（开发模式）

```bash
cd web
pnpm install
pnpm dev
```

### 4. 启动或打包轻量化桌面端（Windows / macOS）

前置依赖：Node.js >= 18、pnpm、Rust (`cargo`)、以及 `sing-box` 二进制。

```bash
cd desktop
pnpm install
pnpm tauri dev     # 开发调试
pnpm tauri build   # 打包 macOS (.dmg) / Windows (.msi/.exe)
```

### 5. 纳管国产专有 VPN（深信服 aTrust / 华为 SecoClient）

1. 在 Admin Web 后台新增 VPN 环境，运行方式选择「外置虚拟机 Agent」，保存后复制一次性生成的 `agent_token`。
2. 在运行该 VPN 客户端的虚拟机中编译并启动 `agent/`：

```bash
cd agent && go build -o vpn-agent .
./vpn-agent -server http://<中转服务器>:8080 -token <agent_token> -advertise <虚拟机内网IP>:1080
```
