ifneq (,$(wildcard .env))
	include .env
	export
endif

.PHONY: build_gateway build_shortener build_redirect \
		run_gateway run_shortener run_redirect \
		run_gateway_unit_tests run_shortener_unit_tests run_redirect_unit_tests run_all_unit_tests \
		run_gateway_integration_tests run_shortener_integration_tests run_redirect_integration_tests run_all_integration_tests \
		run_gateway_performance_tests run_shortener_performance_tests run_redirect_performance_tests run_all_performance_tests \
		run_npm
		generate_proto \
		migrate_gateway migrate_shortener run_all_migrations \
		docker_build_gateway docker_build_shortener docker_build_redirect docker_build_frontend docker_build_backend docker_build_all \
		docker_push_gateway docker_push_shortener docker_push_redirect docker_push_frontend docker_push_all \
		docker_run_gateway docker_run_shortener docker_run_redirect docker_run_frontend \
		docker_run_apps docker_run_dbs docker_run_all \
		docker_down_apps docker_down_dbs docker_down_all 

# Go Build

build_gateway:
	cd backend/gateway && go build cmd/main.go
build_shortener:
	cd backend/shortener && go build cmd/main.go
build_redirect:
	cd backend/redirect && go build cmd/main.go

# Go Run

run_gateway:
	cd backend/gateway && go run cmd/main.go
run_shortener:
	cd backend/shortener && go run cmd/main.go
run_redirect:
	cd backend/redirect && go run cmd/main.go

# Go Test

# Run Unit Tests

run_gateway_unit_tests:
	cd backend/gateway && go test ./...
run_shortener_unit_tests:
	cd backend/shortener && go test ./...
run_redirect_unit_tests:
	cd backend/redirect && go test ./...
run_all_unit_tests: run_gateway_unit_tests run_shortener_unit_tests run_redirect_unit_tests

# Run Integration Tests

run_gateway_integration_tests:
	cd backend/gateway && go test -tags=integration ./...
run_shortener_integration_tests:
	cd backend/shortener && go test -tags=integration ./...
run_redirect_integration_tests:
	cd backend/redirect && go test -tags=integration ./...
run_all_integration_tests: run_gateway_integration_tests run_shortener_integration_tests run_redirect_integration_tests

# Run Performance Tests

run_gateway_performance_tests:
	k6 run backend/perf/gateway.js
run_shortener_performance_tests:
	k6 run backend/perf/shortener.js
run_redirect_performance_tests:
	k6 run backend/perf/redirect.js
run_all_performance_tests: run_gateway_performance_tests run_shortener_performance_tests run_redirect_performance_tests

# npm

run_npm:
	cd frontend && npm run dev

# Protobuf

generate_proto:
	mkdir -p backend/pkg/gen/link
	protoc --proto_path=backend/proto \
		--go_out=backend/pkg/gen/link --go_opt=paths=source_relative \
		--go-grpc_out=backend/pkg/gen/link --go-grpc_opt=paths=source_relative \
		backend/proto/link.proto

# SQL Migrations

migrate_gateway:
	migrate -database postgresql://${POSTGRES_USER}:${POSTGRES_PASSWORD}@localhost:5432/gateway?sslmode=disable -path backend/migrations/gateway up
migrate_shortener:
	migrate -database postgresql://${POSTGRES_USER}:${POSTGRES_PASSWORD}@localhost:5432/shortener?sslmode=disable -path backend/migrations/shortener up
run_all_migrations: migrate_gateway migrate_shortener

# Docker

# Docker Build

docker_build_gateway:
	docker compose build gateway
docker_build_shortener:
	docker compose build shortener
docker_build_redirect:
	docker compose build redirect
docker_build_frontend:
	docker compose build frontend

docker_build_backend: docker_build_gateway docker_build_shortener docker_build_redirect
docker_build_all: docker_build_gateway docker_build_shortener docker_build_redirect docker_build_frontend

# Docker Push

docker_push_gateway:
	docker push abdelaziz333/url-gateway:0.0.7
docker_push_shortener:
	docker push abdelaziz333/url-shortener:0.0.7
docker_push_redirect:
	docker push abdelaziz333/url-redirect:0.0.7
docker_push_frontend: 
	docker push abdelaziz333/url-frontend:0.0.2
docker_push_all: docker_push_gateway docker_push_shortener docker_push_redirect docker_push_frontend

# Docker Run

docker_run_gateway:
	docker compose -f docker-compose.yaml up gateway
docker_run_shortener:
	docker compose -f docker-compose.yaml up shortener
docker_run_redirect:
	docker compose -f docker-compose.yaml up redirect
docker_run_frontend:
	docker compose -f docker-compose.yaml up frontend

docker_run_apps:
	docker compose -f docker-compose.yaml --profile app up

docker_run_dbs:
	docker compose -f docker-compose.yaml --profile database up

docker_run_all:
	docker compose -f docker-compose.yaml --profile all up

docker_down_apps:
	docker compose -f docker-compose.yaml --profile app down -v

docker_down_dbs:
	docker compose -f docker-compose.yaml --profile database down -v

docker_down_all:
	docker compose -f docker-compose.yaml --profile all down -v