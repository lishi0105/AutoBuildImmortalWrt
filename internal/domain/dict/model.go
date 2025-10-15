package dict

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Unit corresponds to table `base_unit`
type Unit struct {
	ID        string    `gorm:"column:id;primaryKey;type:char(36)"`
	Name      string    `gorm:"column:name;size:32;not null;uniqueIndex:uk_unit_name;comment:单位"`
	Sort      int       `gorm:"column:sort;not null;default:0;index:idx_sort;comment:排序码"`
	IsDeleted int       `gorm:"column:is_deleted;not null;default:0;index:idx_is_deleted;comment:是否已删除"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (Unit) TableName() string { return "base_unit" }

func (u *Unit) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.NewString()
	}
	return nil
}

// Spec corresponds to table `base_spec`
type Spec struct {
	ID        string    `gorm:"column:id;primaryKey;type:char(36)"`
	Name      string    `gorm:"column:name;size:32;not null;uniqueIndex:uk_spec_name;comment:规格"`
	Sort      int       `gorm:"column:sort;not null;default:0;index:idx_sort;comment:排序码"`
	IsDeleted int       `gorm:"column:is_deleted;not null;default:0;index:idx_is_deleted;comment:是否已删除"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (Spec) TableName() string { return "base_spec" }

func (s *Spec) BeforeCreate(tx *gorm.DB) error {
	if s.ID == "" {
		s.ID = uuid.NewString()
	}
	return nil
}

// Meal corresponds to table `menu_meal`
type Meal struct {
	ID        string    `gorm:"column:id;primaryKey;type:char(36)"`
	Name      string    `gorm:"column:name;size:32;not null;uniqueIndex:uk_menu_meal_name;comment:餐次名称（早餐/午餐/晚餐等）"`
	Sort      int       `gorm:"column:sort;not null;default:0;index:idx_sort;comment:排序码"`
	IsDeleted int       `gorm:"column:is_deleted;not null;default:0;index:idx_is_deleted;comment:软删标记"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (Meal) TableName() string { return "menu_meal" }

func (m *Meal) BeforeCreate(tx *gorm.DB) error {
	if m.ID == "" {
		m.ID = uuid.NewString()
	}
	return nil
}

// Category corresponds to table `base_category`
type Category struct {
	ID        string    `gorm:"column:id;primaryKey;type:char(36)"`
	Name      string    `gorm:"column:name;size:64;not null;uniqueIndex:uq_category_name;comment:品类名称（唯一）"`
	Code      *string   `gorm:"column:code;size:64;comment:品类编码（选填）"`
	IsDeleted int       `gorm:"column:is_deleted;not null;default:0;comment:软删标记"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (Category) TableName() string { return "base_category" }

func (c *Category) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.NewString()
	}
	return nil
}
