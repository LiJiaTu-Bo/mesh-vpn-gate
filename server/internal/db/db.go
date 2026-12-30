package db

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"vpn-manage/server/internal/config"
	"vpn-manage/server/internal/model"
)

// Init 初始化数据库连接、自动迁移表结构并创建默认管理员
func Init(cfg *config.Config) (*gorm.DB, error) {
	var dialector gorm.Dialector
	switch cfg.DBDriver {
	case "postgres", "postgresql":
		dialector = postgres.Open(cfg.DBDsn)
	default:
		if dir := filepath.Dir(cfg.DBDsn); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("创建 SQLite 数据目录失败: %w", err)
			}
		}
		dialector = sqlite.Open(cfg.DBDsn)
	}

	database, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	if err := database.AutoMigrate(
		&model.User{},
		&model.VPNNode{},
		&model.UserVPNPermission{},
		&model.ClientSession{},
		&model.AuditLog{},
	); err != nil {
		return nil, fmt.Errorf("自动迁移数据表失败: %w", err)
	}

	if err := seedAdmin(database, cfg); err != nil {
		return nil, err
	}

	return database, nil
}

func seedAdmin(database *gorm.DB, cfg *config.Config) error {
	var count int64
	if err := database.Model(&model.User{}).Where("role = ?", model.RoleAdmin).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.DefaultAdminPass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	admin := &model.User{
		Username:     cfg.DefaultAdminUser,
		PasswordHash: string(hash),
		DisplayName:  "系统管理员",
		Role:         model.RoleAdmin,
		Status:       model.UserStatusActive,
	}
	if err := database.Create(admin).Error; err != nil {
		return err
	}
	log.Printf("[INIT] 已创建默认管理员账号: %s（首次登录后请尽快修改密码）", cfg.DefaultAdminUser)
	return nil
}
