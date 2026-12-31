# MeshGate 前端 UI 重构设计规范与交接文档

> **文档用途**：本文档是 MeshGate（多项目 VPN 统一管控平台）前端 UI 重设计的唯一交接说明，供其他 AI 编码模型 / 前端工程师据此完成 `web/`（Web 管理控制台）与 `desktop/`（Tauri 桌面客户端）的界面重构。
> **配套设计稿**：共 22 张高保真图（深色 11 + 浅色 11），链接见 [第 11 章 设计图索引](#11-设计图索引)。建议先通读本文档，再对照设计图逐页实现。
> **最后更新**：2026-12-31

---

## 0. 给重构模型的执行指令（务必先读）

1. **技术栈固定，不要更换框架**：两端均为 **Vue 3.5 `<script setup lang="ts">` + TypeScript + Vite + Tailwind CSS 3.4**；桌面端额外使用 **Tauri v2**。当前**没有**引入任何组件库、图表库、图标库，图标均为内联 SVG。重构应保持这一轻量化原则。
2. **先改设计令牌，再改组件，最后改页面**：所有颜色 / 字号 / 圆角 / 阴影 / 间距必须走 CSS 变量与 Tailwind 语义类，禁止在组件中硬编码色值（终端代码区等特例除外）。
3. **双主题都要实现**：沿用现有 `:root`（浅色，默认）+ `:root[data-theme="dark"]`（深色）机制与 `useTheme()` composable，主题切换需持久化（localStorage）。深色稿是本次视觉主稿，浅色稿用于日常办公场景，**两套都要交付且对比度达标**。
4. **只重构表现层，不改业务契约**：不得随意更改 `src/api.ts` 的接口路径、请求 / 响应字段与 `types/index.ts` 数据模型；新增的「运行总览」页若后端暂无聚合接口，按 [第 7 章](#7-数据模型与-api-映射) 的适配层 / Mock 方案处理，**禁止编造已存在的后端 API**。
5. **保持现有全部功能与交互不丢失**：登录、节点启停 / 日志 / 删除 / 新建、用户启停 / 授权（保存后即时踢线）、审计查询、桌面端 Proxy/TUN 切换、节点多选、Clash 脚本 / YAML / 订阅导出、一键写入 Verge、接入引导等，均须保留。
6. **视觉基准**：以第 11 章设计图为准；当设计图与本文档文字冲突时，**布局与信息结构以设计图为准，令牌数值以本文档第 3 章为准**。
7. **图标统一使用线性风格**（推荐 `lucide-vue-next`，或保持现有 Heroicons 风格内联 SVG），**严禁使用 emoji 充当图标**。
8. **交付前自查**：对照 [第 12 章 验收清单](#12-验收清单) 逐项检查，包括响应式、无障碍、`prefers-reduced-motion`、空 / 载 / 错状态。

---

## 1. 产品与系统概述

### 1.1 产品定位

**MeshGate（mesh-vpn-gate）** 是面向企业多项目场景的 **VPN 统一管控平台**：把 OpenVPN、WireGuard、OpenConnect（AnyConnect）、FortiClient、深信服 EasyConnect/aTrust、华为 SecoClient 等多种 VPN 集中运行在服务器 Docker 容器或外置虚拟机 Agent 中，通过**单端口统一鉴权转发网关**（默认 `:10800`，兼容 HTTP CONNECT 与 SOCKS5）对外提供接入，实现「一次登录、按权限分发、多项目并发分流」。

### 1.2 核心概念（界面文案需与之一致）

| 概念 | 说明 |
| --- | --- |
| 网关 Gateway | 统一鉴权转发入口，`主机:10800`，HTTP CONNECT / SOCKS5，可选 TLS；界面中常显示为 `gw.meshgate.local:10800` |
| VPN 节点 Node | 一个项目对应的 VPN 出口，含名称、项目代号 `project_code`、协议 `driver_type`、运行模式、路由规则、内部出口地址 |
| 协议类型 | `openvpn` / `wireguard` / `openconnect` / `fortivpn` / `easyconnect`；外置国产客户端通过 `external` 模式的 Agent 纳管（如 aTrust、SecoClient） |
| 运行模式 | `docker`（服务端容器，可启停、看日志）与 `external`（外置虚拟机 Agent，每 15s 心跳，无容器日志） |
| 路由规则 | `cidrs`（IP 网段，如 `10.20.0.0/16`）+ `domains`（域名后缀，如 `git.corp.local`）；未命中流量默认直连 |
| RBAC | 角色 `admin` / `user`；用户级节点授权与过期时间；**撤销权限或登出会立即断开活跃隧道（即时踢线）** |
| 会话 | 登录返回 `jwt`（管理 API）与 `session_token`（网关代理鉴权，密码格式 `<session_token>:<node_id>`） |
| 桌面端接入方式 | ① 外部 Clash / Clash Verge（全局扩展脚本，无侵入共存，推荐）；② 内置 sing-box（`proxy` 系统代理模式 / `tun` 虚拟网卡模式） |

### 1.3 两端形态

- **Web 管理控制台**（`web/`，Vue3 + Vite，Nginx 托管，默认 `:5173`）：仅管理员使用，负责节点、成员权限、审计，以及（本次新增）运行总览。
- **轻量化桌面客户端**（`desktop/`，Tauri v2 + Vue3 + sing-box，Windows / macOS）：普通成员使用，负责登录网关、选择授权节点、启动代理 / TUN、导出 Clash 配置。

### 1.4 现有源码结构（重构映射）

```
mesh-vpn-gate/
├── web/src/
│   ├── App.vue                     # 控制台壳：侧栏 + 顶栏 + 视图切换 + 全局弹窗
│   ├── api.ts                      # REST 客户端 + User/VPNNode/AuditLog/RouteRules 类型
│   ├── main.ts
│   ├── style.css                   # 全局工具类（panel/btn-/seg-/field/terminal/nav 等）
│   ├── styles/tokens.css           # ★ 双主题设计令牌（重构主要修改文件）
│   ├── types/index.ts
│   ├── composables/
│   │   ├── useTheme.ts             # 主题切换 + 持久化
│   │   ├── useToast.ts             # 全局提示
│   │   └── useConsoleStore.ts      # 数据加载与全部管理操作
│   ├── utils/format.ts             # 字节 / 时间 / 协议标签 / 状态格式化
│   ├── components/
│   │   ├── AppSidebar.vue          # 左侧导航 + 网关状态卡 + 用户区
│   │   ├── MetricsStrip.vue        # 顶部 4 项指标条（总览页 KPI 可复用/升级）
│   │   ├── BrandLogo.vue           # 盾牌网格 Logo（SVG）
│   │   ├── StatusBadge.vue         # 状态徽章
│   │   ├── ProtocolIcon.vue        # 协议图标
│   │   ├── BaseModal.vue / SlideDrawer.vue
│   │   └── modals/
│   │       ├── CreateVpnModal.vue
│   │       ├── CreateUserModal.vue
│   │       ├── PermissionModal.vue
│   │       └── NodeDetailDrawer.vue
│   └── views/
│       ├── LoginView.vue
│       ├── VpnNodesView.vue
│       ├── UsersView.vue
│       └── AuditsView.vue
└── desktop/src/
    ├── App.vue                     # 桌面壳：图标侧栏 + 顶栏 + 视图 + 弹窗
    ├── api（经 composables/useDesktopClient.ts）
    ├── styles/tokens.css           # 与 web 同源的令牌（需同步）
    ├── components/
    │   ├── GatewaySidebar.vue      # 76px 图标导航 + 连接开关
    │   ├── TopologyHeader.vue      # 顶部网关 / 在线数 / 主题 / 退出
    │   ├── BrandLogo.vue / StatusBadge.vue / ProtocolIcon.vue / BaseModal.vue
    │   └── modals/
    │       ├── NodeDetailModal.vue
    │       ├── ClashExportModal.vue
    │       └── GuideModal.vue
    └── views/
        ├── LoginView.vue
        ├── OverviewView.vue        # 连接总览（主连接卡 + 节点网格）
        └── AccessView.vue          # 网络接入（Clash/sing-box + 节点多选）
```

---

## 2. 设计目标与设计语言

### 2.1 设计概念：MeshGate「Mesh Ops」

企业级 **安全运维作战室（Security Operations Center）** 美学：精密、克制、可信、数据密集但层级清晰。视觉关键词：

- **网格 / 拓扑 / 盾牌**：品牌图形语言来自「mesh 网络 + 盾牌」，用于 Logo、登录品牌区、拓扑图与空状态。
- **精密数据感**：所有 IP、端口、时间、字节数、ID 使用等宽字体 + `tabular-nums`，数字右对齐 / 对齐小数点。
- **状态语义化**：绿色=健康 / 运行 / 成功，蓝色=主操作 / 信息，琥珀=警告 / 外置 / 即将到期，红色=危险 / 失败 / 拒绝，灰色=停止 / 禁用。
- **克制的光效**：仅连接成功的状态点与主开关允许柔和辉光 / 呼吸动画，禁止大面积霓虹、渐变滥用与重投影。
- **双主题同源**：深色为「作战室」主视觉，浅色为「日间办公」专业控制台；两者共用同一套结构、间距与组件，仅令牌不同。

### 2.2 总体布局原则

- **Web**：固定左侧导航（232px）+ 吸顶毛玻璃顶栏（约 56px）+ 内容区（`max-width: 1440px` 居中，内边距 20–28px，Bento 栅格间距 16px）。
- **桌面端**：macOS / Windows 原生窗口（最小建议 `1080×680`，设计稿比例 16:10），左侧 76px 图标栏 + 顶栏 + 滚动内容区 + 底部 28px 状态栏。
- **密度**：定位为高密度运维后台（参考密度 8/10）。表格行高紧凑（约 52–60px），控件高度 28 / 34 / 40 / 46px 四档。
- **栅格**：Bento 12 列；KPI 一行 4 卡；图表 + 侧栏常用 `2fr : 1fr`；卡片间距 16px，卡片内边距 16–20px。
- **一致性**：同类页面使用相同的页头（标题 + 主操作）、工具栏（搜索 + 筛选 + 视图切换）、表格、分页与空状态。

---

## 3. 设计令牌（Design Tokens）

> 实现方式：在 `web/src/styles/tokens.css` 与 `desktop/src/styles/tokens.css` 中维护同名 CSS 变量；Tailwind 配置通过 `colors` / `borderRadius` / `fontFamily` / `boxShadow` 映射这些变量。**下表给出目标值，变量名尽量沿用现有文件，减少迁移成本。**

### 3.1 字体排印

**字体族**

```css
--font-sans: "Inter", "IBM Plex Sans", -apple-system, BlinkMacSystemFont,
  "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", "Noto Sans SC", sans-serif;
--font-mono: "JetBrains Mono", "SF Mono", ui-monospace, SFMono-Regular, Menlo,
  Consolas, "Liberation Mono", monospace;
```

- 中文优先苹方 / 微软雅黑 / 思源黑体；数字与代码必须用 `--font-mono` 并加 `font-variant-numeric: tabular-nums`（现有 `.font-mono-code` 工具类可直接用）。
- 若部署环境无法访问 Google Fonts，**不要阻塞渲染**，直接使用系统字体栈；如引入 Web Font，需提供 `font-display: swap` 与完整回退。

**字号 / 字重 / 行高阶**

| Token | 字号 / 行高 | 字重 | 用途 |
| --- | --- | --- | --- |
| `--text-display` | 24–26px / 1.2 | 700 | KPI 大数字、桌面连接状态主数字（配合 mono） |
| `--text-title-lg` | 20px / 1.3 | 700 | 桌面页主标题、登录品牌大标题 |
| `--text-title` | 16–17px / 1.4 | 600 | Web 页头标题、弹窗标题 |
| `--text-card-title` | 13–14px / 1.4 | 600 | 卡片 / 表格面板标题 |
| `--text-body` | 13px / 1.55 | 400 | 正文、表格主文本（现有基准 13.5px 可保留） |
| `--text-sm` | 12px / 1.5 | 400/500 | 辅助说明、表单标签 |
| `--text-xs` | 11–11.5px / 1.5 | 400/500 | 表格次要信息、徽章、时间 |
| `--text-micro` | 10–10.5px / 1.4 | 600 | 分组标签、角标、micro 徽章（大写字母间距 0.06em） |

### 3.2 颜色 —— 浅色主题（默认，` :root `）

| 角色 | 变量（建议沿用） | 色值 |
| --- | --- | --- |
| 页面画布 | `--surface-canvas` | `#F4F6F9` |
| 侧边栏 / 表头 / 浅填充 | `--surface-sidebar` / `--surface-subtle` | `#F8FAFC` / `#F1F5F9` |
| 卡片 / 弹窗 | `--surface-panel` / `--surface-elevated` | `#FFFFFF` |
| 悬浮态 | `--surface-hover` | `rgba(15,23,42,0.035)` |
| 遮罩 | `--surface-overlay` | `rgba(15,23,42,0.42)` |
| 主文字 | `--ink-primary` | `#0F172A` |
| 次文字 | `--ink-secondary` | `#334155` |
| 弱文字 | `--ink-muted` / `--ink-subtle` | `#475569` / `#64748B` |
| 边框（弱 / 默认 / 强） | `--border-subtle/default/strong` | `rgba(15,23,42,.09)` / `.14` / `.24` |
| 主色 | `--intent-primary` | `#2563EB` |
| 主色 hover / 按下 | `--intent-primary-hover` | `#1D4ED8` |
| 主色浅底 / 描边 / 文字 | `--intent-primary-soft/border/text` | `rgba(37,99,235,.08)` / `rgba(37,99,235,.24)` / `#1D4ED8` |
| 品牌渐变 | `--gradient-brand` | `linear-gradient(135deg,#2563EB 0%,#0EA5E9 100%)` |
| 成功 | `--intent-success` / hover / text | `#059669` / `#047857` / `#047857` |
| 成功浅底 / 描边 | soft / border | `rgba(5,150,105,.10)` / `rgba(5,150,105,.26)` |
| 警告 | `--intent-warning` / text | `#D97706` / `#92400E`；soft `rgba(217,119,6,.10)`，border `rgba(217,119,6,.28)` |
| 危险 | `--intent-danger` / text | `#DC2626` / `#B91C1C`；soft `rgba(220,38,38,.07)`，border `rgba(220,38,38,.26)` |
| 信息青 / 紫（事件分类） | — | 青 `#0E7490`（底 `rgba(14,116,144,.10)`）；紫 `#6D28D9`（底 `rgba(109,40,217,.10)`） |
| 终端 / 代码区（**双主题均深色**） | `--surface-terminal` / `--surface-terminal-bar` | `#0F172A` / `#1E293B`；终端文字 `#CBD5E1`，弱 `#94A3B8` |
| 焦点环 | `--focus-ring` | `#2563EB` |

### 3.3 颜色 —— 深色主题（`[data-theme="dark"]`，视觉主稿）

| 角色 | 变量 | 色值 |
| --- | --- | --- |
| 页面画布 | `--surface-canvas` | `#0A0F1C`（可沿用现有 `#070B14`，二选一，建议采用稿值） |
| 侧边栏 | `--surface-sidebar` | `#0D1526` |
| 卡片 / 弹窗 elevated | `--surface-panel` / `--surface-elevated` | `#121B30` / `#151E30` |
| 浅填充 / 输入框 / 表头 | `--surface-subtle` / `--input-bg` | `#0C1426` |
| 悬浮态 | `--surface-hover` | `rgba(148,163,184,.06)` |
| 遮罩 | `--surface-overlay` | `rgba(2,6,23,.72)` |
| 主 / 次 / 弱文字 | `--ink-primary/secondary/muted` | `#EAF0FA` / `#CBD5E1` / `#8A98B5`（弱 `#5B6B88`） |
| 边框（弱 / 默认 / 强） | — | `rgba(148,163,184,.10)` / `.18` / `.30` |
| 主色 | `--intent-primary` | `#3B82F6`（hover `#2563EB`）；浅底 `rgba(59,130,246,.14)`，文字 `#93C5FD` |
| 品牌渐变 | `--gradient-brand` | `linear-gradient(135deg,#3B82F6 0%,#38BDF8 100%)` |
| 成功 | `--intent-success` / text | `#10B981` / `#6EE7B7`；soft `rgba(16,185,129,.12)`，border `rgba(16,185,129,.30)` |
| 警告 | `--intent-warning` / text | `#F59E0B` / `#FCD34D`；soft `rgba(245,158,11,.12)` |
| 危险（稿中偏玫瑰红，也可统一为 `#EF4444`） | `--intent-danger` / text | `#F43F5E` / `#FDA4AF`；soft `rgba(244,63,94,.12)` |
| 信息青 / 紫 | — | 青 `#22D3EE`；紫 `#A78BFA` |
| 终端 | `--surface-terminal` | `#0A0F1C`（标题栏 `#0D1526`） |
| 焦点环 | `--focus-ring` | `#38BDF8` |

> **图表 / 拓扑固定色板**（双主题通用，浅色下可适当加深）：蓝 `#3B82F6`、青 `#38BDF8`、绿 `#10B981`、紫 `#8B5CF6`、琥珀 `#F59E0B`、红 `#F43F5E`。面积图填充使用对应色 12%–16% 透明度渐变。

### 3.4 间距、圆角、阴影、层级、动效

**间距（4px 基准）**：`2 / 4 / 6 / 8 / 10 / 12 / 16 / 20 / 24 / 32`。卡片内边距 `16–20px`；卡片间距 `16px`；表单元间距 `14–16px`。

**圆角**：

| Token | 值 | 用途 |
| --- | --- | --- |
| `--radius-xs/sm/md` | 4 / 6 / 8px | 标签、小按钮、输入框、复选框 |
| `--radius-lg/xl` | 10 / 12px | 卡片、面板、表格容器（Web 卡片 12） |
| `--radius-2xl` | 14–16px | 桌面卡片、模态弹窗（桌面 14 / Web 弹窗 16） |
| 圆形 | `9999px` | 状态点、头像、开关、主连接按钮 |

**阴影**（浅色轻、深色更深，沿用现有变量）：

- 面板：`0 1px 2px rgba(15,23,42,.04), 0 1px 1px rgba(15,23,42,.02)`
- 弹窗：`0 24px 64px -16px rgba(15,23,42,.22)`（深色 `rgba(0,0,0,.7)`）
- 抽屉：`-12px 0 40px -12px rgba(15,23,42,.14)`
- 品牌主按钮允许极轻投影：`0 6px 16px -6px rgba(37,99,235,.45)`（深色可更强）。

**层级 z-index**：侧边栏 / 顶栏 `30`；移动端遮罩 `40`；抽屉 `45`；模态 `50`；Toast `60`；Tooltip `70`。

**动效**：

- 标准缓动 `cubic-bezier(0.2,0,0,1)`；常规交互 `140–200ms`；弹窗 / 抽屉进出场 `240–300ms`（淡入 + 轻微 `translateY(8px)→0` / 抽屉 `translateX`）。
- 状态呼吸点：`pulse-ring 2.2s ease-out infinite`（现有 `.status-dot-live`）。
- 卡片 hover：仅边框 / 阴影 / 背景微变，**禁止会引起布局位移的 scale**（设计系统反模式）。
- 必须支持 `@media (prefers-reduced-motion: reduce)`，降级为近乎无动画（现有 `style.css` 已实现，保留）。

---

## 4. 全局布局与导航规范

### 4.1 Web 控制台壳（对应设计图 D2/L2 及各列表页）

```
┌────────────┬──────────────────────────────────────────────┐
│ 侧边栏 232  │ 顶栏 sticky h≈56：页面标题/面包屑 · 全局搜索 · 刷新/主题/通知/头像 │
│            ├──────────────────────────────────────────────┤
│ Logo 区    │ 内容区 max-w-1440 px-6/7 py-5，Bento gap-4      │
│ 控制平面    │  ┌ KPI×4 ┐                                    │
│  ·总览     │  └───────┘                                    │
│  ·VPN节点  │  图表/拓扑 / 表格 / 时间线 等卡片              │
│  ·成员权限  │                                              │
│  ·审计日志  │                                              │
│            │                                              │
│ 网关状态卡  │                                              │
│ 用户区+退出 │                                              │
└────────────┴──────────────────────────────────────────────┘
```

- **侧边栏**（`.surface-sidebar`，宽 232px，`h-screen sticky top-0`，flex 纵向两端对齐，内边距 14px）：
  - 顶部：`BrandLogo`（30px）+ 「MeshGate」等宽 13.5px 600 + 副标题「管理控制台」11px 弱色。
  - 导航分组标签「控制平面」：10.5px、字距 `0.08em`、弱色。
  - 导航项：高 34–36px、圆角 8px、12.5px；线性图标 16px；右侧等宽角标（节点数 / 用户数 / 日志数）。选中态使用现有 `.nav-item-active`（浅蓝底 + 蓝文字 + 左侧 3px 指示条）。
  - 底部网关状态卡：白底 / 深面板小卡，绿色呼吸点 + 等宽 `Gateway :10800` + `LIVE` 徽章，副行 `HTTP CONNECT / SOCKS5`。
  - 用户区：首字母头像（32px 圆角 8，主色浅底）+ 显示名 + 等宽用户名；「退出登录」危险幽灵按钮（现有 `.btn-danger`）。
- **顶栏**（`.surface-header` 毛玻璃，`backdrop-filter: blur(10px)`）：左侧移动端汉堡按钮（`<lg` 显示，唤起抽屉式侧栏 + 遮罩）+ 页面标题（15–17px 600）与可选面包屑；右侧全局搜索框（宽约 320px，可仅在总览页放置）、刷新、主题切换（月亮 / 太阳）、通知铃铛（红点）、头像。
- **内容区**：`max-width: 1440px; margin: 0 auto; padding: 20–28px`；所有页面纵向 `space-y-4`。

### 4.2 桌面端壳（对应 D6/L6 等）

```
┌────────────────────────────────────────────────────────┐
│ macOS 标题栏（交通灯 + 居中 MeshGate）/ Windows 原生标题栏 │
├──────┬─────────────────────────────────────────────────┤
│ 76px │ 顶栏 TopologyHeader：标题 + 网关地址/TLS · 在线数 · 刷新/主题/退出 │
│ 图标 ├─────────────────────────────────────────────────┤
│ 导航  │ 滚动内容区 p-5：连接卡 / 节点网格 / 接入设置 …      │
│      │                                                 │
│ 头像  ├─────────────────────────────────────────────────┤
│      │ 底部状态栏 h≈28：sing-box 版本 · 运行时长 · 出口 · 端口 │
└──────┴─────────────────────────────────────────────────┘
```

- 左侧 76px 图标栏（`#0D1526` / 浅色 `#F8FAFC`）：顶部 Logo；中部纵向图标按钮（总览 / 节点接入 / 配置导出 / 设置，可按现有功能裁剪），选中态为浅蓝圆角底 + 左侧指示条；底部头像。
- 桌面端**不使用** Web 的 232px 文字侧栏；信息密度更低、圆角更大（卡片 14px、弹窗 16px），更接近消费级客户端。
- 窗口外背景仅用于设计稿展示（模糊深蓝 / 浅蓝灰渐变），**应用本身不需要绘制桌面壁纸**。

### 4.3 响应式断点

- `≥1280px`：Web 完整三栏 / Bento 多列；`1024–1279px`：KPI 2 列、图表与拓扑上下堆叠、表格横向滚动。
- `<1024px`（`lg` 以下）：Web 侧边栏变为抽屉（现有 `mobileOpen` 逻辑保留），KPI 2 列；`<640px`：KPI 1 列、顶栏搜索隐藏、表格容器横向滚动（**禁止整页横向滚动**，`body overflow-x: clip` 已设置）。
- 桌面端以窗口尺寸自适应为主，最小宽度 1080px；节点网格在窄窗降为 1–2 列。

---

## 5. 核心组件规范

> 优先复用并升级现有 `style.css` 工具类（`.panel` `.btn-primary/.btn-accent/.btn-ghost/.btn-danger` `.field-control` `.seg-track/.seg-item(-active)` `.nav-item(-active)` `.terminal-box` `.rule-chip` `.badge-agent` `.status-dot-live` `.font-mono-code`），保持类名兼容，减少模板改动。

### 5.1 按钮

| 类型 | 样式 | 用途 |
| --- | --- | --- |
| Primary | 品牌渐变或主色实底、白字、高 34（小 28 / 大 44–46）、圆角 8、600 字重；hover 加深 + 轻投影；active `translateY(1px)` | 登录、保存、新增、启动连接、复制内容 |
| Accent / Success | 成功色实底（深色 `#10B981`，浅色 `#059669`），深色主题文字可用 `#052e22`，浅色白字 | 一键写入 Verge、确认连接 |
| Ghost / Secondary | 透明底、1px 默认边框、次文字；hover 浅底 + 边框加深 | 刷新、取消、导出、日志、关闭 |
| Danger | 危险浅底 + 危险描边 + 危险文字（`.btn-danger`）；危险操作确认后执行 | 删除、停止节点、退出登录 |
| 文字按钮 | 无框、主色 / 危险色文字，hover 下划线或浅底 | 表格行内「授权 / 启动 / 停止 / 复制」 |
| 图标按钮 | 30–32px 方形、圆角 8、ghost 样式，含 `aria-label` | 关闭、更多 `⋯`、刷新、主题 |

- 所有可点击元素必须 `cursor: pointer`；禁用态 `opacity:.45` + `not-allowed`，且不响应点击。
- 按钮内图标与文字间距 6–8px；loading 时显示 spinner 并禁用（现有 `busy` / `writing` 状态）。

### 5.2 状态徽章与状态点

- **徽章**：inline-flex、高 20–22px、padding `1px 8px`、圆角 9999（或 6px）、10.5–11px、600 字重、浅底 + 同色描边 + 深色文字（浅色主题）/ 浅色文字（深色主题）。
  - 运行中 / 在线 / 成功 / HEALTHY：成功色 + 呼吸点；
  - 已停止 / 已禁用 / 离线：灰色（`#F1F5F9` 底 + `#64748B` 字）；
  - 警告 / 心跳延迟 / 即将到期 / 外置 Agent：琥珀色（沿用 `.badge-agent`）；
  - 失败 / 拒绝：危险色；
  - 管理员：蓝色；普通成员：灰色；事件类型用青 / 紫 / 蓝 / 灰多色分类。
- **状态点**：8–10px 圆点；在线使用 `.status-dot-live`（呼吸光环）；离线灰点；警告琥珀点。

### 5.3 卡片 / 面板 / KPI

- 面板：`.panel`（实底、1px 弱边框、圆角 12、轻阴影），内边距 16–20px；卡片标题行：13–14px 600 + 右侧操作区（分段控件 / 链接 / 图标）。
- **KPI 卡**（总览页）：顶部一行 11px 弱标签 + 右侧小线性图标；中部 22–26px 等宽 700 数字（主数字 + 灰色 `/ 总数`）；底部 10.5px 说明或同比趋势（成功 `▲ 12.4%` / 灰色说明）。四张卡等高，可带极轻图标底色块。

### 5.4 表单控件

- 输入框 / 选择器 / 文本域：`.field-control`，高 34（默认）/ 40–46（登录），`#F1F5F9` 填充（浅色）/ `#0C1426`（深色），1px 默认边框，圆角 8，padding `8px 12px`，12.5–13px；focus 主色边框 + `0 0 0 3px var(--intent-primary-soft)`（现有规范）；placeholder 弱色。
- **复选框**：16px 方形圆角 4，选中主色底 + 白色对勾（SVG），未选白底 / 透明 + 灰边框；授权列表使用整行可点击的卡片式 checkbox。
- **开关 Switch**：宽 40–44 × 高 22–24，圆角 9999；开启主色 / 成功色，圆点滑动 200ms；必须有 `role="switch"` 与 `aria-checked`（现有桌面主开关已实现）。
- **分段控件 Segmented**：`.seg-track` 容器 + `.seg-item(-active)`；选中项为面板底色 + 轻阴影（浅色）或主色渐变白字（设计稿中主要模式切换可用主色填充）；用于 全部/运行中/已停止、1H/24H/7D、Proxy/TUN、Clash/内置、Tab 切换。
- **日期选择**：原生 `input[type=date]` 配合令牌样式；「长期有效」开关与日期框联动（开启时禁用日期）。
- 表单错误：字段下方 11px 危险色文字 + 顶部错误 Alert；提交中禁用按钮。

### 5.5 表格

- 容器：白 / 深面板 + 圆角 12 + 边框，`overflow-x: auto`；表头 `#F8FAFC`（浅色）/ `#0C1426`（深色），11px、500、弱文字、大写可选；单元格 `12–13px`、padding `10–16px`、行分隔线 `rgba(15,23,42,.06)`；行 hover 用 `.row-hover` / `--surface-hover`。
- 列对齐：文本左对齐，数字 / IP / 端口 / 时间 / 流量**右对齐或等宽左对齐并使用 mono**；操作列右对齐，行内图标按钮组。
- 空状态：居中插图（线性 SVG / 网格盾牌）+ 13px 说明 + 主操作按钮；加载用骨架屏或表格内 spinner；分页栏：左侧「共 N 条」，右侧页码按钮（当前页主色实心）。
- 节点表格建议列：节点（协议图标 + 名称 + 项目代号 tag）/ 协议与运行（driver + 镜像或 Agent）/ 状态徽章 / 路由规则 chips（最多显示 2 个 + `+N`）/ 内部出口（mono）/ 流量（迷你双向条 + 数值）/ 操作（启停、日志、更多）。

### 5.6 模态、抽屉、终端、Toast

- **模态 BaseModal**：遮罩 `var(--surface-overlay)` + `backdrop-filter: blur(4px)`；弹窗 `.surface-dialog`，圆角 16，最大宽度按场景 `max-w-md(448)` / `max-w-2xl(672)` / 720–820；头部标题 + 副标题 + 关闭；内容区滚动；底部右对齐操作按钮组（主操作在最右）。支持 Esc 关闭、焦点陷阱（至少焦点移入与归还）、点击遮罩关闭（表单未保存时建议二次确认）。
- **抽屉 SlideDrawer**：右侧宽约 500–560px（现有 `--drawer-width:520px`），`.surface-drawer`，全高、内部区块滚动；用于节点详情（基础信息 / 路由规则 / 容器日志 / 危险操作）。
- **终端 Terminal**：`.terminal-box` 双主题均为深色（`#0F172A` / `#0A0F1C`），顶部 `.terminal-bar` 含红黄绿三点 + 标题（如 `docker logs vpn-node-1`），日志等宽 11–12px、行高 1.7；日志级别着色：info 灰 / 绿、warn 琥珀、error 红。**Clash 脚本 / YAML 代码块、Shell 代理变量同样使用深色代码区**，不受主题切换影响。
- **Toast / Alert**：成功（绿浅底）、错误（红浅底，可关闭）、警告（琥珀浅底，如一次性 Agent Token、即时踢线提示）；顶部或右下角浮动，自动消失（错误可手动关闭）。

### 5.7 数据可视化（总览页新增）

- **流量面积图**：纯 SVG 自绘（推荐，零依赖）或按需引入 `echarts`（`vue-echarts` 按需注册 LineChart / GridComponent / TooltipComponent）。双序列（上行蓝、下行绿），面积渐变 12–16% 透明，横向虚线网格，X 轴时间刻度（`00:00 / 04:00 / 08:00 / 12:00 / 16:00 / 20:00`），Y 轴自适应字节单位，hover tooltip 显示精确值。
- **迷你图 Sparkline / 流量条**：节点表格流量列使用 40–64px 宽 SVG 迷你折线或上下行双向细条。
- **VPN 网格拓扑**：推荐**纯 SVG + 绝对定位节点卡**实现静态拓扑（中心网关节点 → 4 个协议 / Agent 节点，贝塞尔曲线连线，节点带状态点与协议图标）；若需要拖拽 / 缩放交互再引入 `@vue-flow/core`。连线在浅色下用 `#93C5FD/#CBD5E1`，深色下用 `rgba(96,165,250,.45)`，可带流动虚线动画表示活跃隧道（尊重 reduced-motion）。
- **时间线**：最新审计事件使用左侧竖线 + 彩色圆点 + 事件文本 + 右侧 mono 时间，最多展示 5–6 条。

---

## 6. 逐页重构说明

> 每页给出：目标 / 布局结构 / 模块与字段 / 交互与状态 / 对应设计图（链接见第 11 章）。**所有文案使用简体中文**，技术名词保留英文。

### 6.1 Web · P0 登录页 `LoginView.vue`（图 D1 / L1）

- **布局**：全屏左右分栏（`lg` 以上 55% 品牌区 + 45% 表单区；移动端仅保留表单）。
- **品牌区**：浅色为浅蓝白渐变 `#EEF4FF→#F4F6F9` + 蓝色 mesh 拓扑连线与节点；深色为 `#0A0F1C` + 发光 mesh。中央盾牌网格 Logo（蓝青渐变、柔和投影）；主标题「一次登录，按权限分发，多项目并发分流」（深色主题白色 / 浅色 `#0F172A`，24–30px 700）；副标题「MeshGate 多项目 VPN 统一管控平台」；底部三特性：「多协议统一纳管」「单端口鉴权网关」「RBAC 即时踢线」（线性图标 + 12px 文字）。
- **表单卡**：宽约 400px，白 / `#121B30` 卡；标题「欢迎回来」+ 副标题「登录 MeshGate 管理控制台」；字段：用户名（用户图标，占位 `admin`）、密码（锁图标 + 显隐切换，占位密码圆点）；一行：记住我勾选（默认勾选）+ 右侧「忘记密码？」（仅样式，可链接到管理员重置说明）；主按钮「登录控制台」（品牌渐变，高 46）；底部默认账号提示条：信息图标 + mono `默认管理员 admin / Admin@123456`（提示首次登录修改）。
- **交互**：提交调用 `api.login`（带 `device_name:'Web Admin', platform:'web'`），loading 禁用；失败显示错误 Alert；右上角主题切换；登录成功由 `useConsoleStore.restoreSession` 进入控制台。

### 6.2 Web · P1 运行总览（**新增页**，图 D2 / L2）

> 现状：`App.vue` 只有 vpns/users/audits 三个 tab，`MetricsStrip` 是顶部指标条。本次新增 `DashboardView.vue` 并在侧边栏「控制平面」置顶「总览」（`ConsoleTab` 扩展 `'overview'`，默认选中）。

**布局（Bento 12 列，gap-4）**：

1. **KPI 行（4 卡，grid-cols-2 xl:grid-cols-4）**，复用并升级 `MetricsStrip` 数据：
   - 在线节点：`onlineVPNCount / totalVPNCount`（绿字 + 呼吸点，副文「容器与外置 Agent 合计」，可加「较昨日 +1」）；
   - 活跃成员：`activeUserCount / totalUserCount`（副文「已启用 RBAC 访问权限」）；
   - 今日拨号：`dialEventCount`（mono 大数字，趋势 `▲ 12.4%`）；
   - 累计流量：`formatBytes(totalTrafficBytes)`（副文 `↑ 上行 / ↓ 下行`）。
2. **第二行（`grid-cols-1 xl:grid-cols-3`，左 2 右 1）**：
   - 左卡「网关流量 · 近 24 小时」：右上分段 `1H / 24H / 7D`（前端切换时间范围，无接口时仅切换本地示例 / 聚合）；双序列面积图（上行蓝、下行绿）+ 图例 + 时间轴。
   - 右卡「VPN 网格拓扑」：中心 `GW :10800` 圆形节点（渐变 + 辉光），四条连线到外围节点卡：`OpenVPN · 项目A`、`WireGuard · 项目B`、`OpenConnect · 项目C`、`Agent · 项目D`，每卡协议图标 + 绿状态点；节点数据来自 `GET /admin/vpns`。
3. **第三行（左 2 右 1）**：
   - 左卡「节点实时状态」：紧凑表格（节点 / 协议 / 状态 / 出口 / 流量），数据同节点页，点击行跳转节点管理并打开抽屉。
   - 右卡「最新审计事件」：时间线 5–6 条，来自 `GET /admin/audit-logs` 最近记录，按 `event_type` 着色点，显示 `username` + 事件摘要 + mono 时间。
- **顶栏**：标题「运行总览」+ 面包屑「控制台 / 总览」；全局搜索框（可先做跳转过滤：输入后回车跳到对应管理页并带 query）；刷新按钮调用 `store.refreshAll()`。
- **数据说明（重要）**：KPI 与节点 / 事件列表均可由现有接口前端汇总（`listVPNs/listUsers/listAudits`）；**流量时序图与拓扑实时流量目前无专用后端接口**，按以下顺序实现：
  1. 优先在 `api.ts` 增加 `getTrafficSeries(range)` 适配方法，请求 `GET /admin/metrics/traffic?range=24h`（**若后端未实现会 404，需 catch 后降级**）；
  2. 降级方案：用审计日志中的 `bytes_up/bytes_down/created_at` 在前端按小时桶聚合；
  3. 再降级：使用明确标注的演示数据（仅开发环境），**不得在生产界面伪装成真实数据**。拓扑图节点状态直接用 `VPNNode.status`，连线活跃态可用节点 `status==='connected'` 推断。

### 6.3 Web · P2 VPN 节点管理 `VpnNodesView.vue` + `NodeDetailDrawer.vue` + `CreateVpnModal.vue`（图 D3 / L3）

- **页头工具行**：左侧搜索框（占位「搜索名称、代号或协议…」，按 `name/project_code/driver_type` 过滤）+ 状态分段「全部 N / 运行中 N / 已停止 N」+ 计数「显示 x / 共 y」；右侧「导出配置」ghost 按钮（可放置跳转 / 复制网关信息）与主按钮「新增节点」（加号）。
- **表格列**（见 5.5）：
  1. 节点：彩色协议图标 + 名称（600）+ 项目代号 mono tag（如 `PROJ-A`），`description` 可作 tooltip；
  2. 协议与运行：`driver_type` 标签 + 副行（docker 显示镜像 `vpn-manage/<driver>:latest`；external 显示「外置 Agent」+ `runtime_mode`）；
  3. 状态：徽章（`connected/running` 绿「运行中」、`stopped` 灰「已停止」、异常红 / 琥珀并展示 `last_error` tooltip；external 用 `last_heartbeat_at` 显示「心跳正常 / 心跳延迟」）；
  4. 路由规则：解析 `route_rules_json`（`parseRules`），先显示 2 个 chip（CIDR / DOMAIN 用不同前缀色），其余 `+N`，点击打开抽屉；
  5. 内部出口：mono `internal_proxy_addr`（如 `10.20.0.11:1080`）；
  6. 流量：迷你双向条 + `↑/↓` 字节（若审计无节点级汇总可显示 `—`）；
  7. 操作：启动 / 停止（调用 `startVPN/stopVPN`，带 loading 与确认）、日志（打开抽屉并拉取 `getVPNLogs`）、更多（删除，红色确认）。
- **详情抽屉**（宽 520）：头部协议图标 + 节点名 + `project_code` + 状态徽章 + 关闭；
  - 基础信息定义列表：驱动类型、运行模式（Docker 容器 / 外置 Agent）、内部出口、网关入口、创建时间、最近心跳、容器 ID（`container_id`，mono，可复制）；
  - 路由分流规则：CIDR 组与域名组分别以 chip 列出；
  - 容器日志：深色终端，标题栏 `docker logs vpn-node-<id>`，进入抽屉时拉取 `getVPNLogs(id)` 并支持刷新 / 自动滚动到底部；external 模式无日志时显示「外置 Agent 节点不提供容器日志，请在虚拟机侧查看 agent 输出」；
  - 底部操作：停止 / 启动节点、查看完整日志（可展开）、删除（红色，二次确认，删除后关闭抽屉）。
- **新建节点弹窗**（`CreateVpnModal`，宽约 640，分区表单）：
  - 基本信息：节点名称、项目代号（大写，如 `PROJ-A`）、描述；
  - 接入类型：驱动类型选择（openvpn / wireguard / openconnect / fortivpn / easyconnect，带协议图标与说明）+ 运行模式分段（Docker 容器 / 外置虚拟机 Agent）；
  - 配置内容：等宽 textarea（`.ovpn` / `wg0.conf` / `KEY=VALUE` 提示按驱动切换），支持上传配置文件填入（可选增强）；
  - 网络：内部代理地址（默认 `:1080` 相关占位）、路由规则编辑器（CIDR 与域名可动态增删的输入行 / 标签输入）；
  - 提交 `createVPN`；**external 模式成功后响应含 `agent_token`，必须弹出仅显示一次的 Token 提示条**（现有 `createdAgentToken` 逻辑保留），提供复制按钮与「我已保存」关闭。

### 6.4 Web · P3 成员权限 `UsersView.vue` + `PermissionModal.vue` + `CreateUserModal.vue`（图 D4 / L4）

- **页头**：标题「成员权限」；右侧「批量授权」ghost（可选，若后端无批量接口则先隐藏或置灰）+ 主按钮「新增成员」。
- **布局**：左 55% 成员列表面板 + 右 45% 权限分配面板（桌面端常驻；`<xl` 时权限面板改为模态 / 抽屉，复用 `PermissionModal`）。
- **成员表格 / 列表**：工具栏（搜索姓名 / 用户名；角色分段「全部 / 管理员 / 普通成员」；状态筛选）；列：成员（彩色首字母头像 + `display_name` + mono `username`）、角色徽章（admin 蓝「管理员」/ user 灰「普通成员」）、授权节点（`vpn_node_ids` 数量或「全部 N 个」，管理员显示全部）、有效期（`expires_at`，若模型暂无该字段则展示「永久」，即将到期琥珀色——**以后端字段为准，勿编造**）、状态开关（`updateUserStatus`，禁用需确认）、操作（「授权」打开右侧面板 / 模态、编辑、更多）。
- **权限分配面板**（选中某用户，如张伟）：
  - 标题「授权节点 · {display_name}」+ 副标题 `username`；
  - 琥珀警告条：「保存后撤销的权限将立即断开该成员的活跃隧道」（对应后端 `kicked_connections` 返回，保存成功后 Toast 提示「已保存，即时踢线 N 个会话」）；
  - 节点勾选列表：每行卡片式 checkbox（协议图标 + 节点名 + 项目 tag + 出口 mono），支持全选 / 清空；数据源 `listVPNs`，选中态由 `user.vpn_node_ids` 初始化；
  - 授权有效期：日期选择 + 「长期有效」开关（若后端支持 `expires_at`；否则隐藏日期区，仅保留节点授权）；
  - 底部「取消」+ 主按钮「保存授权」→ `setUserPermissions(id, ids)`。
- **新增成员弹窗**：用户名、初始密码（带强度提示与显隐）、显示名、角色选择（管理员 / 普通成员，管理员需二次确认提示）；提交 `createUser`。

### 6.5 Web · P4 审计日志 `AuditsView.vue`（图 D5 / L5）

- **顶部统计卡（4 个，可由当前列表 / 接口汇总）**：今日事件、成功操作、拦截 / 失败、当前活跃会话（活跃会话若无接口可显示 `—` 或由网关状态推断，**不要编造**）。
- **筛选栏（白卡）**：事件类型下拉（全部 / 登录认证 / 节点操作 / 权限变更 / 流量转发 / Agent 心跳；对应 `event_type`，具体枚举以后端为准，可先按现有 `AuditEventFilter`：`all/dial/login/admin_change` 扩展）、结果下拉（全部 / 成功 / 失败 / 拒绝）、时间范围（最近 24 小时 / 7 天 / 30 天）、搜索框（用户、目标地址、详情）、「重置筛选」。
  - 若 `GET /admin/audit-logs` 支持 query（`event_type/result/start/end/q/page`）则传参；不支持时在前端对已加载数据过滤，并在文档 / 代码注释标明。
- **日志表格列**：时间（mono `YYYY-MM-DD HH:mm:ss`）、用户（头像缩写 + `username`，系统事件显示 `system`）、事件类型彩色标签、详情（事件描述，可由 `event_type + vpn_name + target_addr` 组合的中文文案映射）、目标地址（mono `target_addr`，如 `git.corp.local:443`）、流量（`bytes_up/bytes_down` 经 `formatBytes`，`—` 表示无）、客户端 IP（mono `client_ip`）、结果徽章（成功绿 / 失败红 / 拒绝红）。
- **分页**：底部「显示 x–y / 共 N 条」+ 页码（接口分页或前端分页，保持现有数据量策略）；右上「导出 CSV」ghost 按钮（前端将当前筛选结果导出 CSV，需处理 BOM 与中文表头）。
- 日志详情可做行展开或抽屉展示完整原始字段（可选增强）。

### 6.6 桌面 · D0 登录页 `desktop/src/views/LoginView.vue`（图 D7 / L7）

- 窗口内居中卡片（宽约 440）：Logo + 「MeshGate」mono 标题 + 「轻量化桌面客户端」；
- 字段：网关地址（mono 输入，默认 `defaultServerUrl`，占位 `http://127.0.0.1:8080`），下方已保存网关 chips（`savedGateways`，点击填入，当前选中蓝描边）；用户名、密码（显隐）；「记住网关与账号」勾选 + 「接入指南」文字按钮（打开 `GuideModal`）；主按钮「登录并连接」（loading 用 `busy`）；底部安全说明「凭据经 AES-256-GCM 加密存储」。
- 错误显示 Alert；主题切换按钮保留。

### 6.7 桌面 · D1 连接总览 `OverviewView.vue`（图 D6 / L6）

- **顶栏**（`TopologyHeader`）：标题「连接总览」+ mono 网关信息 `网关 gw.meshgate.local:10800 · TLS 已启用`；右侧网关在线徽章（绿点 + 延迟 ms，来自心跳 / 健康检查）、刷新、主题、退出。
- **主连接控制卡**（成功时绿色描边 + 左侧 3px 绿竖条）：
  - 左：直径 104px 圆形主开关（绿色渐变 + 电源图标 + 柔和辉光 / 呼吸），点击触发 `toggleConnect`；
  - 中：状态标题（`已连接 · {节点/项目名}` / 「未连接」/「Clash 共存待命」）+ `HEALTHY/READY/STANDBY` 徽章；mono 信息行「本地监听 `127.0.0.1:{localPort}` ｜ Proxy 系统代理 / TUN 网卡 ｜ 延迟 28ms」；速率行 `↑ 1.2 MB/s  ↓ 12.4 MB/s` + 迷你实时折线（速率若无真实统计，可先展示 `—` 或基于内核统计适配，勿编造）；
  - 右：`Proxy 代理 / TUN 网卡` 分段（连接中禁用切换，对应 `tunnelMode`）+ 大号开关与「系统代理已自动设置 / TUN 虚拟网卡已创建」说明。
- **我的项目节点网格**（`grid-cols-1 md:grid-cols-2`，gap-3）：区块标题 + 「已选 N / 在线 M」+「管理」按钮（跳转 `AccessView`）；节点卡：协议图标、名称 + 项目 / 协议副行、右上状态点与「已连接 / 在线 / 已停止」、底部 mono 出口与延迟；选中卡蓝色 / 绿色描边 + 右上勾选圆标；外置 Agent 加琥珀「外置」标签；点击卡片打开 `NodeDetailModal`。
- **分流规则摘要条**：分流图标 + 「分流规则：N 条 CIDR · M 个域名后缀 · 未命中流量直连」+ 前两个规则 chip + 「查看规则」（跳转接入页或打开详情）。
- **底部状态栏**（新增，h≈28，mono 11px）：`sing-box core v1.11.0 · 运行时长 HH:mm:ss · 出口 <addr>`（版本 / 时长可由 Tauri 命令 / 连接状态适配，取不到则隐藏对应段）。

### 6.8 桌面 · D2 网络接入 `AccessView.vue`（图 D8 / L8）

- 页头：「网络接入」+ 右侧「接入引导」按钮（`open-guide`）。
- **接入方式面板**：
  - 分段「外部 Clash（推荐共存）」/「内置 sing-box」（`accessMethod`）。
  - **Clash 模式**：标题「Clash Verge 全局扩展脚本」+ `Ready` 徽章 + 说明；右侧「配置与脚本」（打开 `ClashExportModal`）与主按钮「一键导入 Clash」（`importToClash`，通过 Tauri 唤起 `clash://` 或写入）；下方两小卡：①「sing-box JSON 配置」说明 + 「切换内置」；②深色终端样式 Shell 变量 `export http_proxy=http://127.0.0.1:{localPort} https_proxy=...` + 复制按钮（`copyShellProxy`，复制后「已复制」）。
  - **内置模式**：本地监听状态行（绿点 + `127.0.0.1:{port}`）+ Proxy/TUN 分段 + 连接按钮；显示所选节点与分流规则摘要。
- **节点选择列表面板**：工具栏（搜索、状态分段「全部 / 在线 / 已停止」、「全选在线」`selectAllOnline`、「清空」`clearSelection`）；每行复选框 + 协议图标 + 名称 / 项目 / 协议 + 规则 chip + 出口 mono + 延迟 + 状态；点击行切换 `toggleNodeSelection`；已停止节点禁用勾选。
- **底部固定连接操作栏**（白底 / 深面板 + 顶边框）：左侧状态「已选 N 个节点 · 本地端口 127.0.0.1:{port}」；中间 Proxy/TUN 小分段；右侧主按钮「启动连接 / 断开连接」（`toggleConnect`，忙碌时 spinner）。

### 6.9 桌面 · D3 节点详情弹窗 `NodeDetailModal.vue`（图 D10 / L10）

- 宽约 480；头部协议图标 + 节点名 + `driverLabel` 副标题 + 关闭；
- 状态行：「当前状态」+ 徽章（在线可连接 / 已停止，带呼吸点）；
- 2 列信息网格：内部出口、网关入口、延迟（绿）、运行模式（Docker 容器 / 外置 Agent）；
- 「接管路由规则」chip 组（`parseRules(route_rules_json)`，空则「未配置规则」）；
- 蓝色信息提示条：「该节点流量经统一网关鉴权后转发，未命中规则的流量默认直连。」；
- 底部：左「最近心跳 x 秒前」（external），右「关闭」+ 主按钮「导出 Clash 配置」（`export` → 打开 `ClashExportModal` 并带 `nodeId`）。

### 6.10 桌面 · D4 Clash 导入与脚本弹窗 `ClashExportModal.vue`（图 D9 / L9）

- 宽约 820；标题 + 副标题「支持一键唤起 Clash 导入订阅，或写入 Clash Verge 全局扩展脚本实现无侵入共存」。
- **订阅链接条**（浅蓝底 / 蓝边框）：标签「订阅链接（支持自动更新）」+ mono URL（`subscribeUrl`，来自 `buildSubscribeUrl()`）+「复制链接」（`copySub`）+「唤起导入」（`import`）。
- **Tab 分段**：「Clash Verge 扩展脚本（共存推荐）」/「完整 YAML 订阅」（`tab`）。
- **代码预览区（始终深色终端）**：顶部文件名栏（`meshgate-verge-script.js` / `meshgate-config.yaml` + 三点），`<pre>` 展示 `vergeScript` 或 `fullYaml`，等宽 11–11.5px、行高 1.7、语法着色（可简单按关键字 / 字符串 / 注释着色，或用轻量高亮），支持滚动与换行。
- **底部栏**：左侧提示（Verge：「写入后在 Clash Verge 重载配置即可生效」；YAML：「也可下载 YAML 文件直接拖入客户端」）；右侧「一键写入 Verge」（仅 Tauri 且 Verge tab 显示，`write` + `writing` loading，成功后 Toast）、「下载文件」（`download(mode)`）、主按钮「复制内容」（`copyContent`，复制后「已复制」）。

### 6.11 桌面 · D5 接入引导弹窗 `GuideModal.vue`（图 D11 / L11）

- 宽约 560；标题「接入引导」+ 副标题「两种接入方式，按你的使用习惯选择，退出客户端都会自动恢复系统网络」。
- **步骤卡 1（推荐，蓝色强调）**：数字 1 + 标题「平时开着 Clash（推荐）」+ 绿色「无侵入共存」徽章；说明文案（选择「外部 Clash」→「一键导入 Clash」；或「配置与脚本」写入 Verge 全局扩展脚本，与原有机场共存）；标签「外部 Clash / 一键导入订阅 / Verge 扩展脚本」；右侧线性插画（Clash 窗口 + 节点 + 盾牌）。
- **步骤卡 2（普通灰卡）**：数字 2 +「未安装 Clash」；说明（切换「内置 sing-box」，选择「系统代理」或「TUN 网卡」后「连接内核」，退出自动恢复）；标签「内置 sing-box / Proxy · TUN / 退出自动恢复」；右侧插画（盾牌 + 电源 + 网卡）。
- 底部：左「遇到问题请联系企业 IT 管理员」，右主按钮「知道了」（关闭）。

---

## 7. 数据模型与 API 映射

### 7.1 现有 TypeScript 模型（`web/src/api.ts`，桌面端同名结构）

```ts
interface User {
  id: number
  username: string
  display_name: string
  role: 'admin' | 'user'
  status: 'active' | 'disabled'
  vpn_node_ids?: number[]
  created_at: string
  // 若后端支持授权有效期，可扩展 expires_at?: string | null
}

interface RouteRules { cidrs: string[]; domains: string[] }

interface VPNNode {
  id: number
  name: string
  project_code: string
  description: string
  driver_type: string                 // openvpn | wireguard | openconnect | fortivpn | easyconnect
  runtime_mode: 'docker' | 'external'
  container_id: string
  internal_proxy_addr: string
  route_rules_json: string           // JSON.stringify(RouteRules)
  status: string                      // connected/running/stopped/error/...
  last_error: string
  last_heartbeat_at?: string
}

interface AuditLog {
  id: number
  user_id: number
  username: string
  vpn_node_id: number
  vpn_name: string
  event_type: string
  target_addr: string
  bytes_up: number
  bytes_down: number
  client_ip: string
  created_at: string
}
```

### 7.2 接口清单（前缀 `/api/v1`，JWT 走 `Authorization: Bearer <jwt>`）

| 方法 | 路径 | 用途 / 对应界面 |
| --- | --- | --- |
| POST | `/auth/login` | 登录，返回 `{ jwt, session_token, user }`（Web 带 `device_name/platform`） |
| POST | `/auth/logout` | 登出并踢线 |
| GET | `/me` | 当前用户 |
| GET | `/me/vpns` | 桌面端：我有权限的节点 |
| POST | `/me/singbox-config` | 生成 sing-box JSON（桌面） |
| POST | `/me/clash-config` | 生成 Clash YAML 片段 / Verge 脚本 / 订阅 URL（桌面） |
| GET | `/admin/users` | 成员列表（Web） |
| POST | `/admin/users` | 新建成员 |
| PUT | `/admin/users/:id` | 更新状态等 |
| PUT | `/admin/users/:id/permissions` | 保存节点授权，返回 `{ ok, kicked_connections }`（即时踢线） |
| GET | `/admin/vpns` | 节点列表（Web 总览 / 节点页 / 授权面板） |
| POST | `/admin/vpns` | 新建节点，external 返回 `agent_token`（仅一次） |
| PUT | `/admin/vpns/:id` | 更新节点 |
| DELETE | `/admin/vpns/:id` | 删除节点 |
| POST | `/admin/vpns/:id/start` `/stop` | 启停容器 |
| GET | `/admin/vpns/:id/logs` | 容器日志 |
| GET | `/admin/audit-logs` | 审计日志（支持的筛选参数以后端为准） |
| POST | `/agent/heartbeat` | 外置 Agent 心跳（Agent 端，前端不调用） |
| GET | `/healthz` | 健康检查（登录页 / 侧栏网关状态） |

> 桌面端网关代理鉴权使用 `username` + 密码 `<session_token>:<node_id>`，与本重构的界面展示无直接关系，但在「网关信息 / 接入指引」中不要泄露完整 session token。

### 7.3 格式化工具（`utils/format.ts`，复用并补充）

- `formatBytes(n)`：B/KB/MB/GB/TB（二进制或十进制需与现有实现保持一致）。
- `driverLabel(type)`：协议中文标签（OpenVPN / WireGuard / OpenConnect / FortiVPN / EasyConnect）。
- `parseRules(json)`：安全解析 `route_rules_json` 为字符串数组（合并 CIDR 与域名，注意分别渲染分组）。
- `statusText/statusVariant`：节点状态 → 中文文案与徽章变体。
- `userInitial(user)`：头像首字母。
- 建议新增：`formatDateTime(iso)`（`YYYY-MM-DD HH:mm:ss`，本地时区）、`formatDuration(sec)`（运行时长）、`timeAgo(iso)`（「x 秒前 / x 分钟前」，用于心跳）。

---

## 8. 技术落地指引

### 8.1 Tailwind 与令牌接入

- `tailwind.config.js` 中扩展 `colors`（映射 `var(--intent-*)`、`var(--surface-*)`、`var(--ink-*)`）、`fontFamily.sans/mono`、`borderRadius`、`boxShadow`、`keyframes`（`pulse-ring`、`fade-in`、`slide-in-right`）。
- 优先在 `tokens.css` 改值，模板中使用现有语义类与 Tailwind 任意值（如 `bg-[var(--surface-panel)]`），避免在组件内散落硬编码色值。
- 同步 `web/src/styles/tokens.css` 与 `desktop/src/styles/tokens.css`（两份目前同源，重构后建议抽取共享片段或保持手工同步，注释标明「与 web 保持一致」）。

### 8.2 建议的组件目录（在现有基础上增量）

```
web/src/components/
├── layout/AppSidebar.vue  TopBar.vue  PageHeader.vue
├── ui/                    # 基础组件（建议新增，逐步替换内联写法）
│   ├── Button.vue  Badge.vue  Card.vue  Input.vue  Select.vue
│   ├── Checkbox.vue  Switch.vue  SegmentedControl.vue  Modal.vue
│   ├── Drawer.vue  Table.vue  Pagination.vue  EmptyState.vue
│   ├── Spinner.vue  Toast.vue  TerminalBlock.vue  StatCard.vue
│   ├── StatusDot.vue  ProtocolIcon.vue（已有，迁移）
├── dashboard/             # 新增总览专用
│   ├── KpiCard.vue  TrafficChart.vue  MeshTopology.vue
│   ├── NodeStatusTable.vue  AuditTimeline.vue
└── modals/ ...（保留）
```

桌面端 `desktop/src/components/` 同样建立 `ui/` 与 `access/`、`connection/` 目录；复用 web 的令牌与组件设计，但因形态不同可独立实现（不建议跨工程直接引用 Vue 组件）。

### 8.3 图表 / 拓扑 / 图标选型

- **图标**：推荐安装 `lucide-vue-next`（线性、与设计稿一致、按需引入）；若希望零新依赖，继续使用现有内联 Heroicons 风格 SVG，**全项目保持同一套描边宽度（1.75–2px）与尺寸（14/16/18/20）**。
- **图表**：优先纯 SVG 自绘面积图与 sparkline（包体小、主题随 CSS 变量）；若需要 tooltip / 缩放，再引入 `echarts` + `vue-echarts` 按需模块。
- **拓扑**：静态展示用 SVG + 绝对定位；需要交互再用 `@vue-flow/core`。
- **不建议**引入 Element Plus / Ant Design Vue 等重型组件库，以免破坏定制视觉与包体；如确需，仅可在 `ui/` 层封装后按需使用，且必须通过令牌主题化。

### 8.4 主题与持久化

- 沿用 `useTheme.ts`：在 `<html>` 上切换 `data-theme="dark|light"`，localStorage 键沿用现有实现；默认主题建议保持**浅色**（与现有 `:root` 一致），但在登录页 / 空状态可展示深色品牌视觉。
- 主题切换需即时作用于所有组件与图表（图表颜色从 CSS 变量读取或监听 `data-theme` 变化重绘）。
- 终端代码区颜色不随主题变化（始终深色），这是刻意设计。

### 8.5 状态管理与数据

- Web 继续使用 `useConsoleStore`（组合式 store，无需引入 Pinia 也可；若团队偏好可迁移 Pinia，但非必须）。
- 桌面端继续使用 `useDesktopClient`，其中封装 Tauri 命令（启动 sing-box、写入 Verge、打开 Clash、系统代理设置）与 HTTP 配置拉取；UI 重构不得改动这些 IPC / 内核逻辑。
- 所有异步操作具备：loading（按钮 spinner / 骨架屏）、错误 Toast / Alert、成功 Toast；危险操作（删除、停止、禁用、保存授权）需要确认或明确的后果提示（尤其是「即时踢线」）。

---

## 9. 无障碍、响应式与性能

- **无障碍（a11y）**：
  - 所有交互元素可键盘到达，`:focus-visible` 使用 2px 焦点环 + 2px offset（现有全局样式已具备）；
  - 图标按钮必须有 `aria-label`；开关用 `role="switch"` + `aria-checked`；模态有 `role="dialog" aria-modal="true"` 与标题关联；
  - 颜色不作为唯一信息载体（状态同时用文字 / 图标 / 形状表达）；正文与背景对比度 ≥ 4.5:1（大号文字 ≥ 3:1）；
  - 表单控件有关联 `<label>`，错误用 `aria-describedby` / `aria-live` 提示。
- **响应式**：覆盖 375 / 768 / 1024 / 1440 宽度；移动端 Web 侧栏抽屉化、表格横向滚动且不撑破布局；桌面端最小窗口 1080×680。
- **动效**：尊重 `prefers-reduced-motion`；避免布局位移型 hover；动画仅用于状态反馈与进出场。
- **性能**：表格 / 日志长列表考虑虚拟滚动或分页；图表按需渲染；SVG 图标按需引入；首屏不加载无关页面代码（可用路由 / 组件动态 import，当前为单页 tab 切换，可对视图做 `defineAsyncComponent`）。
- **文案**：统一简体中文术语（节点、成员、授权、审计、网关、隧道、分流、心跳、踢线）；技术字段（IP、端口、JSON、YAML、CIDR、DOMAIN、TLS、SOCKS5、TUN、Proxy）保留原文。

---

## 10. 建议的实施顺序（供排期参考）

1. **令牌与基础组件**：同步双主题 `tokens.css`，落地 `Button/Badge/Card/Input/Select/Checkbox/Switch/Segmented/Modal/Drawer/Table/EmptyState/Toast/TerminalBlock`，并在一个示例页验证双主题。
2. **Web 框架壳**：`AppSidebar` + `TopBar` + 响应式抽屉 + 网关状态卡 / 用户区。
3. **Web 登录页**（P0）。
4. **Web 运行总览**（P1，含 KPI、图表适配层、拓扑、事件时间线）。
5. **Web 节点管理 + 详情抽屉 + 新建弹窗**（P2）。
6. **Web 成员权限 + 授权面板 + 新建用户**（P3）。
7. **Web 审计日志 + 筛选 + 导出**（P4）。
8. **桌面端**：令牌同步 → 登录（D0）→ 总览（D1）→ 接入（D2）→ 三个弹窗（D3–D5）→ 底部状态栏。
9. **走查**：双主题、响应式、a11y、空 / 载 / 错状态、`prefers-reduced-motion`、构建（`vue-tsc --noEmit && vite build`）与桌面端 `pnpm tauri dev` 联调。

---

## 11. 设计图索引

> 以下为本次产出的高保真设计稿（深色为主视觉、浅色为日间主题）。链接为图片直链，可直接在浏览器打开或提供给视觉模型参考；若链接失效，可按「页面 + 主题」重新生成。建议重构时将对应图片作为视觉对照。

### 11.1 Web 管理控制台

| 页面 | 深色稿 | 浅色稿 |
| --- | --- | --- |
| P0 登录 | https://aka.doubaocdn.com/s/b2492JmXpd | https://aka.doubaocdn.com/s/SOYOFZSC4i |
| P1 运行总览（新增） | https://aka.doubaocdn.com/s/M5bKVDBUYo | https://aka.doubaocdn.com/s/s9V1OZF1U0 |
| P2 VPN 节点管理 + 详情抽屉 | https://aka.doubaocdn.com/s/MXS89UXgHR | https://aka.doubaocdn.com/s/FzlXajgPow |
| P3 成员权限 + 授权面板 | https://aka.doubaocdn.com/s/FvBQaWPVNm | https://aka.doubaocdn.com/s/VoP82hvgUe |
| P4 审计日志 | https://aka.doubaocdn.com/s/KCuPTiw2lC | https://aka.doubaocdn.com/s/QZCtQ6bEkv |

**深色预览**

![Web 登录-深色](https://aka.doubaocdn.com/s/b2492JmXpd)

![Web 运行总览-深色](https://aka.doubaocdn.com/s/M5bKVDBUYo)

![Web 节点管理-深色](https://aka.doubaocdn.com/s/MXS89UXgHR)

![Web 成员权限-深色](https://aka.doubaocdn.com/s/FvBQaWPVNm)

![Web 审计日志-深色](https://aka.doubaocdn.com/s/KCuPTiw2lC)

**浅色预览**

![Web 登录-浅色](https://aka.doubaocdn.com/s/SOYOFZSC4i)

![Web 运行总览-浅色](https://aka.doubaocdn.com/s/s9V1OZF1U0)

![Web 节点管理-浅色](https://aka.doubaocdn.com/s/FzlXajgPow)

![Web 成员权限-浅色](https://aka.doubaocdn.com/s/VoP82hvgUe)

![Web 审计日志-浅色](https://aka.doubaocdn.com/s/QZCtQ6bEkv)

### 11.2 桌面客户端（Tauri）

| 页面 / 弹窗 | 深色稿 | 浅色稿 |
| --- | --- | --- |
| D1 连接总览 | https://aka.doubaocdn.com/s/I8oefI7ufp | https://aka.doubaocdn.com/s/NVnIZYsxjT |
| D0 登录 | https://aka.doubaocdn.com/s/vLD9duvmUz | https://aka.doubaocdn.com/s/rjYC8Gdhq2 |
| D2 网络接入 | https://aka.doubaocdn.com/s/HlL9UuByz6 | https://aka.doubaocdn.com/s/pvKvtBvQNI |
| D4 Clash 导入与脚本 | https://aka.doubaocdn.com/s/Dy0rABtnPO | https://aka.doubaocdn.com/s/afwwGzyVq4 |
| D3 节点详情 | https://aka.doubaocdn.com/s/QRgAgKDvvq | https://aka.doubaocdn.com/s/Sb1CUTV3zv |
| D5 接入引导 | https://aka.doubaocdn.com/s/2Ucrc3pJwC | https://aka.doubaocdn.com/s/qzfVts1DS0 |

**深色预览**

![桌面总览-深色](https://aka.doubaocdn.com/s/I8oefI7ufp)

![桌面登录-深色](https://aka.doubaocdn.com/s/vLD9duvmUz)

![桌面接入-深色](https://aka.doubaocdn.com/s/HlL9UuByz6)

![Clash 弹窗-深色](https://aka.doubaocdn.com/s/Dy0rABtnPO)

![节点详情-深色](https://aka.doubaocdn.com/s/QRgAgKDvvq)

![接入引导-深色](https://aka.doubaocdn.com/s/2Ucrc3pJwC)

**浅色预览**

![桌面总览-浅色](https://aka.doubaocdn.com/s/NVnIZYsxjT)

![桌面登录-浅色](https://aka.doubaocdn.com/s/rjYC8Gdhq2)

![桌面接入-浅色](https://aka.doubaocdn.com/s/pvKvtBvQNI)

![Clash 弹窗-浅色](https://aka.doubaocdn.com/s/afwwGzyVq4)

![节点详情-浅色](https://aka.doubaocdn.com/s/Sb1CUTV3zv)

![接入引导-浅色](https://aka.doubaocdn.com/s/qzfVts1DS0)

---

## 12. 验收清单

**视觉与主题**

- [ ] 深色 / 浅色两套主题均可切换并持久化，刷新后保持；所有页面无深色残留块（终端代码区除外）。
- [ ] 颜色、字号、圆角、阴影、间距全部来自令牌 / Tailwind 语义类，无硬编码色值（特例除外）。
- [ ] 字体层级与等宽数字符合规范；IP / 端口 / 时间 / 字节 / ID 均使用 mono + tabular-nums。
- [ ] 状态色语义统一（绿成功 / 蓝主操作 / 琥珀警告 / 红危险 / 灰停用），徽章为浅底深字（浅色）/ 深底浅字（深色）。
- [ ] 图标全部为统一线性 SVG（或 lucide），无 emoji；无水印、无伪文字。

**布局与页面**

- [ ] Web 侧栏 232px、顶栏吸顶毛玻璃、内容 max-w-1440、Bento 间距 16px；移动端侧栏抽屉化、表格横向滚动、无整页横向滚动。
- [ ] 桌面端 76px 图标栏、标题栏、内容区、底部状态栏齐全；节点网格与连接卡符合设计稿。
- [ ] 11 个界面 / 弹窗全部实现：Web 登录 / 总览 / 节点 / 成员 / 审计；桌面登录 / 总览 / 接入 / 节点详情 / Clash 导出 / 引导。
- [ ] 新增「运行总览」包含 KPI、流量图、拓扑、节点状态、审计时间线；无后端接口的图表有降级 / 适配方案，未伪造数据。

**功能与交互**

- [ ] 登录 / 登出 / 会话恢复、主题切换、刷新、Toast / Alert 正常。
- [ ] 节点：搜索、状态筛选、新建（含 external Agent Token 仅显示一次）、启停、日志终端、删除确认、详情抽屉。
- [ ] 成员：新建、状态开关、授权勾选与保存，保存成功提示即时踢线数量。
- [ ] 审计：筛选 / 分页 / CSV 导出（如实现）、事件类型与结果徽章正确。
- [ ] 桌面：Proxy/TUN 切换（连接中禁用）、节点多选 / 全选在线 / 清空、连接 / 断开、Shell 变量复制、Clash 订阅 / 脚本 / YAML 复制 / 下载 / 一键写入 Verge、引导弹窗。
- [ ] 所有异步操作有 loading / 空 / 错误状态；危险操作有确认或后果提示；按钮禁用态正确。

**质量与无障碍**

- [ ] `pnpm build`（含 `vue-tsc --noEmit`）通过；桌面端 `pnpm tauri dev` 可运行且 IPC / 内核逻辑未被破坏。
- [ ] 键盘可达、焦点环可见、图标按钮有 aria-label、开关 / 弹窗语义正确、对比度达标。
- [ ] 支持 `prefers-reduced-motion`；弹窗 / 抽屉进出场与呼吸动画降级正常。
- [ ] 375 / 768 / 1024 / 1440 宽度与桌面 1080×680 下无布局破损、无内容被固定栏遮挡。

---

## 13. 附录：重构时的注意事项

1. **不要重写后端与网关**：本次仅重构 `web/` 与 `desktop/` 的表现层；`server/`、`agent/`、`vpn-images/` 不在范围内。
2. **保留现有 class 兼容**：`style.css` 中的 `.panel/.btn-*/.field-control/.seg-*/.nav-item*/.terminal-box/.rule-chip/.badge-agent/.status-dot-live` 已被大量模板使用，重构时优先扩展而非直接删除，避免一次性破坏。
3. **两份 tokens 同步**：`web/src/styles/tokens.css` 与 `desktop/src/styles/tokens.css` 同源，任何令牌变更需双向同步（或后续抽取为共享包）。
4. **设计稿为 AI 生成的视觉参考**：其中的示例数据（人名、IP、流量、时间）均为演示内容，实现时必须绑定真实接口数据；设计稿中可能存在个别文字 / 细节偏差，以本文档与真实代码字段为准。
5. **默认管理员**：`admin / Admin@123456`（仅开发 / 首次初始化，生产须改密），不要在界面中作为真实凭据预填到输入框，仅作提示条展示。
6. **安全**：不得在前端日志、URL、截图中暴露完整 `session_token`、JWT、加密密钥与 Agent Token（Agent Token 仅在创建成功时展示一次）。

---

*文档结束。如对某一页面的布局或组件细节有疑问，以第 11 章对应设计图为准，并结合现有源码 `web/src` 与 `desktop/src` 中的真实实现进行对齐。*
