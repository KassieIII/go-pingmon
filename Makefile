.PHONY: test vet lint build run docker tidy

test:
	go test -race -v ./...

vet:
	go vet ./...

lint:
	gofmt -l .

build:
	go build -o bin/pingmon ./cmd/pingmon

run:
	go run ./cmd/pingmon -targets="https://example.com,https://google.com"

tidy:
	go mod tidy

docker:
	docker build -t pingmon:dev .
