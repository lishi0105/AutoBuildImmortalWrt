package account

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Account corresponds to table `account` defined in SQL
// Fields and constraints are aligned with 20_account_domain.sql
// Note: Email is not present in SQL so omitted here
// Status/Role/IsDeleted default values match schema
// LastLoginAt is nullable

type Account struct {
	ID           string     `gorm:"column:id;primaryKey;type:char(36)"`
	Username     string     `gorm:"column:username;size:64;not null;uniqueIndex:uk_account_username"`
	PasswordHash string     `gorm:"column:password_hash;size:255;not null" json:"-"`
	Role         int        `gorm:"column:role;not null;default:1;comment:角色 0管理员 1用户"`
	Status       int        `gorm:"column:status;not null;default:1;comment:状态 0禁用 1启用"`
	IsDeleted    int        `gorm:"column:is_deleted;not null;default:0;comment:是否已删除 0未删除 1已删除"`
	LastLoginAt  *time.Time `gorm:"column:last_login_at"`
	CreatedAt    time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    time.Time  `gorm:"column:updated_at;autoUpdateTime"`
}

func (Account) TableName() string { return "account" }

func (a *Account) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	return nil
}

// ListQuery is a helper for building query filters
// It includes pagination fields

type ListQuery struct {
	UsernameLike string
	Status       *int
	Role         *int
	Limit        int
	Offset       int
}
