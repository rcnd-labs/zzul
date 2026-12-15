<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/brand/zzul-logo-dark.svg">
  <img src="docs/brand/zzul-logo.svg" alt="zzul" width="140">
</picture>

# zzul

**별도의 DB 서버 없이 운영하는 경량 단축 URL 서비스**

[![CI](https://github.com/rcnd-labs/zzul/actions/workflows/ci.yml/badge.svg)](https://github.com/rcnd-labs/zzul/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/rcnd-labs/zzul)](https://github.com/rcnd-labs/zzul/releases) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

[안내 페이지](https://rcnd-labs.github.io/zzul/) · [다운로드](https://github.com/rcnd-labs/zzul/releases) · [설치 안내](packaging/INSTALL.md) · [성능과 설치 환경](#성능과-설치-환경)

</div>

긴 URL 을 짧은 주소로 줄여 주는 단축 URL 서비스이다. Go 로 만들어진 실행파일을 서버(Linux)에 설치하여, 별도의 DB 서버와 연동하지 않고 운영한다. API 서버(`zzul-api`)와 웹 서버(`zzul-web`)로 구성되고, 내부적으로 정보를 로컬의 SQLite 에 저장하며, Litestream 을 이용하여 별도의 위치나 저장소에 백업하고, 복구할 수 있다. 웹 서버는 기존의 Apache, nginx 등과 같은 서버를 경유하여 서비스될 수 있다.

## 특징

- **가볍게 운영** : SQLite 를 로컬 디스크에 두고, Cloud Storage, S3 호환 저장소나 다른 디스크에 복제하며 지정한 시점으로 되돌릴 수 있다.
- **API 와 전달의 분리** : 링크의 생성·복원은 API 서버가, 사용자의 접속을 목적지로 보내는 일은 웹 서버가 맡는다. nginx 나 Apache 뒤에 둔다.
- **임의 코드와 지정 코드** : 추측하기 어려운 임의 코드를 자동으로 만들거나, 읽기 쉬운 코드(별칭)를 직접 지정할 수 있다.
- **관리자 화면** : 사이트와 업무 그룹 단위로 관리하며, API 키와 링크를 관리하고 클릭 집계와 시스템 상태를 확인한다.
- **일괄 생성과 도메인 제한** : 링크를 1,000건까지 한 번에 만들고, 사이트가 허용한 도메인으로만 보낼 수 있다.
- **유효 기간과 중지** : 업무 그룹마다 링크의 유효 기간(5분~1년)을 정하고, 만료되거나 중지한 링크는 안내 화면을 보여 준다.

## 구성

```
외부 시스템 ── 생성, 복원, 변경 ──────────────┐
                                           ▼
사용자 ──▶ nginx/Apache ──▶ zzul 웹 서버 ──▶ zzul API 서버 ──Litestream──▶ 복제본
             (TLS, 도메인)     (전달)          (SQLite)
                                           ▲
관리자 ── 관리자 화면 ───────────────────────┘
```

웹 서버는 데이터를 저장하지 않고 API 서버에만 의존한다. DB 에 접근하는 것은 API 서버뿐이며, 관리자 화면도 API 서버가 제공한다.

## 설치

Linux(x86_64, arm64)와 systemd 가 필요하고, 1 vCPU 와 메모리 1GB 이상을 권장한다.

1. [Releases](https://github.com/rcnd-labs/zzul/releases) 에서 `zzul_<버전>_linux_amd64.tar.gz`(또는 `arm64`)와 `SHA256SUMS` 를 받는다.
2. 체크섬을 확인하고 압축을 푼다. (`sha256sum -c SHA256SUMS --ignore-missing`)
3. 실행 파일, 설정 예시, systemd 서비스 파일을 배치한다.
4. `zzul-tool init --configPath /etc/zzul` 로 관리자 비밀번호와 세션 키를 설정한다.
5. 백업(복제) 저장소를 정하고 `zzul-api` 를 기동한 뒤, 관리자 화면에서 사이트, 업무 그룹, API 키를 등록한다.

프록시(nginx, Apache), 백업과 복구, 업그레이드와 롤백을 포함한 전체 절차는 [설치 안내](packaging/INSTALL.md)에 있다.

## 로컬에서 먼저 써 보기

저장소를 clone 하면(Go 1.27 이상, 관리자 화면 빌드를 위한 Node.js 필요) 설치 없이 로컬에서 바로 띄워 볼 수 있다.

```sh
make dev
```

API 서버(8080)와 웹 서버(8090)가 함께 뜬다. 관리자 계정은 `admin` / `zzul-dev-password` 이고, 처음 실행할 때 사이트·업무 그룹·예시 링크(`http://localhost:8090/hello`)·웹 서버용 키를 만든다. `Ctrl+C` 로 둘 다 끈다.

- 데이터는 `.dev/` 에 남는다. 처음부터 다시 하려면 `make dev-reset`.
- 포트 변경 : `make dev API_PORT=18080 WEB_PORT=18090` (사이트의 기준 주소가 첫 실행 때 정해지므로 `make dev-reset` 후 사용)
- `127.0.0.1` 에서만 열리는 개발용 설정이다. 운영에 쓰지 않는다.

## 성능과 설치 환경

가장 작은 사양인 GCP `e2-micro`(공유 vCPU 2개, 메모리 1GB)에 배포판을 설치하고 링크 100만 건(DB 약 0.4GB)으로 잰 결과이다. (2026-12-09, `v0.5.0` 으로 측정. 부하는 `e2-medium` 에서 내부 IP 로 전송)

| 항목 | 목표 | 측정 |
|---|---|---|
| 접속(복원) 지연, 지속 초당 100건 | 95% 의 요청이 20ms 이내 | 95% 의 요청이 5.7ms 이내 |
| 접속 순간 초당 300건 60초 | 처리 | 초당 300건 처리, 95% 의 요청이 2.0ms 이내, 실패 0 |
| 생성 지연, 초당 100건 | 95% 의 요청이 50ms 이내 | 95% 의 요청이 7.2ms 이내 |
| 일괄 생성 1,000건 | 5초 이내 | 0.15~0.20초 |
| 강제 종료(`kill -9`) 후 | 성공 응답한 건 보존 | 보존, 재기동 3.1초 |
| 복제본으로 복원 | 링크 수 일치 | 1,054,602건 일치, 37초 |

지연은 "요청의 95% 가 이 시간 안에 끝났다"는 값이다. (평균은 드물게 느린 요청을 가려서 쓰지 않았다) 초당 건수는 서버가 처리한 요청 수이다(TPS).

설치할 때 알아 둘 점이다.
- **공유 vCPU(`e2-micro` 등)는 CPU 크레딧을 다 쓰면 순간 성능의 약 1/8 로 제한된다.** 같은 생성 시험이 크레딧을 쓴 뒤에는 95% 의 요청이 1.3~2초 이내, 처리량은 초당 35~63건으로 떨어졌다. 지속적으로 높은 요청이 들어오면 공유 코어가 아닌 사양을 쓴다.
- API 서버는 한 대만 실행한다. (로컬 SQLite 라서 같은 복제본 주소를 여러 서버가 함께 쓸 수 없다)
- 권장 사양은 1 vCPU, 메모리 1GB 이상, 디스크는 링크 100만 건에 약 0.5GB 이다. 운영에서는 백업(복제) 저장소 설정을 권장한다.
- 아직 확인하지 않은 것 : `arm64` 실행 파일의 실행, Apache 설정 예시, 웹 서버 캐시를 켠 경로의 부하, `e2-medium` 이상 사양의 지속 처리량.

## 관리자 화면

`make build` 는 화면(`frontend/`, Vue 3 + Vuetify)을 빌드해 `zzul-api` 에 담는다. Node.js 가 필요하다. 관리자 계정을 설정하고 API 서버를 띄운 뒤 `http://localhost:8080/admin/` 을 연다.

- 세션 쿠키는 `Secure` 이다. `localhost` 가 아닌 주소에서는 HTTPS 프록시 뒤에서만 로그인할 수 있다.
- 화면을 고칠 때는 API 서버를 8080 에 띄우고 `cd frontend && npm run dev` 를 실행해 `http://localhost:5173/admin/` 을 연다.

## 관리 API 와 링크 API 사용 예

관리 화면이 없는 동안 사이트·업무 그룹·API 키는 관리 API(`/admin/api`)로 등록한다. `jq` 가 필요하다.

### 1. 관리자 계정

```sh
make build
cp config/api.yaml config/api-local.yaml   # git 에 넣지 않는 파일
```

`config/api-local.yaml` 끝에 더한다.

```yaml
admin:
  accounts:
    - id: admin
      password_hash: ""
```

비밀번호 해시와 세션 서명 키(`config/api-local.env`)를 만든다. 비밀번호는 두 번 입력한다.

```sh
bin/zzul-tool init --configName api-local
set -a; . config/api-local.env; set +a      # ZZUL_ADMIN_SESSION_KEY 를 환경에 올린다
make run-api ARGS="--configName api-local"
```

### 2. 등록 (다른 터미널)

```sh
B=http://127.0.0.1:8080
curl -c .token -d '{"id":"admin","password":"<비밀번호>"}' $B/admin/api/login

SITE=$(curl -s -b .token -d '{"site_name":"main","base_url":"https://s.example.com"}' $B/admin/api/sites | jq -r .site_id)
curl -b .token -d '{"group_id":"notice","group_name":"공지","link_ttl":"72h"}' $B/admin/api/sites/$SITE/groups
KEY=$(curl -s -b .token -d "{\"key_name\":\"dev\",\"permission_type\":\"write\",\"site_id\":\"$SITE\"}" $B/admin/api/keys | jq -r .api_key)
```

API 키 원문은 발급 응답에서만 볼 수 있다.

### 3. 링크 생성과 복원

```sh
curl -H "Authorization: Bearer $KEY" -d '{"group_id":"notice","target_url":"https://example.com/events/1"}' $B/v1/links
curl -H "Authorization: Bearer $KEY" -d '{"group_id":"notice","target_url":"https://example.com/sale","code":"summer-sale"}' $B/v1/links
curl -H "Authorization: Bearer $KEY" -G --data-urlencode "short_url=https://s.example.com/summer-sale" $B/v1/resolve
```

### 관리 API 목록

| 메서드 | 경로 (`/admin/api` 아래) | 본문 |
|---|---|---|
| POST | `/login`, `/logout` | `id`, `password` |
| GET, POST | `/sites` | `site_name`, `base_url` |
| PATCH | `/sites/{siteId}` | `site_name`, `base_url`, `status_type`. 호스트를 바꾸면 배포한 단축 URL 이 열리지 않는다 |
| GET, POST | `/sites/{siteId}/groups` | `group_id`, `group_name`, `link_ttl` |
| PATCH | `/sites/{siteId}/groups/{groupId}` | `group_name`, `link_ttl`, `status_type` |
| GET, POST | `/keys` | `key_name`, `permission_type`, `site_id`, `group_id` |
| DELETE | `/keys/{keyId}` | — (폐기) |

## 링크 관리 예

위 예시의 `$KEY`, `$B` 를 이어서 쓴다.

```sh
curl -s -H "Authorization: Bearer $KEY" "$B/v1/links?q=summer" | jq .
ID=$(curl -s -H "Authorization: Bearer $KEY" "$B/v1/links?q=summer-sale" | jq -r '.items[0].link_id')
curl -H "Authorization: Bearer $KEY" -X PUT -d '{"target_url":"https://example.com/sale2"}' $B/v1/links/$ID/target
curl -H "Authorization: Bearer $KEY" -X POST $B/v1/links/$ID/disable
curl -H "Authorization: Bearer $KEY" -G --data-urlencode "short_url=https://s.example.com/summer-sale" $B/v1/resolve   # LINK_DISABLED
curl -H "Authorization: Bearer $KEY" -X POST $B/v1/links/$ID/enable
curl -s -H "Authorization: Bearer $KEY" $B/v1/links/$ID | jq .history
```

관리 API 는 같은 경로를 `/admin/api/links` 아래에서 세션 쿠키로 쓴다. 링크를 만들 때는 본문에 `site_id` 를 더한다.

## 웹 서버(전달) 실행

API 서버를 띄운 상태에서 `resolve` 키를 환경변수로 주고 실행한다.

```sh
ZZUL_API_KEY=<resolve 키> make run-web        # config/web.yaml, 127.0.0.1:8090
```

브라우저로 직접 열어 보려면 사이트의 `base_url` 을 `http://localhost:8090` 으로 등록하고 `http://localhost:8090/<코드>` 를 연다.

| 설정 | 기본값 | 내용 |
|---|---|---|
| `api.url` | `http://127.0.0.1:8080` | API 서버 주소 |
| `api.key` (`ZZUL_API_KEY`) | 필수 | `resolve` 키 |
| `api.timeout` | `2s` | 넘으면 W04 |
| `trust_forwarded_host` | `false` | 프록시가 `Host` 를 바꾸는 구성에서 `true` |
| `trusted_proxy_hops` | `1` | 앞에 있는 프록시 수. 프록시 없이 직접 받으면 `0` |
| `rate_limit.not_found_per_minute` | `30` | IP 별. `0` 이면 제한하지 않음 |

프록시와 서비스 등록 예시는 `packaging/` 에 있다.

## 백업과 복구

`replica.url` 을 설정하면 백그라운드로 복제한다. DB 파일이 없으면 기동할 때 복원하며, 복제본이 있는데 복원에 실패하면 기동하지 않는다.
저장소 인증은 각 저장소의 표준 방식(환경변수, VM 의 서비스 계정)을 쓴다. 같은 복제본 주소를 두 서버가 함께 쓰지 않는다.

특정 시점으로 되돌리기 : 서버를 멈추고 실행한다. 기존 DB 파일은 `.before-restore-<시각>` 을 붙여 남긴다.

```sh
bin/zzul-tool restore --configName api --at 2026-01-02T15:04:05+09:00   # --at 을 빼면 최신
```

## 개발

`rcnd-common` 은 `go.mod` 에 `require` 로 둔다. 저장소만 clone 해서 바로 빌드할 수 있다. (Go 1.27 이상, Node.js 는 웹 화면 빌드에 필요)

```sh
git clone https://github.com/rcnd-labs/zzul.git && cd zzul
make build
```

- **rcnd 내부 개발** : rcnd 루트의 워크스페이스(`go.work`)에서 `rcnd-common` 을 로컬 디렉터리로 해석한다. `go.work` 가 있으면 `go.mod` 의 버전보다 우선한다. 이 방식으로 만든 빌드는 태그되지 않은 `rcnd-common` 을 쓸 수 있으므로 배포판은 `GOWORK=off` 로 만든다(`make dist`).
- **`go.mod` 를 고칠 때** : `GOWORK=off go mod tidy` 로 실행한다. (워크스페이스가 켜져 있으면 의존이 어긋난다)
- **`rcnd-common` 을 올릴 때** : 새 태그를 만든 뒤 `GOWORK=off go get github.com/rcnd-labs/rcnd-common@<태그>` 로 버전을 올린다.

```sh
make check     # 빌드, vet, gofmt, 테스트(의존 규칙 포함)
make run-api   # config/api.yaml
make run-web   # config/web.yaml
curl http://127.0.0.1:8080/health/check
```

## 성능 측정

```sh
bin/zzul-load seed --db ./data/load.db --count 1000000 --out load.txt   # 빈 DB, 서버를 멈춘 상태
bin/zzul-load run --url http://127.0.0.1:8080 --in load.txt --op resolve --rate 300 --duration 60s
```

`load.txt` 에는 시험용 API 키가 들어 있다.

## 배포판 만들기

```sh
make dist VERSION=0.5.1
```

`dist/` 에 `zzul_<버전>_linux_amd64.tar.gz`, `zzul_<버전>_linux_arm64.tar.gz`, `SHA256SUMS` 를 만든다. 커밋하지 않은 변경이 있으면 실패한다. `go.work` 없이 `go.mod` 의 `rcnd-common` 태그로만 빌드하고, 실행 파일의 `--version` 에 버전, zzul 커밋, `rcnd-common` 버전이 나온다. 설치 방법은 [설치 안내](packaging/INSTALL.md)(압축 파일 안에도 들어 있다) 이다. 라이선스는 MIT(`LICENSE`)이며 제3자 라이선스는 `THIRD_PARTY_NOTICES.txt` 로 함께 담는다.

## 기여와 보안, 라이선스

- 기여 : [CONTRIBUTING.md](CONTRIBUTING.md). 이슈와 PR 은 한국어와 영어 모두 괜찮다. 모든 참여자는 [행동 강령](CODE_OF_CONDUCT.md)을 따른다.
- 보안 취약점은 공개 이슈로 올리지 말고 [SECURITY.md](SECURITY.md) 의 비공개 신고를 이용한다.
- 라이선스 : [MIT](LICENSE). 배포판에는 제3자 라이선스 고지(`THIRD_PARTY_NOTICES.txt`)가 함께 들어 있다.
