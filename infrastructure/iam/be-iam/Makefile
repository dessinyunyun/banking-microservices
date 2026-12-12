SHELL := /bin/bash

ENV ?= local
CONFIG := config/$(ENV).yaml

.PHONY: build build-win run migrate migrate-up migrate-down migrate-create seed tidy fmt vet test lint verify

build:
	go build -o bin/server ./cmd
	go build -o bin/admin ./cmd/admin

build-win:
	GOOS=windows GOARCH=amd64 go build -o bin/server.exe ./cmd
	GOOS=windows GOARCH=amd64 go build -o bin/admin.exe ./cmd/admin

run:
	go run ./cmd -config $(CONFIG)

migrate:
	go run ./cmd/admin migrate $(CONFIG) up

migrate-up:
	go run ./cmd/admin migrate $(CONFIG) up $(step)

migrate-down:
	go run ./cmd/admin migrate $(CONFIG) down $(step)

migrate-create:
	go run -tags mysql github.com/golang-migrate/migrate/v4/cmd/migrate@latest create -ext sql -dir ./db/migration -seq $(name)

seed:
	go run ./cmd/admin seed $(CONFIG) ./db/seed/init.sql

tidy:
	go mod tidy

fmt:
	gofmt -w $$(find . -type f -name '*.go' -not -path './vendor/*')

vet:
	go vet ./...

test:
	go test ./...

lint:
	golangci-lint run ./...

verify: fmt vet test build
