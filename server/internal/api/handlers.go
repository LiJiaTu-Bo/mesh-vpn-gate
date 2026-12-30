package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"vpn-manage/server/internal/config"
	"vpn-manage/server/internal/crypto"
	"vpn-manage/server/internal/docker"
	"vpn-manage/server/internal/gateway"
	"vpn-manage/server/internal/model"
	"vpn-manage/server/internal/singbox"
)

type Server struct {
	cfg     *config.Config
	db      *gorm.DB
	cipher  *crypto.Cipher
	docker  *docker.Manager
	gateway *gateway.Gateway
}

func NewServer(cfg *config.Config, db *gorm.DB, cipher *crypto.Cipher, dm *docker.Manager, gw *gateway.Gateway) *Server {
	return &Server{
		cfg:     cfg,
		db:      db,
		cipher:  cipher,
		docker:  dm,
		gateway: gw,
	}
}

// ---------- Auth & Client ----------

type loginReq struct {
	Username   string `json:"username" binding:"required"`
	Password   string `json:"password" binding:"required"`
	DeviceName string `json:"device_name"`
	Platform   string `json:"platform"`
}

func (s *Server) HandleLogin(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入用户名和密码"})
		return
	}

	var user model.User
	if err := s.db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}
	if user.Status != model.UserStatusActive {
		c.JSON(http.StatusForbidden, gin.H{"error": "该账号已被禁用"})
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}

	rawSessionToken := uuid.NewString() + "-" + uuid.NewString()
	now := time.Now()
	sess := &model.ClientSession{
		UserID:       user.ID,
		TokenHash:    crypto.SHA256Hex(rawSessionToken),
		DeviceName:   req.DeviceName,
		Platform:     req.Platform,
		LastActiveAt: &now,
		ExpiresAt:    now.Add(7 * 24 * time.Hour),
	}
	if err := s.db.Create(sess).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建登录会话失败"})
		return
	}

	jwtToken, err := GenerateJWT(s.cfg.JWTSecret, &user, sess.ID, 7*24*time.Hour)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "签发令牌失败"})
		return
	}

	_ = s.db.Create(&model.AuditLog{
		UserID:    user.ID,
		Username:  user.Username,
		EventType: "login",
		ClientIP:  c.ClientIP(),
	}).Error

	c.JSON(http.StatusOK, gin.H{
		"jwt":           jwtToken,
		"session_token": rawSessionToken,
		"gateway_host":  s.cfg.PublicHost,
		"gateway_port":  s.cfg.GatewayPort,
		"gateway_tls":   s.cfg.GatewayTLS,
		"user":          user,
	})
}

