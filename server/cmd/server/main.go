package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"vpn-manage/server/internal/api"
	"vpn-manage/server/internal/config"
	"vpn-manage/server/internal/crypto"
	"vpn-manage/server/internal/db"
	"vpn-manage/server/internal/docker"
	"vpn-manage/server/internal/gateway"
)

func main() {
	cfg := config.Load()

	cipher, err := crypto.NewCipher(cfg.EncryptionKeyHex)
	if err != nil {
		log.Fatalf("初始化加密模块失败: %v", err)
	}

	database, err := db.Init(cfg)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}

	dockerMgr := docker.NewManager(cfg.DockerSocket, cfg.DockerNetwork)
	gw := gateway.NewGateway(database, cfg.GatewayAddr, cfg.GatewayTLS, cfg.GatewayTLSCert, cfg.GatewayTLSKey)
	srv := api.NewServer(cfg, database, cipher, dockerMgr, gw)
	router := srv.BuildRouter()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := gw.Start(ctx); err != nil {
			log.Fatalf("转发网关异常退出: %v", err)
		}
	}()

	httpServer := &http.Server{
		Addr:    cfg.APIAddr,
		Handler: router,
	}

	go func() {
		log.Printf("[API] 管控 API 服务已监听 %s", cfg.APIAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("API 服务异常退出: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("[SHUTDOWN] 收到退出信号，正在优雅关闭服务...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)
}
