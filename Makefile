.PHONY: build run test vet fmt fmt-check demo demo-stage1 demo-stage2 demo-stage3 check verify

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

demo: demo-stage3

demo-stage1:
	./scripts/run_stage1.sh

demo-stage2:
	./scripts/run_stage2.sh

demo-stage3:
	./scripts/run_stage3.sh

fmt-check:
	@test -z "$$(gofmt -l src tests)" || { gofmt -l src tests; exit 1; }

check: test vet build

verify: fmt-check vet build
	go mod verify
	go test -race -coverpkg=./src/app,./src/language ./tests
	./scripts/run_stage3.sh
