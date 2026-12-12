SHELL := sh
ENV ?= local
.DEFAULT_GOAL := help
.PHONY: help run build migrate-up migrate-down seed
help:
	@echo "run build migrate-up migrate-down seed (ENV=local|example)"
run:
	go run ./cmd -config config/$(ENV).yaml
build:
	GOWORK=off go build -mod=readonly ./...
migrate-up:
	go run ./cmd/admin migrate config/$(ENV).yaml up
migrate-down:
	go run ./cmd/admin migrate config/$(ENV).yaml down 1
seed:
	go run ./cmd/admin seed config/$(ENV).yaml db/seed/examples.sql
