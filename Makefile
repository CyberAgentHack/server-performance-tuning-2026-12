default: help

.PHONY: help
help:
	@grep -hE '^\.PHONY:' $(MAKEFILE_LIST) | awk '{printf "  make %s\n", $$2}'

.PHONY: up
up:
	docker compose up -d --build

.PHONY: down
down:
	docker compose down

.PHONY: reset
reset:
	docker compose down -v
	docker compose up -d --build

.PHONY: logs
logs:
	docker compose logs -f app

.PHONY: slowlog
slowlog:
	docker compose exec mysql tail -n 50 /var/lib/mysql/slow.log

.PHONY: mysql
mysql:
	docker compose exec mysql mysql wsperf

.PHONY: run-local
run-local:
	@ENV_ENVIRONMENT=local go run main.go

.PHONY: test
test:
	docker compose run --rm --no-deps app go test -cover -parallel 4 ./...

.PHONY: fmt
fmt:
	docker compose run --rm --no-deps app go fmt ./...

.PHONY: lint
lint:
	docker compose run --rm --no-deps app go vet ./...

.PHONY: generate
generate:
	docker compose run --rm --no-deps app go generate ./...

APP_PORT ?= 8080
TARGET_RATE ?= 20

.PHONY: k6
k6:
	k6 run -e API_BASE_URL=http://localhost:$(APP_PORT) -e TARGET_RATE=$(TARGET_RATE) k6/load-test.js

.PHONY: k6-singleflight
k6-singleflight:
	k6 run -e API_BASE_URL=http://localhost:$(APP_PORT) k6/singleflight-test.js

-include .env.local

AWS_REGION ?= ap-northeast-1
AWS_PROFILE ?= $(GITHUB_ID)
export AWS_REGION AWS_PROFILE

# Windows (cmd.exe) でも動くように、sh 固有の構文 (test, $(...), printf, シングルクォート) は使わない
EC2_NAME = $(GITHUB_ID)-loadtest-ec2

.PHONY: ec2
ec2:
	$(if $(GITHUB_ID),,$(error Set GITHUB_ID=<your GitHub ID> in .env.local))
	$(eval INSTANCE_ID := $(strip $(shell aws ec2 describe-instances --filters "Name=tag:Name,Values=$(EC2_NAME)" --query "Reservations[0].Instances[0].InstanceId" --output text)))
	$(if $(filter-out None,$(INSTANCE_ID)),,$(error EC2 not found: $(EC2_NAME)))
	@echo Connecting to load-test EC2
	@echo Name : $(EC2_NAME)
	@echo ID   : $(INSTANCE_ID)
	@echo Exit : exit or Ctrl-D
	aws ssm start-session --target $(INSTANCE_ID)
