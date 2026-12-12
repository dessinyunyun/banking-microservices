SHELL := sh
CONFIG ?= config/example.yaml
.DEFAULT_GOAL := help
.PHONY: help run build
help:
	@echo "run build (CONFIG=config/example.yaml)"
run:
	go run ./cmd -config $(CONFIG)
build:
	GOWORK=off go build -mod=readonly ./...
