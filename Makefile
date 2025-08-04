.PHONY: all build run test lint stop

all: build run

build:
	cd docker && docker compose build

run:
	cd docker && docker compose up -d

test:
	go test ./... -v

lint:
	golangci-lint run ./...

stop:
	docker compose -f docker-compose.yaml down