MAIN := ./cmd/server/main.go

run:
	go run $(MAIN)

build:
	go build $(MAIN)

swag-fmt:
	swag fmt

swag-init:
	swag init -g $(MAIN)

docker-build:
	docker compose up --build
