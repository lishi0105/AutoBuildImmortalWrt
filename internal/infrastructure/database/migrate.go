package database

import (
	"food-management/internal/domain/account"
	"food-management/internal/domain/dict"

	"gorm.io/gorm"
)

// AutoMigrate 自动迁移所有模型（仅用于开发环境）
// 生产环境建议使用SQL脚本进行迁移
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		// 字典表
		&dict.Unit{},
		&dict.Spec{},
		&dict.MealTime{},
		&dict.Category{},

		// 账户表
		&account.Account{},
	)
}
