# syntax=docker/dockerfile:1.7
# External named context is the independently maintained IAM checkout.
FROM golang:1.26.1-alpine AS builder
RUN apk add --no-cache git openssh-client ca-certificates && mkdir -p /root/.ssh
WORKDIR /src
ENV GOWORK=off GOPRIVATE=github.com/dessinyunyun/*
COPY --from=iam_source go.mod go.sum ./
RUN --mount=type=ssh,required=true --mount=type=secret,id=known_hosts,target=/root/.ssh/known_hosts,required=true     git config --global url."git@github.com:".insteadOf "https://github.com/" && go mod download
COPY --from=iam_source cmd ./cmd
COPY --from=iam_source pkg ./pkg
COPY --from=iam_source config/*.go ./config/
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/server ./cmd
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/admin ./cmd/admin
COPY infrastructure/iam/seed-admin ./cmd/seed-admin
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/seed-admin ./cmd/seed-admin
FROM alpine:3.22
RUN apk add --no-cache ca-certificates && addgroup -S app && adduser -S app -G app
WORKDIR /app
COPY --from=builder /out/server /app/bin/server
COPY --from=builder /out/admin /app/bin/admin
COPY --from=builder /out/seed-admin /app/bin/seed-admin
COPY --from=iam_source db /app/db
USER app
ENTRYPOINT ["/app/bin/server"]
CMD ["-config", "/run/secrets/iam_config"]
