package singbox

import (
	"encoding/json"
	"fmt"

	"vpn-manage/server/internal/config"
	"vpn-manage/server/internal/model"
)

// GenerateOptions 控制生成的桌面端 sing-box 配置模式
type GenerateOptions struct {
	Mode         string // "proxy" 或 "tun"
	LocalPort    int    // 本地 mixed 代理端口，默认 17890
	Username     string
	SessionToken string
	Nodes        []model.VPNNode
}

// GenerateConfig 为当前用户动态生成多项目分流的 sing-box JSON 配置
func GenerateConfig(cfg *config.Config, opts GenerateOptions) map[string]any {
	if opts.LocalPort <= 0 {
		opts.LocalPort = 17890
	}

	inbounds := []map[string]any{
		{
			"type":        "mixed",
			"tag":         "mixed-in",
			"listen":      "127.0.0.1",
			"listen_port": opts.LocalPort,
		},
	}

	if opts.Mode == "tun" {
		inbounds = append(inbounds, map[string]any{
			"type":           "tun",
			"tag":            "tun-in",
			"interface_name": "vpnmanage0",
			"inet4_address":  "172.19.0.1/30",
			"auto_route":     true,
			"strict_route":   false,
			"stack":          "system",
			"sniff":          true,
		})
	}

	outbounds := []map[string]any{
		{
			"type": "direct",
			"tag":  "direct",
		},
		{
			"type": "block",
			"tag":  "block",
		},
	}

	routeRules := []map[string]any{}

	for _, node := range opts.Nodes {
		tag := fmt.Sprintf("vpn-%d", node.ID)
		outbound := map[string]any{
			"type":        "socks",
			"tag":         tag,
			"server":      cfg.PublicHost,
			"server_port": cfg.GatewayPort,
			"version":     "5",
			"username":    opts.Username,
			"password":    fmt.Sprintf("%s:%d", opts.SessionToken, node.ID),
		}
		if cfg.GatewayTLS {
			outbound["type"] = "http"
			outbound["tls"] = map[string]any{
				"enabled": true,
			}
		}
		outbounds = append(outbounds, outbound)

		var rules model.RouteRules
		if node.RouteRulesJSON != "" {
			_ = json.Unmarshal([]byte(node.RouteRulesJSON), &rules)
		}

		if len(rules.CIDRs) > 0 {
			routeRules = append(routeRules, map[string]any{
				"ip_cidr":  rules.CIDRs,
				"outbound": tag,
			})
		}
		if len(rules.Domains) > 0 {
			routeRules = append(routeRules, map[string]any{
				"domain_suffix": rules.Domains,
				"outbound":      tag,
			})
		}
	}

	return map[string]any{
		"log": map[string]any{
			"level":     "info",
			"timestamp": true,
		},
		"inbounds":  inbounds,
		"outbounds": outbounds,
		"route": map[string]any{
			"rules":               routeRules,
			"final":               "direct",
			"auto_detect_interface": true,
		},
	}
}
