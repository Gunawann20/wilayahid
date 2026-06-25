.PHONY: build test validate import dev-up dev-down dev-up-cache api-run api-run-db lint cdn-build cdn-serve sdk-test

build:
	go build ./...

test:
	go test ./...

validate:
	go run ./cmd/cli validate --path data/datasets

import:
	go run ./cmd/cli import postgres --path data/datasets --dsn "postgres://wilayahid:wilayahid@localhost:5432/wilayahid?sslmode=disable"

dev-up:
	docker compose -f deployments/docker-compose.yml up -d

dev-up-cache:
	docker compose -f deployments/docker-compose.yml --profile cache up -d

dev-down:
	docker compose -f deployments/docker-compose.yml down

api-run:
	go run ./cmd/api

api-run-db:
	WILAYAHID_API_DRIVER=postgres go run ./cmd/api

cdn-build:
	bash scripts/build-cdn.sh

cdn-serve: cdn-build
	docker compose -f deployments/cdn/docker-compose.yml --profile cdn up -d

cdn-down:
	docker compose -f deployments/cdn/docker-compose.yml --profile cdn down

sdk-test:
	cd sdk/node && npm test
	cd sdk/python && python3 -m unittest discover -s tests -q

lint:
	golangci-lint run ./...
