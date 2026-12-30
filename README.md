# VPN-MANAGE 多项目 VPN 统一管控平台（`mesh-vpn-gate`）

将不同项目所需的各类 VPN（OpenVPN、WireGuard、Cisco AnyConnect / OpenConnect、FortiClient、深信服 EasyConnect / aTrust 等）集中在公司服务器的 Docker 容器或外置虚拟机中统一运行，通过单端口鉴权转发网关与轻量化桌面端（Windows / macOS），解决多项目 VPN 冲突、权限难收回、终端环境部署繁琐的问题，实现「一次登录、按权限分发、多项目并发分流」。

## 核心特性

- **多协议统一纳管**
  - **Docker 容器模式**：支持 `openvpn`、`wireguard`、`openconnect`、`fortivpn`、`easyconnect` 驱动类型（仓库内置前三种标准镜像模板，内置 `microsocks` 作为容器内部 SOCKS5 出口）。
  - **外置虚拟机 Agent 模式**：通过 `agent/` 轻量级代理节点纳管深信服 aTrust、华为 SecoClient 等带强设备检测的国产专有 VPN 客户端。
- **单端口统一鉴权转发网关**：默认监听 `:10800`，单端口同时兼容 HTTP CONNECT 与 SOCKS5，支持可选 TLS 加密。客户端使用 `username` + `<session_token>:<node_id>`（作为密码）进行鉴权与目标 VPN 节点路由。
- **RBAC 权限与即时踢线**：支持 `admin` / `user` 角色、用户级 VPN 节点授权及过期时间（`expires_at`）。当权限撤销或用户登出时，网关立即断开对应活跃隧道（`KickUserNode` / `KickSession`）。
- **凭据加密与操作审计**：服务端使用 AES-256-GCM 加密存储 VPN 配置与凭据；审计日志记录用户、节点、事件类型、目标地址、上下行字节数及客户端 IP。
- **多形态桌面接入**
  - **轻量化桌面端（Tauri v2 + `sing-box`）**：支持 Windows / macOS，提供 `proxy`（自动设置/清理系统代理）和 `tun`（虚拟网卡透明分流）两种模式。
  - **配置与脚本导出**：动态生成 `sing-box` JSON 配置，以及 **Clash / Clash Verge 全局扩展脚本**（追加节点与规则，不影响原有机场/代理配置）。

## 系统架构

```mermaid
flowchart LR
  subgraph Client["终端接入层"]
    Desktop["Tauri v2 桌面端 (sing-box)"]
    Clash["Clash / Clash Verge (全局扩展脚本)"]
  end

  subgraph Control["管控服务端 (Docker Compose)"]
    Web["Web 管理控制台 (:5173)"]
    API["Go REST API (:8080)"]
    GW["统一鉴权转发网关 (:10800)\nHTTP CONNECT / SOCKS5"]
    DB[("SQLite / PostgreSQL")]
  end

  subgraph Runtime["VPN 运行层"]
    subgraph Net["Docker 隔离网络 (vpn-mesh)"]
      OVPN["OpenVPN 容器\n(microsocks :1080)"]
      WG["WireGuard 容器\n(microsocks :1080)"]
      OC["OpenConnect 容器\n(microsocks :1080)"]
    end
    Agent["外置 VM Agent (:1080)\naTrust / SecoClient 等"]
  end

  subgraph Targets["各项目目标内网"]
    P1["项目 A 内网"]
    P2["项目 B 内网"]
    P3["项目 C 内网"]
  end

  Desktop -- "登录 / 拉取配置" --> API
  Clash -- "拉取扩展脚本" --> API
  Web -- "管理 / 授权 / 审计" --> API
  API --> DB
  GW --> DB
  API -- "Docker Socket 调度" --> Net
  Agent -- "心跳上报 (每 15s)" --> API

  Desktop -- "按 CIDR/域名分流" --> GW
  Clash -- "按 CIDR/域名分流" --> GW
  GW --> OVPN --> P1
  GW --> WG --> P2
  GW --> OC --> P2
  GW --> Agent --> P3
```

## 目录结构

| 路径 | 说明 |
| :--- | :--- |
| `server/` | Go 管控服务端：REST API（Gin）、RBAC 权限、AES-256-GCM 凭据加密、Docker Engine Unix Socket 容器调度、单端口 HTTP CONNECT / SOCKS5 统一鉴权转发网关、`sing-box` 与 Clash 配置生成器 |
| `agent/` | Go 外置虚拟机代理节点：在安装了强设备检测 VPN 的虚拟机内提供 SOCKS5 `:1080` 出口并定时向服务端上报心跳 |
| `vpn-images/` | 标准化 VPN Docker 镜像模板（`openvpn/`、`wireguard/`、`openconnect/`），均内置 `microsocks` 出口 |
| `web/` | Vue 3 + TypeScript + Tailwind CSS 管理员 Web 控制台（Nginx 托管） |
| `desktop/` | Tauri v2 + Vue 3 + `sing-box` 跨平台轻量化桌面客户端（支持 Windows / macOS） |
| `docker-compose.yml` | 服务端与 Web 控制台的一键编排文件 |
| `deploy-windows.ps1` | Windows（Docker Desktop）一键构建基础镜像并启动服务的 PowerShell 脚本 |

