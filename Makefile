.PHONY: build test lint clean run docker-build

build:
	go build -o bin/ordermanagement ./cmd/ordermanagement

test:
	go test -v -race -coverprofile=coverage.out ./...

coverage:
	go tool cover -html=coverage.out

lint:
	golangci-lint run

clean:
	rm -rf bin/ coverage.out

run:
	go run ./cmd/ordermanagement

docker-build:
	docker build -t ordermanagement:latest .
