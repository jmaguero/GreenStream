.PHONY: up down proto build run test

DSN ?= postgres://greenstream:greenstream@localhost:5432/greenstream?sslmode=disable

up:
	docker compose up -d

down:
	docker compose down

proto:
	protoc --proto_path=proto \
	       --go_out=gen --go_opt=paths=source_relative \
	       --go-grpc_out=gen --go-grpc_opt=paths=source_relative \
	       sensor/sensor.proto

build:
	go build -o bin/server ./cmd/server

run: build
	DSN=$(DSN) ./bin/server

test:
	go test ./...
