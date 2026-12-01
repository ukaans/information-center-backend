# 所有命令都从仓库根目录执行；compose 文件在 deploy/ 下。
COMPOSE      := docker compose -f deploy/docker-compose.yml
GO           ?= go
MODULE       := github.com/ukaans/information-center-backend
BIN_DIR      := bin

.PHONY: help up down logs ps migrate migrate-down migrate-reset build run test tidy fmt vet smoke clean

help:
	@echo "make up            启动 mysql+redis+backend+nginx"
	@echo "make down          停止并保留数据卷"
	@echo "make logs          跟踪 backend 日志"
	@echo "make ps            查看容器状态"
	@echo "make migrate       执行数据库迁移（up）"
	@echo "make migrate-down  回滚一个版本"
	@echo "make migrate-reset 回滚全部后重新 up（仅本地）"
	@echo "make build         本地编译到 bin/server"
	@echo "make run           本地直接跑（需自行提供 MYSQL_DSN/REDIS_ADDR/JWT_SECRET）"
	@echo "make test          单元测试 + 依赖方向检查"
	@echo "make smoke         起全栈并跑验收脚本"

up:
	$(COMPOSE) up -d --build mysql redis backend nginx
	@echo "等待 backend 就绪..."
	@for i in $$(seq 1 60); do \
	  if curl -fsS http://localhost:8080/health >/dev/null 2>&1; then echo "backend OK"; break; fi; \
	  sleep 2; \
	done

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f --tail=200 backend

ps:
	$(COMPOSE) ps

MIGRATE_DSN := mysql://$${MYSQL_USER:-app}:$${MYSQL_PASSWORD:-apppass}@tcp(mysql:3306)/$${MYSQL_DATABASE:-opinion}?multiStatements=true

migrate:
	$(COMPOSE) --profile tools run --rm migrate -path=/migrations -database="$(MIGRATE_DSN)" up

migrate-down:
	$(COMPOSE) --profile tools run --rm migrate -path=/migrations -database="$(MIGRATE_DSN)" down 1

migrate-reset:
	$(COMPOSE) --profile tools run --rm migrate -path=/migrations -database="$(MIGRATE_DSN)" down -all
	$(COMPOSE) --profile tools run --rm migrate -path=/migrations -database="$(MIGRATE_DSN)" up

build:
	mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 $(GO) build -trimpath -o $(BIN_DIR)/server ./cmd/server

run:
	$(GO) run ./cmd/server

test:
	$(GO) vet ./...
	$(GO) test ./... -count=1
	bash scripts/check-deps.sh

tidy:
	$(GO) mod tidy

fmt:
	gofmt -w . && $(GO) mod tidy

vet:
	$(GO) vet ./...

smoke:
	bash scripts/smoke.sh

clean:
	rm -rf $(BIN_DIR)
