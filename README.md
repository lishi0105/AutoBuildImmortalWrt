# 食品/物资管理系统

一个基于Go和MySQL的食品/物资管理系统，包含完整的数据库设计和领域模型实现。

## 📚 文档导航

- **[快速开始](QUICKSTART.md)** - 快速上手指南，包含安装、配置、运行步骤
- **[修复说明](FIXES.md)** - 详细的问题修复说明和技术细节
- **[总结报告](SUMMARY.md)** - 完整的修复总结和验证清单
- **[文件清单](PROJECT_FILES.md)** - 所有文件的详细说明

## 项目结构

```
.
├── scripts/
│   └── init/              # 数据库初始化脚本
│       ├── 00_db_users.sql      # 创建数据库和用户
│       ├── 01_base_dicts.sql    # 创建字典表
│       └── 20_account_domain.sql # 创建账户表
├── internal/
│   └── domain/
│       ├── dict/          # 字典领域模型
│       │   └── model.go   # 单位/规格/餐次/品类字典
│       └── account/       # 账户领域模型
│           └── model.go   # 账户模型
├── go.mod
└── README.md
```

## 数据库结构

### 字典表

1. **base_unit** - 单位字典（斤/公斤/包/瓶/袋/条等）
2. **base_spec** - 规格字典（新鲜散装/新鲜/500g/180g等）
3. **menu_meal** - 餐次字典（早餐/午餐/晚餐等）
4. **base_category** - 品类字典（蔬菜/肉类/调味品等）

### 账户表

- **account** - 用户账户表

## 模型说明

### 统一软删除策略

所有表都使用 `is_deleted` 字段进行软删除：
- `0` - 未删除（有效）
- `1` - 已删除

### 角色定义（Account）

- `0` - 管理员
- `1` - 普通用户

### 状态定义（Account）

- `0` - 禁用
- `1` - 启用

## 数据库初始化

```bash
# 按顺序执行SQL脚本
mysql -u root -p < scripts/init/00_db_users.sql
mysql -u root -p < scripts/init/01_base_dicts.sql
mysql -u root -p < scripts/init/20_account_domain.sql
```

## 主要修复点

1. **统一表名映射**：为所有模型添加了 `TableName()` 方法，明确指定对应的SQL表名
2. **统一软删除**：所有模型都使用 `is_deleted` 字段（TINYINT），不使用GORM的DeletedAt
3. **统一字段定义**：确保Go模型与SQL表结构完全一致
4. **角色和状态常量**：在Account模型中添加了清晰的常量定义
5. **添加Category模型**：补充了SQL中存在但Go代码缺失的品类字典模型
6. **规范注释**：为所有字段添加了中文注释，与SQL保持一致

## 依赖

- Go 1.21+
- GORM v1.25.11
- MySQL Driver for GORM
- UUID Generator

## 快速开始

```bash
# 1. 初始化数据库
make init-db

# 2. 下载依赖
go mod download

# 3. 运行示例程序
make run
```

详细说明请查看 [QUICKSTART.md](QUICKSTART.md)

## 主要文件

- `scripts/init/*.sql` - 数据库初始化脚本
- `internal/domain/dict/model.go` - 字典模型（单位、规格、餐次、品类）
- `internal/domain/account/model.go` - 账户模型
- `internal/infrastructure/database/` - 数据库连接和迁移
- `cmd/example/main.go` - 完整的使用示例

## 验证清单

- [x] SQL脚本与Go模型完全对齐
- [x] 所有表名通过TableName()正确映射
- [x] 统一使用is_deleted进行软删除
- [x] 字段类型、长度、默认值一致
- [x] 添加了缺失的Category模型
- [x] 角色和状态定义统一
- [x] 完整的中文注释
- [x] 代码可编译运行

## 贡献者

修复完成时间：2025-10-15  
修复状态：✅ 全部完成
