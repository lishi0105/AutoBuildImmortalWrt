package main

import (
	"fmt"
	"log"

	"food-management/internal/domain/account"
	"food-management/internal/domain/dict"
	"food-management/internal/infrastructure/database"
)

func main() {
	// 连接数据库
	cfg := database.DefaultConfig()
	db, err := database.NewDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 可选：自动迁移（开发环境）
	// if err := database.AutoMigrate(db); err != nil {
	// 	log.Fatalf("Failed to migrate database: %v", err)
	// }

	fmt.Println("数据库连接成功！")

	// 示例：创建单位字典
	unit := &dict.Unit{
		Name: "公斤",
		Sort: 1,
	}
	if err := db.Create(unit).Error; err != nil {
		log.Printf("创建单位失败: %v", err)
	} else {
		fmt.Printf("创建单位成功: ID=%s, Name=%s\n", unit.ID, unit.Name)
	}

	// 示例：创建规格字典
	spec := &dict.Spec{
		Name: "500g",
		Sort: 1,
	}
	if err := db.Create(spec).Error; err != nil {
		log.Printf("创建规格失败: %v", err)
	} else {
		fmt.Printf("创建规格成功: ID=%s, Name=%s\n", spec.ID, spec.Name)
	}

	// 示例：创建餐次
	meal := &dict.MealTime{
		Name: "早餐",
		Sort: 1,
	}
	if err := db.Create(meal).Error; err != nil {
		log.Printf("创建餐次失败: %v", err)
	} else {
		fmt.Printf("创建餐次成功: ID=%s, Name=%s\n", meal.ID, meal.Name)
	}

	// 示例：创建品类
	category := &dict.Category{
		Name: "蔬菜",
		Code: "VEG",
	}
	if err := db.Create(category).Error; err != nil {
		log.Printf("创建品类失败: %v", err)
	} else {
		fmt.Printf("创建品类成功: ID=%s, Name=%s, Code=%s\n", category.ID, category.Name, category.Code)
	}

	// 示例：创建账户（注意：实际使用中应该加密密码）
	acc := &account.Account{
		Username:     "admin",
		PasswordHash: "hashed_password_here", // 实际应使用bcrypt等加密
		Role:         account.RoleAdmin,
		Status:       account.StatusEnabled,
	}
	if err := db.Create(acc).Error; err != nil {
		log.Printf("创建账户失败: %v", err)
	} else {
		fmt.Printf("创建账户成功: ID=%s, Username=%s, Role=%d\n", acc.ID, acc.Username, acc.Role)
	}

	// 查询示例：查询未删除的单位
	var units []dict.Unit
	if err := db.Where("is_deleted = ?", 0).Order("sort").Find(&units).Error; err != nil {
		log.Printf("查询单位失败: %v", err)
	} else {
		fmt.Printf("\n查询到 %d 个单位:\n", len(units))
		for _, u := range units {
			fmt.Printf("  - %s (Sort: %d)\n", u.Name, u.Sort)
		}
	}

	// 软删除示例
	if err := db.Model(&unit).Update("is_deleted", 1).Error; err != nil {
		log.Printf("软删除失败: %v", err)
	} else {
		fmt.Printf("\n软删除单位成功: %s\n", unit.Name)
	}
}
