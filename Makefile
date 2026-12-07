.PHONY: build run test vet fmt demo check

build:
	go build -o bin/config-translator ./src

run: build
	./bin/config-translator $(ARGS)

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w src tests

demo:
	./scripts/run_stage1.sh

check: test vet build
