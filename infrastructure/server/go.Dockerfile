FROM golang:1.26.1-alpine AS builder
ENV GOWORK=off CGO_ENABLED=0 GOMAXPROCS=2 GOMEMLIMIT=700MiB \
    GOPROXY=file:///private,https://proxy.golang.org GONOSUMDB=github.com/dessinyunyun/*
ARG APP
WORKDIR /src
COPY contracts /src/contracts
COPY ${APP}/go.mod ${APP}/go.sum /src/${APP}/
WORKDIR /src/${APP}
RUN --mount=type=bind,from=private_proxy,target=/private --mount=type=cache,target=/go/pkg/mod \
    go mod download && go mod verify
COPY ${APP}/cmd ./cmd
COPY ${APP}/pkg ./pkg
COPY ${APP}/config ./config
COPY infrastructure/iam/seed-admin /seed-admin
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=bind,from=private_proxy,target=/private \
    set -eu; mkdir -p /out/bin; \
    if [ "$APP" = infrastructure/iam/be-iam ]; then cp -r /seed-admin cmd/seed-admin; fi; \
    go build -trimpath -mod=readonly -o /out/bin/server ./cmd; \
    if [ -d cmd/admin ]; then go build -trimpath -mod=readonly -o /out/bin/admin ./cmd/admin; fi; \
    if [ -d cmd/seed-admin ]; then go build -trimpath -mod=readonly -o /out/bin/seed-admin ./cmd/seed-admin; fi; \
    if [ "$APP" != infrastructure/iam/be-iam ]; then mkdir /out/config; cp config/example.yaml /out/config/; fi
RUN --mount=type=bind,source=.,target=/tree \
    if [ -d "/tree/$APP/db" ]; then cp -r "/tree/$APP/db" /out/db; fi
FROM alpine:3.22
WORKDIR /app
COPY --from=builder /out/ ./
USER 65532:65532
ENTRYPOINT ["/app/bin/server"]
CMD ["-config","/app/config/example.yaml"]
