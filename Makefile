.PHONY: help init-db run build test clean

help:
	@echo "可用命令:"
	@echo "  make init-db    - 初始化数据库"
	@echo "  make run        - 运行示例程序"
	@echo "  make build      - 编译程序"
	@echo "  make test       - 运行测试"
	@echo "  make clean      - 清理构建文件"

init-db:
	@echo "正在初始化数据库..."
	@mysql -u root -p < scripts/init/00_db_users.sql
	@mysql -u root -p < scripts/init/01_base_dicts.sql
	@mysql -u root -p < scripts/init/20_account_domain.sql
	@echo "数据库初始化完成！"

run:
	@echo "运行示例程序..."
	@go run cmd/example/main.go

build:
	@echo "编译程序..."
	@go build -o bin/example cmd/example/main.go
	@echo "编译完成！二进制文件: bin/example"

test:
	@echo "运行测试..."
	@go test -v ./...

clean:
	@echo "清理构建文件..."
	@rm -rf bin/
	@echo "清理完成！"

deps:
	@echo "下载依赖..."
	@go mod download
	@echo "依赖下载完成！"

tidy:
	@echo "整理依赖..."
	@go mod tidy
	@echo "依赖整理完成！"
