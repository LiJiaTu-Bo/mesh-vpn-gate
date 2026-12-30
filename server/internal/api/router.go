package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) BuildRouter() *gin.Engine {
	r := gin.Default()
	r.Use(CORSMiddleware())

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/login", s.HandleLogin)
		v1.POST("/agent/heartbeat", s.HandleAgentHeartbeat)
		v1.GET("/sub/clash", s.HandleClashSubscription)

		authed := v1.Group("")
		authed.Use(AuthMiddleware(s.cfg.JWTSecret, s.db))
		{
			authed.POST("/auth/logout", s.HandleLogout)
			authed.GET("/me", s.HandleMe)
			authed.GET("/me/vpns", s.HandleMyVPNs)
			authed.POST("/me/singbox-config", s.HandleGenerateSingboxConfig)
			authed.POST("/me/clash-config", s.HandleGenerateClashConfig)

			admin := authed.Group("/admin")
			admin.Use(RequireAdmin())
			{
				admin.GET("/users", s.HandleAdminListUsers)
				admin.POST("/users", s.HandleAdminCreateUser)
				admin.PUT("/users/:id", s.HandleAdminUpdateUser)
				admin.PUT("/users/:id/permissions", s.HandleAdminSetPermissions)

				admin.GET("/vpns", s.HandleAdminListVPNs)
				admin.POST("/vpns", s.HandleAdminCreateVPN)
				admin.PUT("/vpns/:id", s.HandleAdminUpdateVPN)
				admin.DELETE("/vpns/:id", s.HandleAdminDeleteVPN)
				admin.POST("/vpns/:id/start", s.HandleAdminStartVPN)
				admin.POST("/vpns/:id/stop", s.HandleAdminStopVPN)
				admin.GET("/vpns/:id/logs", s.HandleAdminVPNLogs)

				admin.GET("/audit-logs", s.HandleAdminAuditLogs)
			}
		}
	}

	return r
}
