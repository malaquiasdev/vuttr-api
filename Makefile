.PHONY: build run test tidy up down swagger

build:
	go build -o bin/server ./cmd/api

run:
	go run ./cmd/api

test:
	go test -v -race ./...

tidy:
	go mod tidy

up:
	docker compose up --build -d

down:
	docker compose down -v

swagger:
	swag init -g cmd/api/main.go -o docs
