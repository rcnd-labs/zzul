# 기여 안내

zzul 에 관심을 가져 주셔서 감사합니다. 버그 신고, 문서 수정, 기능 제안과 코드 기여를 모두 환영합니다. 이슈와 PR 은 한국어와 영어 모두 괜찮습니다.

## 먼저 알아 둘 것

- **보안 취약점은 공개 이슈로 올리지 마세요.** [SECURITY.md](SECURITY.md) 의 비공개 신고를 이용해 주세요.
- 이슈, PR, 토론에서는 [행동 강령](CODE_OF_CONDUCT.md)을 지켜 주세요.
- zzul 은 설치한 쪽이 직접 운영하는 경량 단축 URL 서비스입니다. 로그인 없는 공개 단축 서비스, 클릭한 사용자의 식별과 추적, 목적지 콘텐츠의 중계, 메시지 발송은 의도적으로 만들지 않습니다.
- 범위가 큰 변경(새 기능, 구조 변경, 동작 변경)은 구현하기 전에 [이슈](https://github.com/rcnd-labs/zzul/issues/new/choose)로 먼저 의견을 나눠 주세요. 작은 버그 수정과 문서 수정은 바로 PR 을 올려도 됩니다.

## 개발 환경

필요한 것은 Go 1.27 이상과 Node.js(관리자 화면 빌드)입니다. `rcnd-common` 은 `go.mod` 에 `require`(태그된 버전)로 있으므로 저장소만 clone 하면 바로 빌드됩니다. `Makefile` 이 `GOWORK=off` 로 상위 폴더의 `go.work` 를 무시하므로, rcnd 루트에서 작업해도 같은 결과가 나옵니다.

```sh
git clone https://github.com/rcnd-labs/zzul.git && cd zzul
make build      # 관리자 화면(frontend/, Vue 3 + Vuetify)을 빌드해 zzul-api 에 담고 bin/ 에 만든다
make check      # 빌드, vet, gofmt, 테스트(의존 규칙 포함), 화면 타입 검사와 테스트
make fix-check  # go fix 로 고칠 부분이 있으면 실패한다
```

- `go.mod` 를 직접 고치는 명령(`go get`, `go mod tidy`)은 `GOWORK=off` 를 붙여 실행해 주세요. (`make` 대상은 이미 `GOWORK=off` 로 실행합니다)
- `go.mod` 에는 `replace` 를 두지 않습니다. `make check` 의 `no-replace` 검사가 `replace` 줄이 있으면 실패시킵니다.
- **`rcnd-common` 을 함께 고칠 때** : 커밋하지 않는 `go.local.mod` 에 `replace` 를 두고 `go build -modfile=go.local.mod ./...` 로 빌드합니다. `go.local.mod` 와 `go.local.sum` 은 `.gitignore` 에 있습니다.
- **`rcnd-common` 을 올릴 때** : 새 태그를 만든 뒤 `GOWORK=off go get github.com/rcnd-labs/rcnd-common@<태그>` 로 버전을 올립니다.

### 로컬에서 실행해 보기

설치 없이 로컬에서 바로 띄워 볼 수 있습니다.

```sh
make dev
```

API 서버(8080)와 웹 서버(8090)가 함께 뜹니다. 관리자 계정은 `admin` / `zzul-dev-password` 이고, 처음 실행할 때 사이트, 업무 그룹, 예시 링크(`http://localhost:8090/hello`), 웹 서버용 키를 만듭니다. `Ctrl+C` 로 둘 다 끕니다.

- 데이터는 `.dev/` 에 남습니다. 처음부터 다시 하려면 `make dev-reset` 을 실행합니다.
- 포트 변경 : `make dev API_PORT=18080 WEB_PORT=18090` (사이트의 기준 주소가 첫 실행 때 정해지므로 `make dev-reset` 후 사용)
- `127.0.0.1` 에서만 열리는 개발용 설정입니다. 운영에 쓰지 않습니다.
- 관리자 화면은 `http://localhost:8080/admin/` 입니다. 화면을 고칠 때는 API 서버를 8080 에 띄운 상태에서 `cd frontend && npm run dev` 를 실행하고 `http://localhost:5173/admin/` 을 엽니다.

### 서버를 직접 실행하기

```sh
make run-api   # config/api.yaml
make run-web   # config/web.yaml (ZZUL_API_KEY 로 resolve 키를 준다)
curl http://127.0.0.1:8080/health/check
```

### 성능 측정

```sh
bin/zzul-load seed --db ./data/load.db --count 1000000 --out load.txt   # 빈 DB, 서버를 멈춘 상태
bin/zzul-load run --url http://127.0.0.1:8080 --in load.txt --op resolve --rate 300 --duration 60s
```

`load.txt` 에는 시험용 API 키가 들어 있으므로 커밋하지 않습니다.

### 배포판 만들기

```sh
make dist VERSION=0.5.1
```

`dist/` 에 `zzul_<버전>_linux_amd64.tar.gz`, `zzul_<버전>_linux_arm64.tar.gz`, `SHA256SUMS` 를 만듭니다. 커밋하지 않은 변경이 있으면 실패합니다. `go.work` 없이 `go.mod` 의 `rcnd-common` 태그로만 빌드하고, 실행 파일의 `--version` 에 버전, zzul 커밋, `rcnd-common` 버전이 나옵니다. 제3자 라이선스는 `THIRD_PARTY_NOTICES.txt` 로 함께 담습니다.

## 변경 절차

1. 저장소를 fork 하고 `main` 에서 브랜치를 만듭니다. (예: `fix/로그인-오류`, `feature/배치-상한`)
2. 변경하고 `make check`, `make fix-check` 가 통과하는지 확인합니다. PR 을 올리면 같은 검사가 CI 로 돌아갑니다.
3. `main` 을 기준으로 PR 을 올립니다. 한 PR 에는 한 가지 목적만 담아 주세요.
4. 리뷰 의견을 반영한 뒤 병합합니다.

## 코드 규칙

- **패키지 의존 방향을 지킵니다.** `cmd → runner → server → service → repository, exts → base` 순서이며, `internal/archtest` 가 `make check` 에서 이를 검사합니다. SQL 은 `repository/store/<구현>` 에만 두고, `server` 에는 업무 규칙을 두지 않습니다.
- 동작이 바뀌면 테스트를 함께 추가하거나 고칩니다. 외부 의존(저장소, 외부 연결)은 작은 인터페이스로 두고 테스트에서는 가짜 구현을 씁니다.
- `gofmt` 와 `go vet` 를 통과해야 하고, `go fix` 가 제안하는 변경이 남아 있으면 안 됩니다.
- 관리자 화면은 `frontend/` 의 Vue 3 + Vuetify 입니다. `make web-check` 로 타입과 테스트를 확인합니다.
- 사용법이나 설정이 바뀌면 [README](README.md) 와 [설치 안내](packaging/INSTALL.md) 도 함께 고쳐 주세요.
- 키, 비밀번호, 인증 정보 같은 비밀값을 커밋하지 않습니다.

## 커밋과 PR 설명

- 커밋 메시지의 첫 줄은 무엇을 바꿨는지 짧게 적습니다. (예: `fix: 만료된 링크의 안내 화면이 보이지 않던 문제를 고친다`)
- PR 설명에는 바꾼 이유와 확인한 방법을 적어 주세요.

## 라이선스

기여한 코드는 이 저장소와 같은 [MIT 라이선스](LICENSE) 로 배포됩니다.
