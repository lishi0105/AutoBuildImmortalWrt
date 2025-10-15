# 数据库模型修复说明

## 修复的问题

### 1. 字典模型 (internal/domain/dict/model.go)

**修复前的问题：**
- `Unit` 模型使用了 `IsDeleted` 字段，但数据库中使用的是 `is_deleted`
- `Spec` 模型使用了 GORM 的软删除 `DeletedAt`，但数据库中使用的是 `is_deleted` 字段
- `MealTime` 模型名称与数据库表名 `menu_meal` 不匹配
- 缺少 `base_category` 表对应的模型

**修复后的改进：**
- ✅ 统一使用 `is_deleted` 字段进行软删除，而不是 GORM 的 `DeletedAt`
- ✅ 添加了 `TableName()` 方法明确指定表名
- ✅ 添加了 `column` 标签确保字段映射正确
- ✅ 添加了缺失的 `Category` 模型
- ✅ 所有模型都添加了 `BeforeCreate` 钩子来自动生成 UUID

### 2. 账户模型 (internal/domain/account/model.go)

**修复前的问题：**
- 数据库字段名与模型字段名不匹配（如 `password_hash` vs `PasswordHash`）
- 缺少一些数据库字段的映射

**修复后的改进：**
- ✅ 添加了 `column` 标签确保字段映射正确
- ✅ 添加了 `TableName()` 方法明确指定表名
- ✅ 字段类型和约束与数据库完全匹配
- ✅ 保留了 `ListQuery` 结构体用于查询参数

## 数据库结构

### 字典表
- `base_unit` - 单位字典
- `base_spec` - 规格字典  
- `menu_meal` - 餐次字典
- `base_category` - 品类字典

### 业务表
- `account` - 账户表

## 使用说明

1. 所有模型都使用 UUID 作为主键
2. 使用 `is_deleted` 字段进行软删除，而不是 GORM 的 `DeletedAt`
3. 所有模型都有 `created_at` 和 `updated_at` 时间戳
4. 模型字段通过 `column` 标签与数据库字段精确映射

## 注意事项

- 确保在 GORM 配置中正确设置数据库连接
- 所有模型都实现了 `BeforeCreate` 钩子来自动生成 UUID
- 软删除逻辑需要手动处理，不能依赖 GORM 的软删除功能