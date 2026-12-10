.PHONY: test fmt vet tidy build

test:
	go test -v ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

tidy:
	go mod tidy

build:
	go build ./...