## 快速部署

### 方式一：Linux / macOS（Docker Compose）

1. 构建标准 VPN 基础镜像（在部署 Docker 的宿主机上执行）：

```bash
docker build -t vpn-manage/openvpn:latest ./vpn-images/openvpn
docker build -t vpn-manage/wireguard:latest ./vpn-images/wireguard
docker build -t vpn-manage/openconnect:latest ./vpn-images/openconnect
```

2. 启动管控服务端、统一转发网关与 Web 控制台：

```bash
# 生产环境请务必设置强随机 JWT_SECRET 与 64 位十六进制 ENCRYPTION_KEY_HEX
PUBLIC_HOST=你的中转服务器IP \
JWT_SECRET="$(openssl rand -hex 32)" \
ENCRYPTION_KEY_HEX="$(openssl rand -hex 32)" \
docker compose up -d --build
```

### 方式二：Windows（PowerShell 一键脚本）

确保已启动 Docker Desktop 后，在项目根目录执行：

```powershell
# 自动探测本机非 WSL/vEthernet 的 IPv4 地址作为 PUBLIC_HOST
.\deploy-windows.ps1

# 或手动指定对外暴露的 IP / 域名
.\deploy-windows.ps1 -PublicHost "192.168.1.100"
```

### 访问入口与默认账号

| 服务 | 默认地址 | 说明 |
| :--- | :--- | :--- |
| Web 管理控制台 | `http://<host>:5173` | 管理员后台 |
| REST API | `http://<host>:8080` | 后端接口，健康检查 `GET /healthz` |
| 统一鉴权转发网关 | `<host>:10800` | 同时支持 HTTP CONNECT 与 SOCKS5 |

默认初始化管理员账号：`admin` / `Admin@123456`（首次登录后请立即修改密码）。

## 服务端环境变量配置

配置加载逻辑见 `server/internal/config/config.go`：

| 环境变量 | 默认值 | 说明 |
| :--- | :--- | :--- |
| `API_ADDR` | `:8080` | REST API 监听地址 |
| `GATEWAY_ADDR` | `:10800` | 统一代理转发网关监听地址（HTTP CONNECT + SOCKS5） |
| `PUBLIC_HOST` | `127.0.0.1` | 下发给桌面端和 Clash 配置的网关公网/内网主机名或 IP |
| `GATEWAY_PORT` | `10800` | 下发给桌面端和 Clash 配置的网关端口 |
| `GATEWAY_TLS` | `false` | 网关是否启用 TLS（设为 `true` 时，生成的 `sing-box` 节点将使用 `http` + TLS） |
| `GATEWAY_TLS_CERT` | `""` | 网关 TLS 证书文件路径 |
| `GATEWAY_TLS_KEY` | `""` | 网关 TLS 私钥文件路径 |
| `DB_DRIVER` | `sqlite` | 数据库驱动：`sqlite` 或 `postgres` |
| `DB_DSN` | `./data/vpn-manage.db` | 数据库连接字符串（`docker-compose.yml` 中为 `/app/data/vpn-manage.db`） |
| `JWT_SECRET` | 启动时随机生成 | JWT 签名密钥（未设置时重启会导致现有会话失效） |
| `ENCRYPTION_KEY_HEX` | 开发默认密钥 | 32 字节（64 个 hex 字符）AES-256-GCM 密钥，用于加密存储 VPN 凭据 |
| `DOCKER_SOCKET` | `/var/run/docker.sock` | Docker Engine Unix Socket 路径 |
| `DOCKER_NETWORK` | `vpn-mesh` | VPN 容器专用隔离桥接网络名称 |
| `DEFAULT_ADMIN_USER` | `admin` | 首次初始化时的默认管理员账号 |
| `DEFAULT_ADMIN_PASS` | `Admin@123456` | 首次初始化时的默认管理员密码 |

## VPN 节点接入指南

### 1. Docker 容器模式

服务端通过 Docker Engine Unix Socket 直接创建并管理 VPN 容器（自动挂载 `/dev/net/tun`、授予 `NET_ADMIN` 权限，并加入 `vpn-mesh` 网络）。

