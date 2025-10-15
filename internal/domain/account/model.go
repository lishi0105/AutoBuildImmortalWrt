package account

import (
	"time"

	"github.com/google/uuid"
)

// Account 账户表
type Account struct {
	ID           string     `gorm:"primaryKey;type:char(36);column:id"`
	Username     string     `gorm:"size:64;uniqueIndex:uk_account_username;not null;comment:用户名;column:username"`
	PasswordHash string     `gorm:"size:255;not null;comment:密码Hash;column:password_hash" json:"-"`
	Role         int        `gorm:"not null;default:1;comment:角色 0管理员 1用户;column:role"`
	Status       int        `gorm:"not null;default:1;comment:状态 0禁用 1启用;column:status"`
	IsDeleted    int        `gorm:"not null;default:0;comment:是否已删除 0未删除 1已删除;column:is_deleted"`
	LastLoginAt  *time.Time `gorm:"comment:最后登录时间;column:last_login_at"`
	CreatedAt    time.Time  `gorm:"autoCreateTime;column:created_at"`
	UpdatedAt    time.Time  `gorm:"autoUpdateTime;column:updated_at"`
}

func (a *Account) TableName() string {
	return "account"
}

func (a *Account) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	return nil
}

// ListQuery 账户查询参数
type ListQuery struct {
	UsernameLike string // 模糊匹配
	EmailLike    string
	Status       *int
	Role         *int
	Limit        int
	Offset       int
}