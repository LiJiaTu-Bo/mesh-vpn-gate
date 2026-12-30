package gateway

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"vpn-manage/server/internal/crypto"
	"vpn-manage/server/internal/model"
)

type activeConn struct {
	userID    uint
	sessionID uint
	nodeID    uint
	conn      net.Conn
}

// Gateway 统一鉴权代理转发网关：单端口同时兼容 HTTP CONNECT 与 SOCKS5
type Gateway struct {
	db      *gorm.DB
	addr    string
	useTLS  bool
	cert    string
	key     string
	mu      sync.Mutex
	conns   map[net.Conn]*activeConn
}

func NewGateway(db *gorm.DB, addr string, useTLS bool, cert, key string) *Gateway {
	return &Gateway{
		db:     db,
		addr:   addr,
		useTLS: useTLS,
		cert:   cert,
		key:    key,
		conns:  make(map[net.Conn]*activeConn),
	}
}

// Start 启动监听循环
func (g *Gateway) Start(ctx context.Context) error {
	var ln net.Listener
	var err error
	if g.useTLS && g.cert != "" && g.key != "" {
		tlsCert, err := tls.LoadX509KeyPair(g.cert, g.key)
		if err != nil {
			return fmt.Errorf("加载网关 TLS 证书失败: %w", err)
		}
		ln, err = tls.Listen("tcp", g.addr, &tls.Config{Certificates: []tls.Certificate{tlsCert}})
	} else {
		ln, err = net.Listen("tcp", g.addr)
	}
	if err != nil {
		return err
	}
	log.Printf("[GATEWAY] 统一鉴权转发网关已监听 %s (TLS=%v)", g.addr, g.useTLS)

	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return nil
			default:
				log.Printf("[GATEWAY] accept 异常: %v", err)
				continue
			}
		}
		go g.handleConn(conn)
	}
}

// KickUserNode 立即断开指定用户在某 VPN 节点上的所有活跃隧道（用于权限撤销即时生效）
func (g *Gateway) KickUserNode(userID, nodeID uint) int {
	g.mu.Lock()
	defer g.mu.Unlock()
	kicked := 0
	for c, meta := range g.conns {
		if meta.userID == userID && (nodeID == 0 || meta.nodeID == nodeID) {
			_ = c.Close()
			delete(g.conns, c)
			kicked++
		}
	}
	return kicked
}

// KickSession 立即断开指定登录会话的全部活跃连接
func (g *Gateway) KickSession(sessionID uint) int {
	g.mu.Lock()
	defer g.mu.Unlock()
	kicked := 0
	for c, meta := range g.conns {
		if meta.sessionID == sessionID {
			_ = c.Close()
			delete(g.conns, c)
			kicked++
		}
	}
	return kicked
}

func (g *Gateway) registerConn(c net.Conn, userID, sessionID, nodeID uint) {
	g.mu.Lock()
	g.conns[c] = &activeConn{userID: userID, sessionID: sessionID, nodeID: nodeID, conn: c}
	g.mu.Unlock()
}

func (g *Gateway) unregisterConn(c net.Conn) {
	g.mu.Lock()
	delete(g.conns, c)
	g.mu.Unlock()
}

func (g *Gateway) handleConn(clientConn net.Conn) {
	defer clientConn.Close()
	defer g.unregisterConn(clientConn)

	br := bufio.NewReader(clientConn)
	firstByte, err := br.Peek(1)
	if err != nil {
		return
	}

	if firstByte[0] == 0x05 {
		g.handleSOCKS5(clientConn, br)
	} else {
		g.handleHTTPConnect(clientConn, br)
	}
}

type authResult struct {
	user    *model.User
	session *model.ClientSession
	node    *model.VPNNode
}

// authorize 校验 username 与 "session_token:vpn_node_id" 并确认用户有该 VPN 节点的访问权限
func (g *Gateway) authorize(username, password string) (*authResult, error) {
	parts := strings.SplitN(password, ":", 2)
	if len(parts) != 2 {
		return nil, errors.New("代理密码格式错误，应为 <session_token>:<vpn_node_id>")
	}
	rawToken := parts[0]
	nodeIDUint64, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil || nodeIDUint64 == 0 {
		return nil, errors.New("无效的 VPN 节点 ID")
	}
	nodeID := uint(nodeIDUint64)

	var sess model.ClientSession
	tokenHash := crypto.SHA256Hex(rawToken)
	if err := g.db.Where("token_hash = ? AND revoked_at IS NULL AND expires_at > ?", tokenHash, time.Now()).First(&sess).Error; err != nil {
		return nil, errors.New("会话无效或已过期")
	}

	var user model.User
	if err := g.db.First(&user, sess.UserID).Error; err != nil || user.Status != model.UserStatusActive {
		return nil, errors.New("账号不存在或已禁用")
	}
	if username != "" && user.Username != username {
		return nil, errors.New("认证用户名与会话不匹配")
	}

	// Admin 默认可访问所有节点，普通用户必须有明确授权且未过期
	if user.Role != model.RoleAdmin {
		var perm model.UserVPNPermission
		err := g.db.Where("user_id = ? AND vpn_node_id = ? AND (expires_at IS NULL OR expires_at > ?)", user.ID, nodeID, time.Now()).
			First(&perm).Error
		if err != nil {
			return nil, errors.New("无权访问该 VPN 环境")
		}
	}

	var node model.VPNNode
	if err := g.db.First(&node, nodeID).Error; err != nil {
		return nil, errors.New("VPN 节点不存在")
	}
	if node.Status != model.NodeStatusConnected || node.InternalProxyAddr == "" {
		return nil, errors.New("VPN 节点当前未就绪")
	}

	now := time.Now()
	_ = g.db.Model(&model.ClientSession{}).Where("id = ?", sess.ID).Update("last_active_at", &now).Error

	return &authResult{user: &user, session: &sess, node: &node}, nil
}