| `driver_type` | 对应镜像 | 仓库内置模板 |
| :--- | :--- | :--- |
| `openvpn` | `vpn-manage/openvpn:latest` | 是（`vpn-images/openvpn/`） |
| `wireguard` | `vpn-manage/wireguard:latest` | 是（`vpn-images/wireguard/`） |
| `openconnect` | `vpn-manage/openconnect:latest` | 是（`vpn-images/openconnect/`） |
| `fortivpn` | `vpn-manage/fortivpn:latest` | 否（需自行构建并遵循 `microsocks :1080` 规范） |
| `easyconnect` | `vpn-manage/easyconnect:latest` | 否（需自行构建并遵循 `microsocks :1080` 规范） |

各内置镜像通过环境变量 `VPN_CONFIG_CONTENT` 接收加密解密后的配置内容，并在容器内启动 `microsocks` 监听 `:1080`（可通过 `PROXY_PORT` 覆盖）：

- **OpenVPN (`openvpn`)**：直接填入 `.ovpn` 客户端配置文件全文。
- **WireGuard (`wireguard`)**：直接填入 `wg0.conf` 配置文件全文（启动脚本会自动写入 `/etc/wireguard/wg0.conf` 并设置 `600` 权限）。
- **OpenConnect (`openconnect`)**：使用 `KEY=VALUE` 格式：

```env
SERVER=https://vpn.example.com
USERNAME=alice
PASSWORD=your-password
PROTOCOL=anyconnect   # 可选: anyconnect / gp / pulse / fortinet
```

### 2. 外置虚拟机 Agent 模式（深信服 aTrust / 华为 SecoClient 等）

1. 在 Web 管理后台新增 VPN 环境，运行方式选择「外置虚拟机 Agent」（`runtime_mode: "external"`），保存后复制一次性生成的 `agent_token`。
2. 在已登录该专有 VPN 客户端的虚拟机中编译并启动 `agent/`：

```bash
cd agent && go build -o vpn-agent .
./vpn-agent \
  -server http://<中转服务器>:8080 \
  -token <agent_token> \
  -listen 0.0.0.0:1080 \
  -advertise <虚拟机内网IP>:1080
```

参数说明：

| 参数 | 默认值 | 说明 |
| :--- | :--- | :--- |
| `-server` | `http://127.0.0.1:8080` | 管控平台 REST API 地址 |
| `-token` | 必填 | Admin 后台创建外置节点时生成的一次性 `agent_token` |
| `-listen` | `0.0.0.0:1080` | Agent 本地 SOCKS5 监听地址 |
| `-advertise` | 必填 | 上报给管控平台的代理可达地址（例如 `192.168.10.50:1080`） |

Agent 每 **15 秒** 向 `POST /api/v1/agent/heartbeat` 上报一次心跳与出口地址。

> [!WARNING]
> Agent 提供的 SOCKS5 代理采用无认证握手，请务必将其部署在受信任的内部管理网段，并通过防火墙规则**仅允许统一转发网关所在 IP 访问其 `:1080` 端口**。

### 3. 分流路由规则

每个 VPN 节点支持配置 `route_rules_json`，格式如下：

```json
{
  "cidrs": ["10.20.0.0/16", "192.168.100.0/24"],
  "domains": ["internal.example.com", "git.corp.local"]
}
```

- `cidrs`：按目标 IP 网段分流（Clash 中生成 `IP-CIDR,<cidr>,<proxy>,no-resolve`，`sing-box` 中生成 `ip_cidr` 规则）。
- `domains`：按域名后缀分流（Clash 中生成 `DOMAIN-SUFFIX,<domain>,<proxy>`，`sing-box` 中生成 `domain_suffix` 规则）。
- 未命中任何规则的流量默认走 `direct` 直连。

## 客户端使用与本地开发

### Web 管理控制台（开发模式）

```bash
cd web
pnpm install
pnpm dev
```

### 轻量化桌面端（Tauri v2 + `sing-box`）

前置依赖：
- Node.js >= 18、`pnpm`
- Rust 工具链（`cargo`）
- `sing-box` 可执行文件（桌面端按 `/opt/homebrew/bin/sing-box`、`/usr/local/bin/sing-box`、`PATH` 中 `sing-box` 的顺序查找）

```bash
cd desktop
pnpm install
pnpm tauri dev     # 本地开发调试
pnpm tauri build   # 打包 macOS (.dmg) / Windows (.msi / .exe)
```

桌面端运行模式对比：

| 模式 | 说明 |
| :--- | :--- |
| `proxy`（默认） | 在 `127.0.0.1:17890`（可配）启动 `mixed` 入站，自动设置 macOS（Wi-Fi / Ethernet）或 Windows 系统代理，停止或退出应用时自动恢复关闭 |
| `tun` | 在 `mixed` 入站基础上创建 `vpnmanage0` 虚拟网卡（地址 `172.19.0.1/30`，开启 `auto_route` 与 `sniff`），实现系统级透明分流 |

