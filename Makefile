.PHONY: check build
check:
	test -z "$$(gofmt -l .)"
	go vet ./...
	go test ./...
build:
	go build -o multimate ./cmd/multimate
