default: help

.PHONY: help
help: ## コマンドの一覧を表示する
	@grep -E '^[a-zA-Z0-9_-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "  make %-10s %s\n", $$1, $$2}'

# --- Docker で動かす ---

.PHONY: up
up: ## 全部を起動する (コードを変えたら、再ビルドして入れ替える)
	docker compose up -d --build

.PHONY: dev
dev: ## 開発用に起動する (コードを保存すると、air が数秒で作り直して入れ替える。ログは make logs)
	docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d --build

.PHONY: down
down: ## 停止する
	docker compose down

.PHONY: reset
reset: ## データを最初の状態に戻して、起動し直す
	docker compose down -v
	docker compose up -d --build

.PHONY: logs
logs: ## アプリのログを見る
	docker compose logs -f app

.PHONY: slowlog
slowlog: ## スロークエリログを見る (100ms 超)
	docker compose exec mysql tail -n 50 /var/lib/mysql/slow.log

.PHONY: mysql
mysql: ## MySQL に接続する
	docker compose exec mysql mysql wsperf

# --- 負荷をかける ---

APP_PORT ?= 8080
TARGET_RATE ?= 20

.PHONY: k6
k6: ## k6 で負荷をかける (TARGET_RATE=2 のように、毎秒の実行回数を変えられる)
	k6 run -e API_BASE_URL=http://localhost:$(APP_PORT) -e TARGET_RATE=$(TARGET_RATE) k6/load-test.js

# --- 開発 ---

.PHONY: test
test:
	go test -race -cover -parallel 4 ./...

.PHONY: generate
generate:
	go generate ${CURDIR}/...

.PHONY: run-local
run-local: ## アプリだけをホストで動かす (先に docker compose up -d mysql valkey external-api)
	@ENV_ENVIRONMENT=local go run main.go
