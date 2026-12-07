.PHONY: build run test vet fmt demo demo-stage1 demo-stage2 check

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

demo: demo-stage2

demo-stage1:
	./scripts/run_stage1.sh

demo-stage2:
	./scripts/run_stage2.sh

check: test vet build
