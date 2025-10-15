package dict

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Unit 单位字典（斤/公斤/包/瓶/袋/条等）
type Unit struct {
	ID        string    `gorm:"primaryKey;type:char(36);comment:主键UUID"`
	Name      string    `gorm:"size:32;not null;uniqueIndex:uk_unit_name;comment:单位"`
	Sort      int       `gorm:"not null;default:0;index:idx_sort;comment:排序码"`
	IsDeleted int       `gorm:"type:tinyint(1);not null;default:0;index:idx_is_deleted;comment:是否已删除 0未删除 1已删除"`
	CreatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
	UpdatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP;comment:更新时间"`
}

// TableName 指定表名
func (Unit) TableName() string {
	return "base_unit"
}

// BeforeCreate GORM钩子：创建前自动生成UUID
func (u *Unit) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.NewString()
	}
	return nil
}

// Spec 规格字典（新鲜散装/新鲜/500g/180g等）
type Spec struct {
	ID        string    `gorm:"primaryKey;type:char(36);comment:主键UUID"`
	Name      string    `gorm:"size:32;not null;uniqueIndex:uk_spec_name;comment:规格"`
	Sort      int       `gorm:"not null;default:0;index:idx_sort;comment:排序码"`
	IsDeleted int       `gorm:"type:tinyint(1);not null;default:0;index:idx_is_deleted;comment:是否已删除 0未删除 1已删除"`
	CreatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
	UpdatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP;comment:更新时间"`
}

// TableName 指定表名
func (Spec) TableName() string {
	return "base_spec"
}

// BeforeCreate GORM钩子：创建前自动生成UUID
func (s *Spec) BeforeCreate(tx *gorm.DB) error {
	if s.ID == "" {
		s.ID = uuid.NewString()
	}
	return nil
}

// MealTime 餐次字典（早餐/午餐/晚餐等）
type MealTime struct {
	ID        string    `gorm:"primaryKey;type:char(36);comment:主键UUID"`
	Name      string    `gorm:"size:32;not null;uniqueIndex:uk_menu_meal_name;comment:餐次名称（早餐/午餐/晚餐等）"`
	Sort      int       `gorm:"not null;default:0;index:idx_sort;comment:排序码"`
	IsDeleted int       `gorm:"type:tinyint(1);not null;default:0;index:idx_is_deleted;comment:软删标记：0=有效,1=已删除"`
	CreatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
	UpdatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP;comment:更新时间"`
}

// TableName 指定表名
func (MealTime) TableName() string {
	return "menu_meal"
}

// BeforeCreate GORM钩子：创建前自动生成UUID
func (m *MealTime) BeforeCreate(tx *gorm.DB) error {
	if m.ID == "" {
		m.ID = uuid.NewString()
	}
	return nil
}

// Category 品类字典（蔬菜/肉类/调味品等）
type Category struct {
	ID        string    `gorm:"primaryKey;type:char(36);comment:主键UUID"`
	Name      string    `gorm:"size:64;not null;uniqueIndex:uq_category_name;comment:品类名称（唯一）"`
	Code      string    `gorm:"size:64;comment:品类编码（选填）"`
	IsDeleted int       `gorm:"type:tinyint(1);not null;default:0;index:idx_is_deleted;comment:软删标记：0=有效,1=已删除"`
	CreatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
	UpdatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP;comment:更新时间"`
}

// TableName 指定表名
func (Category) TableName() string {
	return "base_category"
}

// BeforeCreate GORM钩子：创建前自动生成UUID
func (c *Category) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.NewString()
	}
	return nil
}

// ListQuery 通用字典查询参数
type ListQuery struct {
	NameLike  string // 名称模糊匹配
	IsDeleted *int   // 是否已删除 0未删除 1已删除
	Limit     int    // 分页大小
	Offset    int    // 分页偏移
}