func (s *Server) HandleLogout(c *gin.Context) {
	sid := c.GetUint("session_id")
	if sid > 0 {
		now := time.Now()
		_ = s.db.Model(&model.ClientSession{}).Where("id = ?", sid).Update("revoked_at", &now).Error
		s.gateway.KickSession(sid)
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) HandleMe(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	c.JSON(http.StatusOK, gin.H{"user": user})
}

func (s *Server) HandleMyVPNs(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	var nodes []model.VPNNode

	if user.Role == model.RoleAdmin {
		s.db.Order("id asc").Find(&nodes)
	} else {
		s.db.Joins("JOIN user_vpn_permissions p ON p.vpn_node_id = vpn_nodes.id").
			Where("p.user_id = ? AND (p.expires_at IS NULL OR p.expires_at > ?)", user.ID, time.Now()).
			Order("vpn_nodes.id asc").
			Find(&nodes)
	}
	c.JSON(http.StatusOK, gin.H{"items": nodes})
}

type singboxConfigReq struct {
	VPNNodeIDs   []uint `json:"vpn_node_ids" binding:"required"`
	Mode         string `json:"mode"` // proxy 或 tun
	LocalPort    int    `json:"local_port"`
	SessionToken string `json:"session_token" binding:"required"`
}

func (s *Server) HandleGenerateSingboxConfig(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	var req singboxConfigReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	if req.Mode != "tun" {
		req.Mode = "proxy"
	}

	var nodes []model.VPNNode
	query := s.db.Where("vpn_nodes.id IN ?", req.VPNNodeIDs)
	if user.Role != model.RoleAdmin {
		query = query.Joins("JOIN user_vpn_permissions p ON p.vpn_node_id = vpn_nodes.id").
			Where("p.user_id = ? AND (p.expires_at IS NULL OR p.expires_at > ?)", user.ID, time.Now())
	}
	query.Find(&nodes)

	cfg := singbox.GenerateConfig(s.cfg, singbox.GenerateOptions{
		Mode:         req.Mode,
		LocalPort:    req.LocalPort,
		Username:     user.Username,
		SessionToken: req.SessionToken,
		Nodes:        nodes,
	})
	c.JSON(http.StatusOK, gin.H{"config": cfg, "matched_nodes": len(nodes)})
}

type clashConfigReq struct {
	VPNNodeIDs   []uint `json:"vpn_node_ids" binding:"required"`
	SessionToken string `json:"session_token" binding:"required"`
}

func buildClashArtifacts(cfg *config.Config, username, sessionToken string, nodes []model.VPNNode) (vergeScript, yamlSnippet, fullYAML string) {
	type clashProxy struct {
		Name     string `json:"name"`
		Type     string `json:"type"`
		Server   string `json:"server"`
		Port     int    `json:"port"`
		Username string `json:"username"`
		Password string `json:"password"`
		UDP      bool   `json:"udp"`
	}

	proxies := make([]clashProxy, 0, len(nodes))
	proxyNames := make([]string, 0, len(nodes))
	rules := make([]string, 0)
	var yamlBuf strings.Builder
	yamlBuf.WriteString("proxies:\n")

	for _, node := range nodes {
		proxyName := "VPN-" + strings.ReplaceAll(node.Name, " ", "-")
		p := clashProxy{
			Name:     proxyName,
			Type:     "socks5",
			Server:   cfg.PublicHost,
			Port:     cfg.GatewayPort,
			Username: username,
			Password: fmt.Sprintf("%s:%d", sessionToken, node.ID),
			UDP:      false,
		}
		proxies = append(proxies, p)
		proxyNames = append(proxyNames, proxyName)

		yamlBuf.WriteString(fmt.Sprintf("  - name: %q\n", p.Name))
		yamlBuf.WriteString("    type: socks5\n")
		yamlBuf.WriteString(fmt.Sprintf("    server: %q\n", p.Server))
		yamlBuf.WriteString(fmt.Sprintf("    port: %d\n", p.Port))
		yamlBuf.WriteString(fmt.Sprintf("    username: %q\n", p.Username))
		yamlBuf.WriteString(fmt.Sprintf("    password: %q\n", p.Password))
		yamlBuf.WriteString("    udp: false\n")

		var rr model.RouteRules
		if node.RouteRulesJSON != "" {
			_ = json.Unmarshal([]byte(node.RouteRulesJSON), &rr)
		}
		for _, cidr := range rr.CIDRs {
			if cidr = strings.TrimSpace(cidr); cidr != "" {
				rules = append(rules, fmt.Sprintf("IP-CIDR,%s,%s,no-resolve", cidr, proxyName))
			}
		}
		for _, dom := range rr.Domains {
			if dom = strings.TrimSpace(dom); dom != "" {
				rules = append(rules, fmt.Sprintf("DOMAIN-SUFFIX,%s,%s", dom, proxyName))
			}
		}
	}

	yamlBuf.WriteString("\nrules:\n")
	for _, r := range rules {
		yamlBuf.WriteString(fmt.Sprintf("  - %s\n", r))
	}

	var fullBuf strings.Builder
	fullBuf.WriteString("# MeshGate 自动生成的 Clash 订阅配置\n")
	fullBuf.WriteString("mixed-port: 7890\n")
	fullBuf.WriteString("allow-lan: false\n")
	fullBuf.WriteString("mode: rule\n")
	fullBuf.WriteString("log-level: info\n\n")
	fullBuf.WriteString(yamlBuf.String())
	fullBuf.WriteString("  - MATCH,DIRECT\n\n")
	fullBuf.WriteString("proxy-groups:\n")
	fullBuf.WriteString("  - name: \"MeshGate\"\n")
	fullBuf.WriteString("    type: select\n")
	fullBuf.WriteString("    proxies:\n")
	for _, name := range proxyNames {
		fullBuf.WriteString(fmt.Sprintf("      - %q\n", name))
	}
	fullBuf.WriteString("      - \"DIRECT\"\n")

	proxiesJSON, _ := json.MarshalIndent(proxies, "  ", "  ")
	rulesJSON, _ := json.MarshalIndent(rules, "  ", "  ")
	vergeScript = fmt.Sprintf(`// MeshGate 自动生成的 Clash Verge 全局扩展脚本
// 使用方式：在 Clash Verge -> 订阅 -> 全局扩展脚本 中粘贴保存（或通过桌面端一键写入），不影响原有机场配置
function main(config) {
  const vpnProxies = %s;
  const vpnRules = %s;
  const names = new Set(vpnProxies.map((p) => p.name));
  config.proxies = [
    ...vpnProxies,
    ...(config.proxies || []).filter((p) => !names.has(p.name)),
  ];
  config.rules = [
    ...vpnRules,
    ...(config.rules || []).filter((r) => !vpnRules.includes(r)),
  ];
  return config;
}
`, string(proxiesJSON), string(rulesJSON))

	return vergeScript, yamlBuf.String(), fullBuf.String()
}

func (s *Server) HandleGenerateClashConfig(c *gin.Context) {
	user := c.MustGet("user").(*model.User)
	var req clashConfigReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	var nodes []model.VPNNode
	query := s.db.Where("vpn_nodes.id IN ?", req.VPNNodeIDs)
	if user.Role != model.RoleAdmin {
		query = query.Joins("JOIN user_vpn_permissions p ON p.vpn_node_id = vpn_nodes.id").
			Where("p.user_id = ? AND (p.expires_at IS NULL OR p.expires_at > ?)", user.ID, time.Now())
	}
	query.Find(&nodes)

	vergeScript, yamlSnippet, fullYAML := buildClashArtifacts(s.cfg, user.Username, req.SessionToken, nodes)

	scheme := "http"
	if c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	idParts := make([]string, 0, len(nodes))
	for _, n := range nodes {
		idParts = append(idParts, strconv.Itoa(int(n.ID)))
	}
	subURL := fmt.Sprintf("%s://%s/api/v1/sub/clash?token=%s", scheme, c.Request.Host, req.SessionToken)
	if len(idParts) > 0 {
		subURL += "&nodes=" + strings.Join(idParts, ",")
	}

	c.JSON(http.StatusOK, gin.H{
		"matched_nodes": len(nodes),
		"verge_script":  vergeScript,
		"yaml_snippet":  yamlSnippet,
		"full_yaml":     fullYAML,
		"subscribe_url": subURL,
	})
}

func (s *Server) HandleClashSubscription(c *gin.Context) {
	rawToken := strings.TrimSpace(c.Query("token"))
	if rawToken == "" {
		c.String(http.StatusUnauthorized, "missing token")
		return
	}

	var sess model.ClientSession
	if err := s.db.Where("token_hash = ? AND revoked_at IS NULL AND expires_at > ?", crypto.SHA256Hex(rawToken), time.Now()).
		First(&sess).Error; err != nil {
		c.String(http.StatusUnauthorized, "invalid or expired session token")
		return
	}

	var user model.User
	if err := s.db.First(&user, sess.UserID).Error; err != nil || user.Status != model.UserStatusActive {
		c.String(http.StatusUnauthorized, "user inactive")
		return
	}

	nodeParam := strings.TrimSpace(c.Query("nodes"))
	var requestedIDs []uint
	if nodeParam != "" {
		for _, part := range strings.Split(nodeParam, ",") {
			if id, err := strconv.Atoi(strings.TrimSpace(part)); err == nil && id > 0 {
				requestedIDs = append(requestedIDs, uint(id))
			}
		}
	}

	baseQuery := func() *gorm.DB {
		q := s.db.Model(&model.VPNNode{})
		if user.Role != model.RoleAdmin {
			q = q.Joins("JOIN user_vpn_permissions p ON p.vpn_node_id = vpn_nodes.id").
				Where("p.user_id = ? AND (p.expires_at IS NULL OR p.expires_at > ?)", user.ID, time.Now())
		}
		if len(requestedIDs) > 0 {
			q = q.Where("vpn_nodes.id IN ?", requestedIDs)
		}
		return q
	}

	var nodes []model.VPNNode
	if len(requestedIDs) > 0 {
		baseQuery().Order("vpn_nodes.id asc").Find(&nodes)
	} else {
		baseQuery().Where("vpn_nodes.status = ?", model.NodeStatusConnected).Order("vpn_nodes.id asc").Find(&nodes)
		if len(nodes) == 0 {
			baseQuery().Order("vpn_nodes.id asc").Find(&nodes)
		}
	}

	_, _, fullYAML := buildClashArtifacts(s.cfg, user.Username, rawToken, nodes)
	c.Header("Content-Disposition", `attachment; filename="MeshGate.yaml"`)
	c.Header("profile-update-interval", "24")
	c.Data(http.StatusOK, "text/yaml; charset=utf-8", []byte(fullYAML))
}

// ---------- Admin: Users & Permissions ----------

func (s *Server) HandleAdminListUsers(c *gin.Context) {
	var users []model.User
	s.db.Order("id asc").Find(&users)

	var perms []model.UserVPNPermission
	s.db.Find(&perms)
	permMap := make(map[uint][]uint)
	for _, p := range perms {
		if p.ExpiresAt == nil || p.ExpiresAt.After(time.Now()) {
			permMap[p.UserID] = append(permMap[p.UserID], p.VPNNodeID)
		}
	}

	type userItem struct {
		model.User
		VPNNodeIDs []uint `json:"vpn_node_ids"`
	}
	res := make([]userItem, 0, len(users))
	for _, u := range users {
		ids := permMap[u.ID]
		if ids == nil {
			ids = []uint{}
		}
		res = append(res, userItem{User: u, VPNNodeIDs: ids})
	}
	c.JSON(http.StatusOK, gin.H{"items": res})
}

type createUserReq struct {
	Username    string `json:"username" binding:"required"`
	Password    string `json:"password" binding:"required,min=6"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
}

func (s *Server) HandleAdminCreateUser(c *gin.Context) {
	var req createUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名与至少6位密码必填"})
		return
	}
	if req.Role != model.RoleAdmin {
		req.Role = model.RoleUser
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "密码加密失败"})
		return
	}
	user := &model.User{
		Username:     req.Username,
		PasswordHash: string(hash),
		DisplayName:  req.DisplayName,
		Role:         req.Role,
		Status:       model.UserStatusActive,
	}
	if err := s.db.Create(user).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "用户名已存在或创建失败"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"item": user})
}

type updateUserReq struct {
	DisplayName *string `json:"display_name"`
	Role        *string `json:"role"`
	Status      *string `json:"status"`
	Password    *string `json:"password"`
}

func (s *Server) HandleAdminUpdateUser(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var user model.User
	if err := s.db.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}
	var req updateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	if req.DisplayName != nil {
		user.DisplayName = *req.DisplayName
	}
	if req.Role != nil && (*req.Role == model.RoleAdmin || *req.Role == model.RoleUser) {
		user.Role = *req.Role
	}
	if req.Status != nil && (*req.Status == model.UserStatusActive || *req.Status == model.UserStatusDisabled) {
		user.Status = *req.Status
		if *req.Status == model.UserStatusDisabled {
			s.gateway.KickUserNode(user.ID, 0)
		}
	}
	if req.Password != nil && len(*req.Password) >= 6 {
		if hash, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost); err == nil {
			user.PasswordHash = string(hash)
		}
	}
	s.db.Save(&user)
	c.JSON(http.StatusOK, gin.H{"item": user})
}

type setPermissionsReq struct {
	VPNNodeIDs []uint     `json:"vpn_node_ids"`
	ExpiresAt  *time.Time `json:"expires_at"`
}

func (s *Server) HandleAdminSetPermissions(c *gin.Context) {
	admin := c.MustGet("user").(*model.User)
	targetUID, _ := strconv.Atoi(c.Param("id"))
	var req setPermissionsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	// 查出旧权限，计算被撤销的节点并立即断开其活跃连接
	var oldPerms []model.UserVPNPermission
	s.db.Where("user_id = ?", targetUID).Find(&oldPerms)
	newSet := make(map[uint]bool, len(req.VPNNodeIDs))
	for _, nid := range req.VPNNodeIDs {
		newSet[nid] = true
	}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", targetUID).Delete(&model.UserVPNPermission{}).Error; err != nil {
			return err
		}
		for _, nid := range req.VPNNodeIDs {
			p := &model.UserVPNPermission{
				UserID:    uint(targetUID),
				VPNNodeID: nid,
				ExpiresAt: req.ExpiresAt,
				CreatedBy: admin.ID,
			}
			if err := tx.Create(p).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存权限失败"})
		return
	}

	kicked := 0
	for _, op := range oldPerms {
		if !newSet[op.VPNNodeID] {
			kicked += s.gateway.KickUserNode(uint(targetUID), op.VPNNodeID)
		}
	}

	_ = s.db.Create(&model.AuditLog{
		UserID:     admin.ID,
		Username:   admin.Username,
		EventType:  "admin_change",
		TargetAddr: fmt.Sprintf("update_perms:user=%d,nodes=%v", targetUID, req.VPNNodeIDs),
		ClientIP:   c.ClientIP(),
	}).Error

	c.JSON(http.StatusOK, gin.H{"ok": true, "kicked_connections": kicked})
}

// ---------- Admin: VPN Nodes & Docker Scheduling ----------

func (s *Server) HandleAdminListVPNs(c *gin.Context) {
	var nodes []model.VPNNode
	s.db.Order("id asc").Find(&nodes)
	c.JSON(http.StatusOK, gin.H{"items": nodes})
}

type vpnNodeReq struct {
	Name              string           `json:"name" binding:"required"`
	ProjectCode       string           `json:"project_code"`
	Description       string           `json:"description"`
	DriverType        string           `json:"driver_type" binding:"required"`
	RuntimeMode       string           `json:"runtime_mode"`
	ConfigContent     string           `json:"config_content"`
	InternalProxyAddr string           `json:"internal_proxy_addr"`
	RouteRules        model.RouteRules `json:"route_rules"`
}

func (s *Server) HandleAdminCreateVPN(c *gin.Context) {
	var req vpnNodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "名称与驱动类型必填"})
		return
	}
	if req.RuntimeMode != model.RuntimeExternal {
		req.RuntimeMode = model.RuntimeDocker
	}

	encCfg, err := s.cipher.Encrypt(req.ConfigContent)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "加密配置失败"})
		return
	}
	rulesBytes, _ := json.Marshal(req.RouteRules)

	node := &model.VPNNode{
		Name:              req.Name,
		ProjectCode:       req.ProjectCode,
		Description:       req.Description,
		DriverType:        req.DriverType,
		RuntimeMode:       req.RuntimeMode,
		ConfigEncrypted:   encCfg,
		InternalProxyAddr: req.InternalProxyAddr,
		RouteRulesJSON:    string(rulesBytes),
		Status:            model.NodeStatusStopped,
	}

	var plainAgentToken string
	if node.RuntimeMode == model.RuntimeExternal {
		plainAgentToken = "ag_" + uuid.NewString()
		node.AgentTokenHash = crypto.SHA256Hex(plainAgentToken)
		if node.InternalProxyAddr != "" {
			node.Status = model.NodeStatusConnected
		}
	}

	if err := s.db.Create(node).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建 VPN 环境失败"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"item": node, "agent_token": plainAgentToken})
}

func (s *Server) HandleAdminUpdateVPN(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var node model.VPNNode
	if err := s.db.First(&node, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "VPN 节点不存在"})
		return
	}
	var req vpnNodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	node.Name = req.Name
	node.ProjectCode = req.ProjectCode
	node.Description = req.Description
	node.DriverType = req.DriverType
	if req.RuntimeMode == model.RuntimeExternal || req.RuntimeMode == model.RuntimeDocker {
		node.RuntimeMode = req.RuntimeMode
	}
	if req.ConfigContent != "" {
		if enc, err := s.cipher.Encrypt(req.ConfigContent); err == nil {
			node.ConfigEncrypted = enc
		}
	}
	if req.InternalProxyAddr != "" {
		node.InternalProxyAddr = req.InternalProxyAddr
	}
	rulesBytes, _ := json.Marshal(req.RouteRules)
	node.RouteRulesJSON = string(rulesBytes)

	s.db.Save(&node)
	c.JSON(http.StatusOK, gin.H{"item": node})
}

func (s *Server) HandleAdminDeleteVPN(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var node model.VPNNode
	if err := s.db.First(&node, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "VPN 节点不存在"})
		return
	}
	if node.RuntimeMode == model.RuntimeDocker && node.ContainerID != "" {
		_ = s.docker.RemoveContainer(c.Request.Context(), node.ContainerID)
	}
	s.db.Where("vpn_node_id = ?", node.ID).Delete(&model.UserVPNPermission{})
	s.db.Delete(&node)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) HandleAdminStartVPN(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var node model.VPNNode
	if err := s.db.First(&node, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "VPN 节点不存在"})
		return
	}
	if node.RuntimeMode == model.RuntimeExternal {
		node.Status = model.NodeStatusConnected
		node.LastError = ""
		s.db.Save(&node)
		c.JSON(http.StatusOK, gin.H{"item": node})
		return
	}

	plainCfg, err := s.cipher.Decrypt(node.ConfigEncrypted)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "解密 VPN 配置失败"})
		return
	}

	cid, proxyAddr, err := s.docker.StartVPNContainer(c.Request.Context(), &node, plainCfg)
	if err != nil {
		node.Status = model.NodeStatusError
		node.LastError = err.Error()
		s.db.Save(&node)
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error(), "item": node})
		return
	}

	now := time.Now()
	node.ContainerID = cid
	node.InternalProxyAddr = proxyAddr
	node.Status = model.NodeStatusConnected
	node.LastError = ""
	node.LastHeartbeatAt = &now
	s.db.Save(&node)
	c.JSON(http.StatusOK, gin.H{"item": node})
}

func (s *Server) HandleAdminStopVPN(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var node model.VPNNode
	if err := s.db.First(&node, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "VPN 节点不存在"})
		return
	}
	if node.RuntimeMode == model.RuntimeDocker && node.ContainerID != "" {
		_ = s.docker.StopContainer(c.Request.Context(), node.ContainerID)
	}
	node.Status = model.NodeStatusStopped
	s.db.Save(&node)
	c.JSON(http.StatusOK, gin.H{"item": node})
}

func (s *Server) HandleAdminVPNLogs(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var node model.VPNNode
	if err := s.db.First(&node, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "VPN 节点不存在"})
		return
	}
	if node.RuntimeMode != model.RuntimeDocker || node.ContainerID == "" {
		c.JSON(http.StatusOK, gin.H{"logs": "外置节点或未启动容器，无 Docker 日志"})
		return
	}
	logs, err := s.docker.TailLogs(c.Request.Context(), node.ContainerID, 150)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"logs": logs})
}

func (s *Server) HandleAdminAuditLogs(c *gin.Context) {
	var logs []model.AuditLog
	s.db.Order("id desc").Limit(200).Find(&logs)
	c.JSON(http.StatusOK, gin.H{"items": logs})
}

// ---------- External VM Agent Heartbeat ----------

type agentHeartbeatReq struct {
	ProxyAddr string `json:"proxy_addr" binding:"required"`
	Status    string `json:"status"`
}

func (s *Server) HandleAgentHeartbeat(c *gin.Context) {
	token := c.GetHeader("X-Agent-Token")
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "缺少 X-Agent-Token"})
		return
	}
	var node model.VPNNode
	if err := s.db.Where("agent_token_hash = ?", crypto.SHA256Hex(token)).First(&node).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "无效的 Agent Token"})
		return
	}
	var req agentHeartbeatReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	now := time.Now()
	node.InternalProxyAddr = req.ProxyAddr
	if req.Status == "" {
		node.Status = model.NodeStatusConnected
	} else {
		node.Status = req.Status
	}
	node.LastHeartbeatAt = &now
	s.db.Save(&node)
	c.JSON(http.StatusOK, gin.H{"ok": true, "node_id": node.ID})
}
