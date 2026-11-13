# syntax=docker/dockerfile:1
#-----------------Build Stage--------------
FROM golang:1.27.4-alpine3.23 AS builder

WORKDIR /app

ARG SERVICE
ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64

# Dependency layer: the workspace file plus every module's go.mod/go.sum.
# go.work lists all four modules, so each directory must exist or Go errors out.
# This layer is only rebuilt when dependencies change.
COPY go.work go.work.sum ./
COPY pkg/go.mod pkg/go.sum pkg/
COPY gateway/go.mod gateway/go.sum gateway/
COPY shortener/go.mod shortener/go.sum shortener/
COPY redirect/go.mod redirect/go.sum redirect/
RUN --mount=type=cache,target=/go/pkg/mod go mod download

# Source: the shared module and only the service being built.
COPY pkg/ pkg/
COPY ${SERVICE}/ ${SERVICE}/

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/app ./${SERVICE}/cmd

#---------Runtime Stage--------------
FROM scratch

WORKDIR /app

COPY --from=builder /out/app .
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

CMD ["./app"]