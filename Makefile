.PHONY: run fmt vet test

run:
	go run ./cmd/server

fmt:
	gofmt -w ./cmd ./internal

vet:
	go vet ./...

test:
	go test ./...
