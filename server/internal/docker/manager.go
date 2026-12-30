package docker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"vpn-manage/server/internal/model"
)

// Manager 通过 Docker Engine Unix Socket 直接管理隔离的 VPN 容器，无重型第三方 SDK 依赖
type Manager struct {
	socketPath  string
	networkName string
	client      *http.Client
}

func NewManager(socketPath, networkName string) *Manager {
	transport := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", socketPath)
		},
	}
	return &Manager{
		socketPath:  socketPath,
		networkName: networkName,
		client: &http.Client{
			Transport: transport,
			Timeout:   30 * time.Second,
		},
	}
}

// EnsureNetwork 确保 VPN 容器专用的隔离桥接网络存在
func (m *Manager) EnsureNetwork(ctx context.Context) error {
	resp, err := m.do(ctx, http.MethodGet, "/networks/"+url.PathEscape(m.networkName), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return nil
	}

	payload := map[string]any{
		"Name":       m.networkName,
		"Driver":     "bridge",
		"CheckDuplicate": true,
	}
	createResp, err := m.do(ctx, http.MethodPost, "/networks/create", payload)
	if err != nil {
		return err
	}
	defer createResp.Body.Close()
	if createResp.StatusCode >= 300 {
		body, _ := io.ReadAll(createResp.Body)
		return fmt.Errorf("创建 Docker 网络失败(%d): %s", createResp.StatusCode, string(body))
	}
	return nil
}

