APP_NAME=orders-api
VERSION?=0.0.1
GOCMD=go
CGO_ENABLED=0

.PHONY: all

all: build
	./bin/api

clean: clean-bin
	$(GOCMD) clean

clean-bin:
	rm -rf ./bin/*

build:
	$(GOCMD) build -o ./bin ./...

get:
	$(GOCMD) get ./...
	$(GOCMD) mod verify
	$(GOCMD) mod tidy

test:
	$(GOCMD) test -v -race ./...

lint:
	golangci-lint run

up:
	docker-compose up --build -d

down:
	docker-compose down