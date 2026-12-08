.PHONY: help build run-api run-web test vet fmt fmt-check check fix-check clean

help:
	@echo "targets: build run-api run-web test vet fmt check fix-check clean"

build:
	go build -o bin/ ./cmd/...

run-api:
	go run ./cmd/zzul-api $(ARGS)

run-web:
	go run ./cmd/zzul-web $(ARGS)

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -l -w .

fmt-check:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt 필요:"; echo "$$out"; exit 1; fi

check: build vet fmt-check test

# go fix 로 고칠 부분이 있는지 확인만 한다.
fix-check:
	@out="$$(go fix -diff ./...)"; if [ -n "$$out" ]; then echo "$$out"; exit 1; fi

clean:
	rm -rf bin
