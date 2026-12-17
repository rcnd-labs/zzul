# 상위 폴더의 go.work 를 쓰지 않는다. rcnd-common 은 go.mod 의 require 로만 참조한다.
export GOWORK := off

.PHONY: no-replace dev dev-reset web web-check help build run-api run-web test vet fmt fmt-check check fix-check dist clean

help:
	@echo "targets: dev dev-reset web build run-api run-web test vet fmt check fix-check dist clean"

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

# 로컬 확인용 : 빌드한 뒤 API 서버와 웹 서버를 함께 띄운다. (scripts/dev.sh)
dev: build
	@API_PORT=$(API_PORT) WEB_PORT=$(WEB_PORT) scripts/dev.sh

dev-reset:
	rm -rf .dev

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

# go.mod 에 replace 가 있으면 실패한다. (rcnd-common 을 함께 고칠 때의 replace 는 go.local.mod 에 둔다)
no-replace:
	@! grep -nE '^[[:space:]]*replace[[:space:]]' go.mod || { echo "go.mod 에 replace 가 있다. go.local.mod 로 옮긴다"; exit 1; }

check: no-replace build vet fmt-check test web-check

# go fix 로 고칠 부분이 있는지 확인만 한다.
fix-check:
	@out="$$(go fix -diff ./...)"; if [ -n "$$out" ]; then echo "$$out"; exit 1; fi

# 배포판 : make dist VERSION=0.5.0 (linux/amd64, linux/arm64 압축 파일과 SHA256SUMS 를 dist/ 에 만든다)
dist:
	@scripts/dist.sh

clean:
	rm -rf bin dist frontend/dist/index.html frontend/dist/assets