func (g *Gateway) handleHTTPConnect(clientConn net.Conn, br *bufio.Reader) {
	req, err := http.ReadRequest(br)
	if err != nil {
		return
	}

	user, pass, ok := parseProxyBasicAuth(req.Header.Get("Proxy-Authorization"))
	if !ok {
		_, _ = clientConn.Write([]byte("HTTP/1.1 407 Proxy Authentication Required\r\nProxy-Authenticate: Basic realm=\"VPN-MANAGE\"\r\nContent-Length: 0\r\n\r\n"))
		return
	}

	auth, err := g.authorize(user, pass)
	if err != nil {
		_, _ = clientConn.Write([]byte("HTTP/1.1 403 Forbidden\r\nContent-Length: 0\r\n\r\n"))
		return
	}

	targetAddr := req.Host
	if !strings.Contains(targetAddr, ":") {
		if req.Method == http.MethodConnect {
			targetAddr += ":443"
		} else {
			targetAddr += ":80"
		}
	}

	upstream, err := dialUpstreamSOCKS5(auth.node.InternalProxyAddr, targetAddr)
	if err != nil {
		_, _ = clientConn.Write([]byte("HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\n\r\n"))
		return
	}
	defer upstream.Close()

	g.registerConn(clientConn, auth.user.ID, auth.session.ID, auth.node.ID)

	if req.Method == http.MethodConnect {
		_, _ = clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))
		g.relayAndAudit(clientConn, br, upstream, auth, targetAddr)
		return
	}

	// 普通 HTTP 代理请求：移除代理认证头后直接转发
	req.Header.Del("Proxy-Authorization")
	req.Header.Del("Proxy-Connection")
	if err := req.Write(upstream); err != nil {
		return
	}
	g.relayAndAudit(clientConn, br, upstream, auth, targetAddr)
}

