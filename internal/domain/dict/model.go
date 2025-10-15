package dict

import (
	"time"

	"github.com/google/uuid"
)

// Unit 单位字典（如 斤/公斤/包/瓶/袋/条）
type Unit struct {
	ID        string    `gorm:"primaryKey;type:char(36);column:id"`
	Name      string    `gorm:"size:32;not null;uniqueIndex:uk_unit_name;comment:单位;column:name"`
	Sort      int       `gorm:"not null;default:0;index:idx_sort;comment:排序码;column:sort"`
	IsDeleted int       `gorm:"not null;default:0;index:idx_is_deleted;comment:是否已删除;column:is_deleted"`
	CreatedAt time.Time `gorm:"autoCreateTime;column:created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime;column:updated_at"`
}

func (u *Unit) TableName() string {
	return "base_unit"
}

func (u *Unit) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.NewString()
	}
	return nil
}

// Spec 规格字典（如 新鲜散装/新鲜/新鲜不傻/500g/180g）
type Spec struct {
	ID        string    `gorm:"primaryKey;type:char(36);column:id"`
	Name      string    `gorm:"size:32;not null;uniqueIndex:uk_spec_name;comment:规格;column:name"`
	Sort      int       `gorm:"not null;default:0;index:idx_sort;comment:排序码;column:sort"`
	IsDeleted int       `gorm:"not null;default:0;index:idx_is_deleted;comment:是否已删除;column:is_deleted"`
	CreatedAt time.Time `gorm:"autoCreateTime;column:created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime;column:updated_at"`
}

func (s *Spec) TableName() string {
	return "base_spec"
}

func (s *Spec) BeforeCreate(tx *gorm.DB) error {
	if s.ID == "" {
		s.ID = uuid.NewString()
	}
	return nil
}

// MealTime 餐次字典（如 早餐/午餐/晚餐）
type MealTime struct {
	ID        string    `gorm:"primaryKey;type:char(36);column:id"`
	Name      string    `gorm:"size:32;not null;uniqueIndex:uk_menu_meal_name;comment:餐次名称;column:name"`
	Sort      int       `gorm:"not null;default:0;index:idx_sort;comment:排序码;column:sort"`
	IsDeleted int       `gorm:"not null;default:0;index:idx_is_deleted;comment:软删标记;column:is_deleted"`
	CreatedAt time.Time `gorm:"autoCreateTime;column:created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime;column:updated_at"`
}

func (m *MealTime) TableName() string {
	return "menu_meal"
}

func (m *MealTime) BeforeCreate(tx *gorm.DB) error {
	if m.ID == "" {
		m.ID = uuid.NewString()
	}
	return nil
}

// Category 商品品类字典（如 蔬菜/肉类/调味品 等）
type Category struct {
	ID        string    `gorm:"primaryKey;type:char(36);column:id"`
	Name      string    `gorm:"size:64;not null;uniqueIndex:uq_category_name;comment:品类名称;column:name"`
	Code      *string   `gorm:"size:64;comment:品类编码;column:code"`
	IsDeleted int       `gorm:"not null;default:0;comment:软删标记;column:is_deleted"`
	CreatedAt time.Time `gorm:"autoCreateTime;column:created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime;column:updated_at"`
}

func (c *Category) TableName() string {
	return "base_category"
}

func (c *Category) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.NewString()
	}
	return nil
}