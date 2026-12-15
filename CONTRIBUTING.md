# 기여 안내

zzul 에 관심을 가져 주셔서 감사합니다. 버그 신고, 문서 수정, 기능 제안과 코드 기여를 모두 환영합니다. 이슈와 PR 은 한국어와 영어 모두 괜찮습니다.

## 먼저 알아 둘 것

- **보안 취약점은 공개 이슈로 올리지 마세요.** [SECURITY.md](SECURITY.md) 의 비공개 신고를 이용해 주세요.
- 이슈, PR, 토론에서는 [행동 강령](CODE_OF_CONDUCT.md)을 지켜 주세요.
- zzul 은 설치한 쪽이 직접 운영하는 경량 단축 URL 서비스입니다. 로그인 없는 공개 단축 서비스, 클릭한 사용자의 식별과 추적, 목적지 콘텐츠의 중계, 메시지 발송은 의도적으로 만들지 않습니다.
- 범위가 큰 변경(새 기능, 구조 변경, 동작 변경)은 구현하기 전에 [이슈](https://github.com/rcnd-labs/zzul/issues/new/choose)로 먼저 의견을 나눠 주세요. 작은 버그 수정과 문서 수정은 바로 PR 을 올려도 됩니다.

## 개발 환경

필요한 것은 Go 1.27 이상과 Node.js(관리자 화면 빌드)입니다. 저장소만 clone 하면 `go.work` 없이 빌드됩니다.

```sh
git clone https://github.com/rcnd-labs/zzul.git && cd zzul
make dev        # API(8080)와 웹(8090)을 로컬에 함께 띄운다. 관리자 admin / zzul-dev-password
make check      # 빌드, vet, gofmt, 테스트, 화면 타입 검사와 테스트
make fix-check  # go fix 로 고칠 부분이 있으면 실패한다
```

- `go.mod` 를 고칠 때는 `GOWORK=off go mod tidy` 와 `GOWORK=off go get ...` 으로 실행해 주세요. (워크스페이스 설정이 있으면 의존이 어긋납니다)
- 자세한 개발 방법은 [README](README.md) 의 "개발" 절을 보세요.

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