func (g *Gateway) handleSOCKS5(clientConn net.Conn, br *bufio.Reader) {
	// 1. 协商认证方式（强制用户名/密码 0x02）
	header := make([]byte, 2)
	if _, err := io.ReadFull(br, header); err != nil {
		return
	}
	methods := make([]byte, int(header[1]))
	if _, err := io.ReadFull(br, methods); err != nil {
		return
	}
	supportsUserPass := false
	for _, m := range methods {
		if m == 0x02 {
			supportsUserPass = true
			break
		}
	}
	if !supportsUserPass {
		_, _ = clientConn.Write([]byte{0x05, 0xFF})
		return
	}
	_, _ = clientConn.Write([]byte{0x05, 0x02})

	// 2. RFC 1929 用户名密码子协商
	ver, err := br.ReadByte()
	if err != nil || ver != 0x01 {
		return
	}
	uLen, err := br.ReadByte()
	if err != nil {
		return
	}
	uBuf := make([]byte, int(uLen))
	if _, err := io.ReadFull(br, uBuf); err != nil {
		return
	}
	pLen, err := br.ReadByte()
	if err != nil {
		return
	}
	pBuf := make([]byte, int(pLen))
	if _, err := io.ReadFull(br, pBuf); err != nil {
		return
	}

	auth, err := g.authorize(string(uBuf), string(pBuf))
	if err != nil {
		_, _ = clientConn.Write([]byte{0x01, 0x01})
		return
	}
	_, _ = clientConn.Write([]byte{0x01, 0x00})

	// 3. 读取目标地址请求（仅支持 CONNECT 0x01）
	reqHead := make([]byte, 4)
	if _, err := io.ReadFull(br, reqHead); err != nil {
		return
	}
	if reqHead[1] != 0x01 {
		_, _ = clientConn.Write([]byte{0x05, 0x07, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}

	var host string
	switch reqHead[3] {
	case 0x01: // IPv4
		ip := make([]byte, 4)
		if _, err := io.ReadFull(br, ip); err != nil {
			return
		}
		host = net.IP(ip).String()
	case 0x03: // Domain
		dLen, err := br.ReadByte()
		if err != nil {
			return
		}
		dBuf := make([]byte, int(dLen))
		if _, err := io.ReadFull(br, dBuf); err != nil {
			return
		}
		host = string(dBuf)
	case 0x04: // IPv6
		ip := make([]byte, 16)
		if _, err := io.ReadFull(br, ip); err != nil {
			return
		}
		host = net.IP(ip).String()
	default:
		_, _ = clientConn.Write([]byte{0x05, 0x08, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}

	portBuf := make([]byte, 2)
	if _, err := io.ReadFull(br, portBuf); err != nil {
		return
	}
	port := binary.BigEndian.Uint16(portBuf)
	targetAddr := net.JoinHostPort(host, strconv.Itoa(int(port)))

	upstream, err := dialUpstreamSOCKS5(auth.node.InternalProxyAddr, targetAddr)
	if err != nil {
		_, _ = clientConn.Write([]byte{0x05, 0x04, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}
	defer upstream.Close()

	g.registerConn(clientConn, auth.user.ID, auth.session.ID, auth.node.ID)
	_, _ = clientConn.Write([]byte{0x05, 0x00, 0x00, 0x01, 0, 0, 0, 0, 0, 0})

	g.relayAndAudit(clientConn, br, upstream, auth, targetAddr)
}

func (g *Gateway) relayAndAudit(clientConn net.Conn, br *bufio.Reader, upstream net.Conn, auth *authResult, targetAddr string) {
	var upBytes, downBytes int64
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		n, _ := io.Copy(upstream, br)
		upBytes = n
		_ = upstream.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
	}()

	go func() {
		defer wg.Done()
		n, _ := io.Copy(clientConn, upstream)
		downBytes = n
		_ = clientConn.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
	}()

	wg.Wait()

	clientIP, _, _ := net.SplitHostPort(clientConn.RemoteAddr().String())
	_ = g.db.Create(&model.AuditLog{
		UserID:     auth.user.ID,
		Username:   auth.user.Username,
		VPNNodeID:  auth.node.ID,
		VPNName:    auth.node.Name,
		EventType:  "dial",
		TargetAddr: targetAddr,
		BytesUp:    upBytes,
		BytesDown:  downBytes,
		ClientIP:   clientIP,
	}).Error
}

func parseProxyBasicAuth(header string) (string, string, bool) {
	const prefix = "Basic "
	if !strings.HasPrefix(header, prefix) {
		return "", "", false
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(header, prefix))
	if err != nil {
		return "", "", false
	}
	parts := strings.SplitN(string(decoded), ":", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	return parts[0], parts[1], true
}

// dialUpstreamSOCKS5 通过内部 VPN 容器/VM Agent 暴露的 SOCKS5 代理拨号目标地址
func dialUpstreamSOCKS5(proxyAddr, targetAddr string) (net.Conn, error) {
	conn, err := net.DialTimeout("tcp", proxyAddr, 10*time.Second)
	if err != nil {
		return nil, err
	}

	// 无认证握手（内部隔离网络仅允许网关访问）
	if _, err := conn.Write([]byte{0x05, 0x01, 0x00}); err != nil {
		_ = conn.Close()
		return nil, err
	}
	reply := make([]byte, 2)
	if _, err := io.ReadFull(conn, reply); err != nil || reply[0] != 0x05 || reply[1] != 0x00 {
		_ = conn.Close()
		return nil, errors.New("上游 SOCKS5 握手失败")
	}

	host, portStr, err := net.SplitHostPort(targetAddr)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}

	req := []byte{0x05, 0x01, 0x00}
	if ip := net.ParseIP(host); ip != nil {
		if ip4 := ip.To4(); ip4 != nil {
			req = append(req, 0x01)
			req = append(req, ip4...)
		} else {
			req = append(req, 0x04)
			req = append(req, ip.To16()...)
		}
	} else {
		if len(host) > 255 {
			_ = conn.Close()
			return nil, errors.New("目标域名过长")
		}
		req = append(req, 0x03, byte(len(host)))
		req = append(req, []byte(host)...)
	}
	portBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(portBytes, uint16(port))
	req = append(req, portBytes...)

	if _, err := conn.Write(req); err != nil {
		_ = conn.Close()
		return nil, err
	}

	respHead := make([]byte, 4)
	if _, err := io.ReadFull(conn, respHead); err != nil || respHead[1] != 0x00 {
		_ = conn.Close()
		return nil, errors.New("上游 SOCKS5 连接目标失败")
	}

	// 跳过绑定地址与端口
	switch respHead[3] {
	case 0x01:
		_, err = io.CopyN(io.Discard, conn, 4+2)
	case 0x03:
		lenBuf := make([]byte, 1)
		if _, err = io.ReadFull(conn, lenBuf); err == nil {
			_, err = io.CopyN(io.Discard, conn, int64(lenBuf[0])+2)
		}
	case 0x04:
		_, err = io.CopyN(io.Discard, conn, 16+2)
	}
	if err != nil {
		_ = conn.Close()
		return nil, err
	}

	return conn, nil
}
