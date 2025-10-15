package account

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Account 账户表
type Account struct {
	ID           string     `gorm:"primaryKey;type:char(36);comment:主键UUID"`
	Username     string     `gorm:"size:64;uniqueIndex:uk_account_username;not null;comment:用户名"`
	PasswordHash string     `gorm:"size:255;not null;comment:密码Hash" json:"-"`
	Role         int        `gorm:"type:tinyint;not null;default:1;comment:角色 0管理员 1普通用户"`
	Status       int        `gorm:"type:tinyint;not null;default:1;comment:状态 0禁用 1启用"`
	IsDeleted    int        `gorm:"type:tinyint;not null;default:0;index:idx_is_deleted;comment:是否已删除 0未删除 1已删除"`
	LastLoginAt  *time.Time `gorm:"comment:最后登录时间"`
	CreatedAt    time.Time  `gorm:"not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
	UpdatedAt    time.Time  `gorm:"not null;default:CURRENT_TIMESTAMP;comment:更新时间"`
}

// TableName 指定表名
func (Account) TableName() string {
	return "account"
}

// BeforeCreate GORM钩子：创建前自动生成UUID
func (a *Account) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	return nil
}

// ListQuery 账户查询参数
type ListQuery struct {
	UsernameLike string // 用户名模糊匹配
	Status       *int   // 状态 0禁用 1启用
	Role         *int   // 角色 0管理员 1普通用户
	IsDeleted    *int   // 是否已删除 0未删除 1已删除
	Limit        int    // 分页大小
	Offset       int    // 分页偏移
}

// 角色常量
const (
	RoleAdmin = 0 // 管理员
	RoleUser  = 1 // 普通用户
)

// 状态常量
const (
	StatusDisabled = 0 // 禁用
	StatusEnabled  = 1 // 启用
)

// 删除标记常量
const (
	NotDeleted = 0 // 未删除
	Deleted    = 1 // 已删除
)
