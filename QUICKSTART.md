# 快速开始指南

## 环境要求

- Go 1.21+
- MySQL 5.7+ 或 MySQL 8.0+
- Make（可选）

## 安装步骤

### 1. 克隆或下载项目

```bash
cd /path/to/food-management
```

### 2. 安装Go依赖

```bash
go mod download
# 或
make deps
```

### 3. 配置数据库

编辑 `scripts/init/00_db_users.sql`，根据需要修改数据库密码：

```sql
CREATE USER IF NOT EXISTS 'food_user'@'%' IDENTIFIED BY 'YourPassword';
```

### 4. 初始化数据库

**方式一：使用Makefile（推荐）**

```bash
make init-db
# 需要输入MySQL root密码
```

**方式二：手动执行SQL脚本**

```bash
mysql -u root -p < scripts/init/00_db_users.sql
mysql -u root -p < scripts/init/01_base_dicts.sql
mysql -u root -p < scripts/init/20_account_domain.sql
```

### 5. 配置数据库连接

编辑 `internal/infrastructure/database/db.go` 中的 `DefaultConfig()` 函数：

```go
func DefaultConfig() *Config {
    return &Config{
        Host:     "localhost",
        Port:     3306,
        User:     "food_user",
        Password: "YourPassword",  // 修改为实际密码
        Database: "main",
        Charset:  "utf8mb4",
        TimeZone: "Asia/Shanghai",
    }
}
```

或者在代码中创建自定义配置：

```go
cfg := &database.Config{
    Host:     os.Getenv("DB_HOST"),
    Port:     3306,
    User:     os.Getenv("DB_USER"),
    Password: os.Getenv("DB_PASSWORD"),
    Database: "main",
    Charset:  "utf8mb4",
    TimeZone: "Asia/Shanghai",
}
```

## 运行示例程序

```bash
make run
# 或
go run cmd/example/main.go
```

## 基本使用示例

### 连接数据库

```go
package main

import (
    "food-management/internal/infrastructure/database"
    "log"
)

func main() {
    cfg := database.DefaultConfig()
    db, err := database.NewDB(cfg)
    if err != nil {
        log.Fatal(err)
    }
    
    // 使用db进行操作...
}
```

### 创建字典数据

```go
import "food-management/internal/domain/dict"

// 创建单位
unit := &dict.Unit{
    Name: "公斤",
    Sort: 1,
}
db.Create(unit)

// 创建规格
spec := &dict.Spec{
    Name: "500g",
    Sort: 1,
}
db.Create(spec)

// 创建餐次
meal := &dict.MealTime{
    Name: "早餐",
    Sort: 1,
}
db.Create(meal)

// 创建品类
category := &dict.Category{
    Name: "蔬菜",
    Code: "VEG",
}
db.Create(category)
```

### 创建账户

```go
import (
    "food-management/internal/domain/account"
    "golang.org/x/crypto/bcrypt"
)

// 加密密码
password := "admin123"
hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

// 创建管理员账户
admin := &account.Account{
    Username:     "admin",
    PasswordHash: string(hashedPassword),
    Role:         account.RoleAdmin,
    Status:       account.StatusEnabled,
}
db.Create(admin)
```

### 查询数据

```go
// 查询所有未删除的单位
var units []dict.Unit
db.Where("is_deleted = ?", 0).Order("sort").Find(&units)

// 分页查询账户
var accounts []account.Account
query := &account.ListQuery{
    UsernameLike: "admin",
    Status:       &account.StatusEnabled,
    Limit:        10,
    Offset:       0,
}

db.Where("is_deleted = ?", 0).
    Where("username LIKE ?", "%"+query.UsernameLike+"%").
    Where("status = ?", *query.Status).
    Limit(query.Limit).
    Offset(query.Offset).
    Find(&accounts)
```

### 更新数据

```go
// 更新单位排序
db.Model(&unit).Update("sort", 10)

// 更新账户最后登录时间
now := time.Now()
db.Model(&admin).Update("last_login_at", &now)
```

### 软删除

```go
// 软删除单位
db.Model(&unit).Update("is_deleted", 1)

// 恢复已删除的单位
db.Model(&unit).Update("is_deleted", 0)
```

## 常用Make命令

```bash
make help      # 显示帮助信息
make init-db   # 初始化数据库
make run       # 运行示例程序
make build     # 编译程序
make test      # 运行测试
make clean     # 清理构建文件
make deps      # 下载依赖
make tidy      # 整理依赖
```

## 数据库表结构

### 字典表

1. **base_unit** - 单位字典
   - 主要字段：id, name, sort, is_deleted

2. **base_spec** - 规格字典
   - 主要字段：id, name, sort, is_deleted

3. **menu_meal** - 餐次字典
   - 主要字段：id, name, sort, is_deleted

4. **base_category** - 品类字典
   - 主要字段：id, name, code, is_deleted

### 账户表

- **account** - 用户账户
  - 主要字段：id, username, password_hash, role, status, is_deleted, last_login_at

## 注意事项

1. **软删除**：所有表都使用 `is_deleted` 字段，不使用GORM的DeletedAt
2. **UUID主键**：所有表的主键都是UUID（CHAR(36)），通过BeforeCreate钩子自动生成
3. **密码安全**：务必使用bcrypt等算法加密密码，不要存储明文密码
4. **时区**：数据库时区设置为 `+08:00`（北京时间）
5. **字符集**：使用 `utf8mb4` 字符集，支持emoji和特殊字符

## 故障排除

### 连接数据库失败

1. 检查MySQL服务是否运行
2. 验证用户名和密码是否正确
3. 确认数据库已创建
4. 检查网络连接和防火墙设置

### 表不存在

确保已执行数据库初始化脚本：
```bash
make init-db
```

### 依赖下载失败

使用国内镜像：
```bash
export GOPROXY=https://goproxy.cn,direct
go mod download
```
