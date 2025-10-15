# 数据库结构与Go模型修复说明

## 修复的主要问题

### 1. 表名不一致问题

**问题**：
- SQL表名为 `base_unit`，但GORM默认会将Go结构体 `Unit` 映射为 `units`
- SQL表名为 `base_spec`，但GORM默认会将Go结构体 `Spec` 映射为 `specs`
- SQL表名为 `menu_meal`，但GORM默认会将Go结构体 `MealTime` 映射为 `meal_times`

**解决方案**：
为每个模型添加 `TableName()` 方法，显式指定表名：

```go
func (Unit) TableName() string {
    return "base_unit"
}
```

### 2. 软删除策略不一致

**问题**：
- SQL中所有表都使用 `is_deleted TINYINT(1)` 字段
- 原Go代码中，部分模型使用 `IsDeleted int`，部分使用 `DeletedAt gorm.DeletedAt`

**解决方案**：
统一使用 `is_deleted` 字段（TINYINT），不使用GORM的DeletedAt：

```go
IsDeleted int `gorm:"type:tinyint(1);not null;default:0;index:idx_is_deleted;comment:是否已删除 0未删除 1已删除"`
```

### 3. 字段定义不一致

#### Account表问题

**SQL定义**：
```sql
role TINYINT NOT NULL DEFAULT 1 COMMENT '角色 0管理员 1用户'
status TINYINT NOT NULL DEFAULT 1 COMMENT '状态 0禁用 1启用'
```

**原Go代码注释**：
```go
Role   int `comment:0 普通用户 1 超级用户`  // 与SQL不一致！
Status int `comment:0 正常 1 禁用等`      // 与SQL不一致！
```

**解决方案**：
- 统一为SQL定义：`0管理员 1普通用户`，`0禁用 1启用`
- 添加常量定义，避免魔法数字：

```go
const (
    RoleAdmin = 0  // 管理员
    RoleUser  = 1  // 普通用户
)

const (
    StatusDisabled = 0  // 禁用
    StatusEnabled  = 1  // 启用
)
```

#### Account表字段缺失

**问题**：
- 原Go代码包含 `Email` 字段，但SQL中没有定义

**解决方案**：
移除Go模型中的 `Email` 字段，保持与SQL完全一致

### 4. 缺失的模型

**问题**：
SQL中定义了 `base_category` 表，但Go代码中没有对应的 `Category` 模型

**解决方案**：
添加完整的 `Category` 模型：

```go
type Category struct {
    ID        string    `gorm:"primaryKey;type:char(36);comment:主键UUID"`
    Name      string    `gorm:"size:64;not null;uniqueIndex:uq_category_name;comment:品类名称（唯一）"`
    Code      string    `gorm:"size:64;comment:品类编码（选填）"`
    IsDeleted int       `gorm:"type:tinyint(1);not null;default:0;index:idx_is_deleted;comment:软删标记：0=有效,1=已删除"`
    CreatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
    UpdatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP;comment:更新时间"`
}
```

### 5. GORM标签优化

**改进点**：
- 添加完整的字段注释，与SQL保持一致
- 明确指定字段类型（如 `type:char(36)`, `type:tinyint(1)`）
- 添加索引定义（如 `index:idx_is_deleted`）
- 统一唯一索引命名（与SQL中的索引名保持一致）

**示例**：
```go
ID        string `gorm:"primaryKey;type:char(36);comment:主键UUID"`
Name      string `gorm:"size:32;not null;uniqueIndex:uk_unit_name;comment:单位"`
Sort      int    `gorm:"not null;default:0;index:idx_sort;comment:排序码"`
IsDeleted int    `gorm:"type:tinyint(1);not null;default:0;index:idx_is_deleted;comment:是否已删除 0未删除 1已删除"`
```

## 修复后的完整对照表

| SQL表名 | Go结构体 | TableName() | 软删除字段 |
|---------|----------|-------------|-----------|
| base_unit | Unit | base_unit | is_deleted |
| base_spec | Spec | base_spec | is_deleted |
| menu_meal | MealTime | menu_meal | is_deleted |
| base_category | Category | base_category | is_deleted |
| account | Account | account | is_deleted |

## 使用建议

### 1. 软删除操作

不要使用GORM的 `Delete()` 方法，而是更新 `is_deleted` 字段：

```go
// 软删除
db.Model(&unit).Update("is_deleted", 1)

// 查询未删除的记录
db.Where("is_deleted = ?", 0).Find(&units)
```

### 2. 常量使用

使用定义好的常量，避免硬编码：

```go
// 创建管理员账户
account := &Account{
    Username: "admin",
    Role:     account.RoleAdmin,      // 使用常量
    Status:   account.StatusEnabled,  // 使用常量
}
```

### 3. 密码处理

实际使用中应该对密码进行加密：

```go
import "golang.org/x/crypto/bcrypt"

// 加密密码
hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
account.PasswordHash = string(hashedPassword)

// 验证密码
err := bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte("password"))
```

## 项目结构

```
.
├── scripts/init/          # SQL初始化脚本
├── internal/
│   ├── domain/           # 领域模型
│   │   ├── dict/        # 字典模型
│   │   └── account/     # 账户模型
│   └── infrastructure/   # 基础设施
│       └── database/    # 数据库连接
├── cmd/example/          # 示例程序
└── go.mod
```

## 初始化步骤

1. 初始化数据库：
```bash
make init-db
```

2. 下载依赖：
```bash
go mod download
```

3. 运行示例：
```bash
make run
```