### Clash / Clash Verge 接入（无侵入扩展脚本）

已使用 Clash Verge 的用户无需关闭现有代理：
1. 调用 `POST /api/v1/me/clash-config`（或在控制台导出）获取生成的 Clash Verge 全局扩展脚本与 YAML 片段。
2. 在 Clash Verge 中打开 **订阅 -> 全局扩展脚本**，粘贴并保存即可在不覆盖原有机场/订阅配置的前提下叠加项目 VPN 节点与分流规则。

## 核心 REST API 概览

路由定义见 `server/internal/api/router.go`：

### 健康检查与认证

| 方法 | 路径 | 说明 |
| :--- | :--- | :--- |
| `GET` | `/healthz` | 服务健康检查 |
| `POST` | `/api/v1/auth/login` | 用户登录，签发 JWT 与代理会话令牌 |
| `POST` | `/api/v1/auth/logout` | 退出登录并即时断开当前会话的活跃隧道 |

### 当前用户与配置生成（需登录）

| 方法 | 路径 | 说明 |
| :--- | :--- | :--- |
| `GET` | `/api/v1/me` | 获取当前登录用户信息 |
| `GET` | `/api/v1/me/vpns` | 获取当前用户有权限访问的 VPN 节点列表 |
| `POST` | `/api/v1/me/singbox-config` | 动态生成 `sing-box` JSON 分流配置 |
| `POST` | `/api/v1/me/clash-config` | 动态生成 Clash YAML 片段与 Clash Verge 全局扩展脚本 |

### 外置 Agent

| 方法 | 路径 | 说明 |
| :--- | :--- | :--- |
| `POST` | `/api/v1/agent/heartbeat` | 使用 `X-Agent-Token` 请求头上报节点状态与代理地址 |

### 管理员接口（需 `admin` 角色）

| 分类 | 方法 | 路径 | 说明 |
| :--- | :--- | :--- | :--- |
| 用户与权限 | `GET` | `/api/v1/admin/users` | 用户列表 |
| 用户与权限 | `POST` | `/api/v1/admin/users` | 创建用户 |
| 用户与权限 | `PUT` | `/api/v1/admin/users/:id` | 更新用户信息或状态 |
| 用户与权限 | `PUT` | `/api/v1/admin/users/:id/permissions` | 设置用户的 VPN 授权（撤销权限会即时踢线） |
| VPN 节点 | `GET` | `/api/v1/admin/vpns` | VPN 节点列表 |
| VPN 节点 | `POST` | `/api/v1/admin/vpns` | 新增 VPN 节点 |
| VPN 节点 | `PUT` | `/api/v1/admin/vpns/:id` | 更新 VPN 节点配置与分流规则 |
| VPN 节点 | `DELETE` | `/api/v1/admin/vpns/:id` | 删除 VPN 节点 |
| VPN 节点 | `POST` | `/api/v1/admin/vpns/:id/start` | 启动或重建 Docker VPN 容器 |
| VPN 节点 | `POST` | `/api/v1/admin/vpns/:id/stop` | 停止 Docker VPN 容器 |
| VPN 节点 | `GET` | `/api/v1/admin/vpns/:id/logs` | 获取容器最近日志 |
| 审计日志 | `GET` | `/api/v1/admin/audit-logs` | 查询操作与流量审计日志 |

## 生产安全与排障建议

1. **替换默认密钥与密码**：
   - 使用 `openssl rand -hex 32` 分别生成 `JWT_SECRET` 与 `ENCRYPTION_KEY_HEX`，通过 `.env` 或密钥管理服务注入。
   - 首次登录 Web 后台后立即修改 `DEFAULT_ADMIN_PASS`（默认 `Admin@123456`）。
2. **启用传输加密**：跨公网访问 `:10800` 时，建议配置 `GATEWAY_TLS=true` 以及 `GATEWAY_TLS_CERT`、`GATEWAY_TLS_KEY`。
3. **生产数据库**：用户或节点规模较大时，建议将 `DB_DRIVER` 切换为 `postgres` 并配置对应的 `DB_DSN`。
4. **容器排障**：当 Docker 节点状态异常时，可通过 Web 控制台或 `GET /api/v1/admin/vpns/:id/logs` 查看容器最近日志，也可以在宿主机执行 `docker logs vpn-node-<id>` 排查。
5. **网络权限隔离**：外置 VM Agent 的 `:1080` 端口应通过防火墙仅放行给管控服务器（网关）IP，避免暴露到办公网或公网。
