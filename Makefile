SHELL := sh
.DEFAULT_GOAL := help
PYTHON ?= python
COMPOSE := docker compose
TOOLS := $(CURDIR)/.tools
export PATH := $(TOOLS):$(PATH)

.PHONY: help setup tools proto-generate proto-lint infra-up infra-down build compile up down logs ps migrate-up migrate-down seed iam-migrate iam-register iam-assign-demo iam-up kafka-up frontend-dev

help:
	@echo "setup tools proto-generate proto-lint infra-up build compile migrate-up iam-migrate iam-register iam-seed iam-up up down logs ps frontend-dev kafka-up"
	@echo "migrate-down SERVICE=example-service-a (explicit one-step rollback); seed SERVICE=example-service-a"
	@echo "iam-assign-demo grants only the example_editor application role to existing username starter"

setup:
	$(PYTHON) scripts/setup.py

tools:
	GOWORK=off GOBIN="$(TOOLS)" go install github.com/bufbuild/buf/cmd/buf@v1.50.0
	GOWORK=off GOBIN="$(TOOLS)" go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
	GOWORK=off GOBIN="$(TOOLS)" go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
	GOWORK=off GOBIN="$(TOOLS)" go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.29.0
	GOWORK=off GOBIN="$(TOOLS)" go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@v2.29.0

proto-generate:
	cd contracts && buf format -w && buf generate

proto-lint:
	cd contracts && buf lint

infra-up:
	$(COMPOSE) up -d --wait mysql iam-mysql redis

infra-down:
	$(COMPOSE) stop mysql iam-mysql redis

build:
	$(COMPOSE) build

compile:
	cd contracts && GOWORK=off go build -mod=readonly ./...
	cd api-gateway && GOWORK=off go build -mod=readonly ./...
	cd services/example-service-a && GOWORK=off go build -mod=readonly ./...
	cd services/example-service-b && GOWORK=off go build -mod=readonly ./...
	cd frontend && npm run build

migrate-up:
	$(COMPOSE) run --rm --no-deps --entrypoint /app/bin/admin example-service-a migrate /app/config/example.yaml up
	$(COMPOSE) run --rm --no-deps --entrypoint /app/bin/admin example-service-b migrate /app/config/example.yaml up

migrate-down:
	@case "$(SERVICE)" in example-service-a|example-service-b) ;; *) echo "Set SERVICE to one example service"; exit 1;; esac
	$(COMPOSE) run --rm --no-deps --entrypoint /app/bin/admin $(SERVICE) migrate /app/config/example.yaml down 1

seed:
	@case "$(SERVICE)" in example-service-a|example-service-b) ;; *) echo "Set SERVICE to one example service"; exit 1;; esac
	$(COMPOSE) run --rm --no-deps --entrypoint /app/bin/admin $(SERVICE) seed /app/config/example.yaml /app/db/seed/examples.sql

iam-migrate:
	$(COMPOSE) run --rm --no-deps --entrypoint /app/bin/admin iam migrate /run/secrets/iam_config up

iam-register:
	$(COMPOSE) run --rm --no-deps --entrypoint /app/bin/admin iam seed /run/secrets/iam_config /app/integration/banking-client.sql

.PHONY: iam-seed
iam-seed:
	$(COMPOSE) run --rm --no-deps iam-seed

iam-assign-demo:
	$(COMPOSE) run --rm --no-deps --entrypoint /app/bin/admin iam seed /run/secrets/iam_config /app/integration/assign-demo-user.sql

iam-up:
	$(COMPOSE) up -d iam iam-frontend

up:
	$(COMPOSE) up -d

down:
	$(COMPOSE) --profile kafka down

logs:
	$(COMPOSE) logs -f --tail=100

ps:
	$(COMPOSE) --profile kafka ps

kafka-up:
	$(COMPOSE) --profile kafka up -d kafka

frontend-dev:
	cd frontend && npm run dev -- --host 0.0.0.0
