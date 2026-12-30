package model

import (
	"time"
)

const (
	RoleAdmin = "admin"
	RoleUser  = "user"

	UserStatusActive   = "active"
	UserStatusDisabled = "disabled"

	RuntimeDocker   = "docker"
	RuntimeExternal = "external"

	DriverOpenVPN       = "openvpn"
	DriverWireGuard     = "wireguard"
	DriverOpenConnect   = "openconnect"
	DriverFortiVPN      = "fortivpn"
	DriverEasyConnect   = "easyconnect"
	DriverExternalAgent = "external_agent"

	NodeStatusStopped    = "stopped"
	NodeStatusStarting   = "starting"
	NodeStatusConnected  = "connected"
	NodeStatusError      = "error"
	NodeStatusWaiting2FA = "waiting_2fa"
)

// User 平台账号表（支持 Admin 与普通成员）
type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"size:64;uniqueIndex;not null" json:"username"`
	PasswordHash string    `gorm:"size:255;not null" json:"-"`
	DisplayName  string    `gorm:"size:128" json:"display_name"`
	Role         string    `gorm:"size:16;default:user;not null" json:"role"`
	Status       string    `gorm:"size:16;default:active;not null" json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// VPNNode VPN 环境实例（Docker 容器或外置 VM Agent 节点）
type VPNNode struct {
	ID                uint       `gorm:"primaryKey" json:"id"`
	Name              string     `gorm:"size:128;not null" json:"name"`
	ProjectCode       string     `gorm:"size:64;index" json:"project_code"`
	Description       string     `gorm:"size:512" json:"description"`
	DriverType        string     `gorm:"size:32;not null" json:"driver_type"`
	RuntimeMode       string     `gorm:"size:16;default:docker;not null" json:"runtime_mode"`
	ConfigEncrypted   string     `gorm:"type:text" json:"-"`
	ContainerID       string     `gorm:"size:128" json:"container_id"`
	InternalProxyAddr string     `gorm:"size:255" json:"internal_proxy_addr"`
	AgentTokenHash    string     `gorm:"size:128;index" json:"-"`
	RouteRulesJSON    string     `gorm:"type:text" json:"route_rules_json"`
	Status            string     `gorm:"size:32;default:stopped;not null" json:"status"`
	LastError         string     `gorm:"type:text" json:"last_error"`
	LastHeartbeatAt   *time.Time `json:"last_heartbeat_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// RouteRules 描述某个项目 VPN 需要接管的网段与域名规则
type RouteRules struct {
	CIDRs   []string `json:"cidrs"`
	Domains []string `json:"domains"`
}

// UserVPNPermission 用户与 VPN 环境的授权关联表
type UserVPNPermission struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    uint       `gorm:"uniqueIndex:idx_user_vpn;not null" json:"user_id"`
	VPNNodeID uint       `gorm:"uniqueIndex:idx_user_vpn;not null" json:"vpn_node_id"`
	ExpiresAt *time.Time `json:"expires_at"`
	CreatedBy uint       `json:"created_by"`
	CreatedAt time.Time  `json:"created_at"`
}

// ClientSession 桌面端/客户端登录会话与代理鉴权令牌
type ClientSession struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	UserID       uint       `gorm:"index;not null" json:"user_id"`
	TokenHash    string     `gorm:"size:128;uniqueIndex;not null" json:"-"`
	DeviceName   string     `gorm:"size:128" json:"device_name"`
	Platform     string     `gorm:"size:32" json:"platform"`
	LastActiveAt *time.Time `json:"last_active_at"`
	ExpiresAt    time.Time  `json:"expires_at"`
	RevokedAt    *time.Time `json:"revoked_at"`
	CreatedAt    time.Time  `json:"created_at"`
}

// AuditLog 操作与流量审计日志
type AuditLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"index" json:"user_id"`
	Username   string    `gorm:"size:64" json:"username"`
	VPNNodeID  uint      `gorm:"index" json:"vpn_node_id"`
	VPNName    string    `gorm:"size:128" json:"vpn_name"`
	EventType  string    `gorm:"size:32;index" json:"event_type"`
	TargetAddr string    `gorm:"size:255" json:"target_addr"`
	BytesUp    int64     `json:"bytes_up"`
	BytesDown  int64     `json:"bytes_down"`
	ClientIP   string    `gorm:"size:64" json:"client_ip"`
	CreatedAt  time.Time `gorm:"index" json:"created_at"`
}
