package config

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"os"
	"strconv"
)

// Config 保存服务端运行所需的全部配置项
type Config struct {
	APIAddr          string // REST API 与 Web 控制台监听地址
	GatewayAddr      string // 统一代理转发网关监听地址 (HTTP CONNECT + SOCKS5)
	PublicHost       string // 下发给桌面端的网关公网/内网主机名或 IP
	GatewayPort      int    // 下发给桌面端的网关端口
	GatewayTLS       bool   // 网关是否启用 TLS
	GatewayTLSCert   string // TLS 证书路径
	GatewayTLSKey    string // TLS 私钥路径
	DBDriver         string // sqlite 或 postgres
	DBDsn            string // 数据库连接字符串
	JWTSecret        string // JWT 签名密钥
	EncryptionKeyHex string // 32 字节（64 hex 字符）AES-256-GCM 密钥，用于加密 VPN 凭据
	DockerSocket     string // Docker Engine Unix Socket 路径
	DockerNetwork    string // VPN 容器隔离网络名称
	DefaultAdminUser string // 首次初始化时的默认管理员账号
	DefaultAdminPass string // 首次初始化时的默认管理员密码
}

// Load 从环境变量加载配置，提供开箱即用的本地开发默认值
func Load() *Config {
	jwtSecret := getEnv("JWT_SECRET", "")
	if jwtSecret == "" {
		jwtSecret = randomHex(32)
		log.Println("[WARN] 未设置 JWT_SECRET，已生成临时随机密钥（重启后现有登录会话将失效）")
	}

	encKey := getEnv("ENCRYPTION_KEY_HEX", "")
	if encKey == "" {
		// 本地开发默认固定密钥仅用于快速启动，生产环境必须通过环境变量显式配置
		encKey = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
		log.Println("[WARN] 未设置 ENCRYPTION_KEY_HEX，当前使用开发默认密钥，生产环境请务必覆盖")
	}

	gwPort := 10800
	if p, err := strconv.Atoi(getEnv("GATEWAY_PORT", "10800")); err == nil && p > 0 {
		gwPort = p
	}

	return &Config{
		APIAddr:          getEnv("API_ADDR", ":8080"),
		GatewayAddr:      getEnv("GATEWAY_ADDR", ":10800"),
		PublicHost:       getEnv("PUBLIC_HOST", "127.0.0.1"),
		GatewayPort:      gwPort,
		GatewayTLS:       getEnv("GATEWAY_TLS", "false") == "true",
		GatewayTLSCert:   getEnv("GATEWAY_TLS_CERT", ""),
		GatewayTLSKey:    getEnv("GATEWAY_TLS_KEY", ""),
		DBDriver:         getEnv("DB_DRIVER", "sqlite"),
		DBDsn:            getEnv("DB_DSN", "./data/vpn-manage.db"),
		JWTSecret:        jwtSecret,
		EncryptionKeyHex: encKey,
		DockerSocket:     getEnv("DOCKER_SOCKET", "/var/run/docker.sock"),
		DockerNetwork:    getEnv("DOCKER_NETWORK", "vpn-mesh"),
		DefaultAdminUser: getEnv("DEFAULT_ADMIN_USER", "admin"),
		DefaultAdminPass: getEnv("DEFAULT_ADMIN_PASS", "Admin@123456"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
