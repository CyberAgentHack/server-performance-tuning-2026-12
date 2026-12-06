default: help

.PHONY: help
help: ## コマンドの一覧を表示する
	@grep -hE '^[a-zA-Z0-9_-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "  make %-10s %s\n", $$1, $$2}'

# --- Docker で動かす ---

.PHONY: up
up: ## 全部を起動する (コードを保存すると、air が数秒で作り直して入れ替える。ログは make logs)
	docker compose up -d --build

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

# --- 負荷試験用 EC2 ---

# 自分の GitHub ID を書く (空のままだと make ec2 は案内を出して止まる)
-include .env.local

AWS_REGION ?= ap-northeast-1
AWS_PROFILE ?= $(GITHUB_ID)
export AWS_REGION AWS_PROFILE

.PHONY: ec2
ec2: ## 負荷試験用 EC2 に SSM で入る (.env.local の GITHUB_ID を使う)
	@test -n "$(GITHUB_ID)" || { echo "Set GITHUB_ID=<your GitHub ID> in .env.local"; exit 1; }
	@INSTANCE_ID=$$(aws ec2 describe-instances \
		--filters "Name=tag:Name,Values=$(GITHUB_ID)-loadtest-ec2" \
		--query 'Reservations[0].Instances[0].InstanceId' \
		--output text); \
	if [ -z "$$INSTANCE_ID" ] || [ "$$INSTANCE_ID" = "None" ]; then \
		echo "EC2 not found: $(GITHUB_ID)-loadtest-ec2"; exit 1; \
	fi; \
	printf '\033[36m%s\033[0m\n' "Connecting to load-test EC2"; \
	printf '\033[36m%s\033[0m\n' "Name : $(GITHUB_ID)-loadtest-ec2"; \
	printf '\033[36m%s\033[0m\n' "ID   : $$INSTANCE_ID"; \
	printf '\033[36m%s\033[0m\n' "Exit : exit (or Ctrl-D)"; \
	echo; \
	aws ssm start-session --target $$INSTANCE_ID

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