// StartVPNContainer 为指定 VPN 节点创建（或重建）独立容器并返回 containerID 与内部代理地址
func (m *Manager) StartVPNContainer(ctx context.Context, node *model.VPNNode, decryptedConfig string) (string, string, error) {
	if err := m.EnsureNetwork(ctx); err != nil {
		return "", "", err
	}

	image, err := imageForDriver(node.DriverType)
	if err != nil {
		return "", "", err
	}

	containerName := fmt.Sprintf("vpn-node-%d", node.ID)
	// 先清理同名旧容器，确保使用最新配置启动
	_ = m.RemoveContainer(ctx, containerName)

	env := []string{
		"VPN_DRIVER=" + node.DriverType,
		"VPN_CONFIG_CONTENT=" + decryptedConfig,
		"PROXY_PORT=1080",
	}

	createPayload := map[string]any{
		"Image": image,
		"Env":   env,
		"Labels": map[string]string{
			"managed-by": "vpn-manage",
			"vpn-node":   fmt.Sprintf("%d", node.ID),
		},
		"HostConfig": map[string]any{
			"CapAdd": []string{"NET_ADMIN"},
			"Devices": []map[string]string{
				{
					"PathOnHost":        "/dev/net/tun",
					"PathInContainer":   "/dev/net/tun",
					"CgroupPermissions": "rwm",
				},
			},
			"RestartPolicy": map[string]any{
				"Name": "unless-stopped",
			},
			"NetworkMode": m.networkName,
		},
	}

	resp, err := m.do(ctx, http.MethodPost, "/containers/create?name="+url.QueryEscape(containerName), createPayload)
	if err != nil {
		return "", "", fmt.Errorf("连接 Docker 守护进程失败: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", "", fmt.Errorf("创建 VPN 容器失败(%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var created struct {
		ID string `json:"Id"`
	}
	if err := json.Unmarshal(body, &created); err != nil {
		return "", "", err
	}

	startResp, err := m.do(ctx, http.MethodPost, "/containers/"+created.ID+"/start", nil)
	if err != nil {
		return "", "", err
	}
	defer startResp.Body.Close()
	if startResp.StatusCode >= 300 && startResp.StatusCode != http.StatusNotModified {
		sBody, _ := io.ReadAll(startResp.Body)
		return "", "", fmt.Errorf("启动 VPN 容器失败(%d): %s", startResp.StatusCode, strings.TrimSpace(string(sBody)))
	}

	ip, err := m.InspectContainerIP(ctx, created.ID)
	if err != nil {
		return created.ID, "", err
	}
	return created.ID, fmt.Sprintf("%s:1080", ip), nil
}

// StopContainer 停止指定容器
func (m *Manager) StopContainer(ctx context.Context, idOrName string) error {
	if idOrName == "" {
		return nil
	}
	resp, err := m.do(ctx, http.MethodPost, "/containers/"+url.PathEscape(idOrName)+"/stop?t=5", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusNotModified {
		return nil
	}
	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("停止容器失败(%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

// RemoveContainer 强制移除容器
func (m *Manager) RemoveContainer(ctx context.Context, idOrName string) error {
	if idOrName == "" {
		return nil
	}
	resp, err := m.do(ctx, http.MethodDelete, "/containers/"+url.PathEscape(idOrName)+"?force=true", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

// InspectContainerIP 获取容器在隔离网络中的内网 IP
func (m *Manager) InspectContainerIP(ctx context.Context, idOrName string) (string, error) {
	resp, err := m.do(ctx, http.MethodGet, "/containers/"+url.PathEscape(idOrName)+"/json", nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("查询容器详情失败(%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var detail struct {
		NetworkSettings struct {
			IPAddress string `json:"IPAddress"`
			Networks  map[string]struct {
				IPAddress string `json:"IPAddress"`
			} `json:"Networks"`
		} `json:"NetworkSettings"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		return "", err
	}
	if nw, ok := detail.NetworkSettings.Networks[m.networkName]; ok && nw.IPAddress != "" {
		return nw.IPAddress, nil
	}
	if detail.NetworkSettings.IPAddress != "" {
		return detail.NetworkSettings.IPAddress, nil
	}
	return "", fmt.Errorf("未能获取容器 %s 的内网 IP", idOrName)
}

// TailLogs 获取容器最近 N 行日志（用于后台排查连接错误）
func (m *Manager) TailLogs(ctx context.Context, idOrName string, tail int) (string, error) {
	if idOrName == "" {
		return "", nil
	}
	if tail <= 0 {
		tail = 100
	}
	path := fmt.Sprintf("/containers/%s/logs?stdout=true&stderr=true&tail=%d", url.PathEscape(idOrName), tail)
	resp, err := m.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return stripDockerLogHeaders(raw), nil
}

func (m *Manager) do(ctx context.Context, method, path string, payload any) (*http.Response, error) {
	var body io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://docker"+path, body)
	if err != nil {
		return nil, err
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return m.client.Do(req)
}

func imageForDriver(driver string) (string, error) {
	switch driver {
	case model.DriverOpenVPN:
		return "vpn-manage/openvpn:latest", nil
	case model.DriverWireGuard:
		return "vpn-manage/wireguard:latest", nil
	case model.DriverOpenConnect:
		return "vpn-manage/openconnect:latest", nil
	case model.DriverFortiVPN:
		return "vpn-manage/fortivpn:latest", nil
	case model.DriverEasyConnect:
		return "vpn-manage/easyconnect:latest", nil
	default:
		return "", fmt.Errorf("不支持通过 Docker 调度的 VPN 驱动类型: %s", driver)
	}
}

// stripDockerLogHeaders 剥离 Docker multiplexed stream 的 8 字节帧头
func stripDockerLogHeaders(raw []byte) string {
	var out bytes.Buffer
	for len(raw) >= 8 {
		streamType := raw[0]
		if streamType != 1 && streamType != 2 {
			out.Write(raw)
			break
		}
		frameLen := int(raw[4])<<24 | int(raw[5])<<16 | int(raw[6])<<8 | int(raw[7])
		raw = raw[8:]
		if frameLen > len(raw) {
			out.Write(raw)
			break
		}
		out.Write(raw[:frameLen])
		raw = raw[frameLen:]
	}
	if out.Len() == 0 && len(raw) > 0 {
		return string(raw)
	}
	return out.String()
}
