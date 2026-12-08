.PHONY: web web-check help build run-api run-web test vet fmt fmt-check check fix-check clean

help:
	@echo "targets: web build run-api run-web test vet fmt check fix-check clean"

# 관리자 화면을 frontend/dist 에 만든다. 실행 파일에 담으므로 build, run-api 앞에 실행한다.
web: frontend/node_modules
	cd frontend && npm run build

frontend/node_modules: frontend/package.json frontend/package-lock.json
	cd frontend && npm ci
	@touch frontend/node_modules

web-check: web
	cd frontend && npm run typecheck && npm test

build: web
	go build -o bin/ ./cmd/...

run-api: web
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

check: build vet fmt-check test web-check

# go fix 로 고칠 부분이 있는지 확인만 한다.
fix-check:
	@out="$$(go fix -diff ./...)"; if [ -n "$$out" ]; then echo "$$out"; exit 1; fi

clean:
	rm -rf bin frontend/dist/index.html frontend/dist/assets
