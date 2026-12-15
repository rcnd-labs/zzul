<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/brand/zzul-logo-dark.svg">
  <img src="docs/brand/zzul-logo.svg" alt="zzul" width="140">
</picture>

# zzul

**별도의 DB 서버 없이 운영하는 경량 단축 URL 서비스**

[![CI](https://github.com/rcnd-labs/zzul/actions/workflows/ci.yml/badge.svg)](https://github.com/rcnd-labs/zzul/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/rcnd-labs/zzul)](https://github.com/rcnd-labs/zzul/releases) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

[안내 페이지](https://rcnd-labs.github.io/zzul/) · [다운로드](https://github.com/rcnd-labs/zzul/releases) · [설치 안내](packaging/INSTALL.md) · [성능 및 제약사항](#성능-및-제약사항)

</div>

## 프로젝트 개요

긴 URL 을 짧은 주소로 줄여 주는 단축 URL 서비스입니다. Go 로 만들어진 실행파일을 서버(Linux)에 설치하여, 별도의 DB 서버와 연동하지 않고 운영합니다. API 서버(`zzul-api`)와 웹 서버(`zzul-web`)로 구성되고, 내부적으로 정보를 로컬의 SQLite 에 저장하며, Litestream 을 이용하여 별도의 위치나 저장소에 백업하고 복구할 수 있습니다. 웹 서버는 기존의 Apache, nginx 등과 같은 서버를 경유하여 서비스될 수 있습니다.

### 특징

- **가볍게 운영** : SQLite 를 로컬 디스크에 두고 Cloud Storage, S3 호환 저장소, 다른 디스크에 복제함. 지정한 시점으로 복구 가능
- **API 와 전달의 분리** : 링크의 생성·복원은 API 서버, 접속을 목적지로 보내는 일은 웹 서버가 담당함. nginx 나 Apache 뒤에 배치
- **임의 코드와 지정 코드** : 추측하기 어려운 임의 코드를 자동 생성하거나, 읽기 쉬운 코드(별칭)를 직접 지정할 수 있음
- **관리자 화면** : 사이트와 업무 그룹 단위로 API 키와 링크를 관리하고, 클릭 집계와 시스템 상태를 확인함
- **일괄 생성과 도메인 제한** : 링크를 한 번에 1,000건까지 생성하고, 사이트가 허용한 도메인으로만 연결할 수 있음
- **유효 기간과 중지** : 업무 그룹마다 링크의 유효 기간(5분에서 1년)을 정함. 만료되거나 중지한 링크는 안내 화면을 표시

## 아키텍처

```
외부 시스템 ── 생성, 복원, 변경 ──────────────┐
                                           ▼
사용자 ──▶ nginx/Apache ──▶ zzul 웹 서버 ──▶ zzul API 서버 ──Litestream──▶ 복제본
             (TLS, 도메인)     (전달)          (SQLite)
                                           ▲
관리자 ── 관리자 화면 ───────────────────────┘
```

웹 서버는 데이터를 저장하지 않고 API 서버에만 의존합니다. DB 에 접근하는 것은 API 서버뿐이며, 관리자 화면도 API 서버가 제공합니다.

## 설치

### 1. 준비

| 항목 | 내용 |
|---|---|
| 서버 | Linux(x86_64 또는 arm64), systemd |
| 최소 사양 | 1 vCPU, 메모리 1GB (GCP `e2-micro` 급). 디스크는 링크 100만 건에 약 0.5GB |
| 도메인과 인증서 | 단축 URL 에 사용할 도메인(예: `s.example.com`)과 TLS 인증서 |
| 프록시 | nginx 또는 Apache. 웹 서버 앞에서 TLS 와 도메인을 담당 |
| 백업 저장소 | Cloud Storage, S3 호환 저장소, 다른 디스크 경로 중 하나 (권장) |

Go 나 Node.js 는 필요하지 않습니다. 배포판에 실행 파일이 모두 들어 있습니다. 최소 사양에서 측정한 성능과 사용상의 제약은 [성능 및 제약사항](#성능-및-제약사항)을 참고하세요.

### 2. 내려받기와 검증

[Releases](https://github.com/rcnd-labs/zzul/releases) 에서 서버의 CPU 에 맞는 압축 파일과 `SHA256SUMS` 를 받습니다.

```sh
VERSION=0.5.1
ARCH=$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/')
BASE=https://github.com/rcnd-labs/zzul/releases/download/v$VERSION

curl -LO $BASE/zzul_${VERSION}_linux_${ARCH}.tar.gz
curl -LO $BASE/SHA256SUMS

sha256sum -c SHA256SUMS --ignore-missing        # "OK" 가 나오면 정상
tar xzf zzul_${VERSION}_linux_${ARCH}.tar.gz
cd zzul_${VERSION}_linux_${ARCH}
bin/zzul-api --version
```

### 3. 설치

실행 파일, 설정 파일, systemd 서비스 파일을 배치합니다.

```sh
sudo useradd --system --home-dir /var/lib/zzul --shell /usr/sbin/nologin zzul

sudo install -d /opt/zzul/bin
sudo install -m 0755 bin/zzul-api bin/zzul-web bin/zzul-tool /opt/zzul/bin/

sudo install -d -m 0750 -o root -g zzul /etc/zzul
sudo install -m 0640 -o root -g zzul packaging/config/api.yaml.example /etc/zzul/api.yaml
sudo install -m 0640 -o root -g zzul packaging/config/web.yaml.example /etc/zzul/web.yaml

sudo install -m 0644 packaging/systemd/zzul-api.service packaging/systemd/zzul-web.service /etc/systemd/system/
```

데이터(`/var/lib/zzul`)와 로그(`/var/log/zzul`) 디렉터리는 서비스가 처음 시작할 때 만들어집니다.

### 4. 관리자 계정 설정

관리자 비밀번호와 세션 서명 키를 만듭니다. 비밀번호는 두 번 입력합니다.

```sh
sudo /opt/zzul/bin/zzul-tool init --configPath /etc/zzul
```

입력한 비밀번호의 해시는 `/etc/zzul/api.yaml` 의 `admin` 계정에 넣고, 세션 서명 키는 `/etc/zzul/api.env` 에 만듭니다. 이미 값이 있으면 덮어쓰지 않습니다.

### 5. 백업(복제) 설정

`/etc/zzul/api.yaml` 의 `replica.url` 에 백업 저장소를 지정합니다. 설정하지 않으면 백업 없이 동작하며, 시작할 때 경고를 남깁니다.

| 저장소 | 주소 | 인증 |
|---|---|---|
| Cloud Storage | `gs://<버킷>/zzul` | VM 의 서비스 계정에 버킷의 `Storage Object Admin` 부여 |
| S3 호환 | `s3://<버킷>/zzul` | `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_REGION` 을 `/etc/zzul/api.env` 에 설정 |
| 다른 디스크 | `file:///mnt/backup/zzul` | `zzul` 사용자가 쓸 수 있는 경로 |

```yaml
replica:
  url: "gs://my-bucket/zzul"
```

Cloud Storage 는 권한을 먼저 부여한 뒤 기동해야 합니다. 권한이 없으면 서버는 동작하지만 복제가 되지 않고, 로그에 `litestream:` 오류(403)가 쌓입니다.

## 서버 구동

API 서버, 관리자 화면, 웹 서버 순서로 진행합니다. 웹 서버가 사용하는 키를 관리자 화면에서 발급하기 때문입니다.

### API 서버 구동

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now zzul-api

curl http://127.0.0.1:8080/health/check        # {"status":"ok"}
journalctl -u zzul-api -n 30                   # 로그 확인
```

설정이 잘못되면 기동하지 않고 원인을 로그로 남깁니다. API 서버는 한 대만 실행합니다.

### 관리자 화면

관리자 화면은 API 서버가 `/admin/` 으로 제공합니다. 로그인 쿠키가 `Secure` 이므로 HTTPS 이거나 `localhost` 에서만 로그인할 수 있습니다. 서버에 직접 접속할 수 없으면 SSH 터널을 사용합니다.

```sh
ssh -L 8080:127.0.0.1:8080 <서버>              # 이후 브라우저에서 http://localhost:8080/admin/ 접속
```

`zzul-tool init` 에서 정한 관리자 계정(`admin`)과 비밀번호로 로그인하고, 아래 순서로 등록합니다.

1. **사이트** : 이름과 기준 주소(`https://s.example.com`) 등록. 기준 주소의 호스트가 단축 URL 의 도메인이 됨. 링크 생성 후에는 변경하지 않음
2. **업무 그룹** : `group_id`(API 요청에 사용), 이름, 링크 유효 기간(5분에서 1년) 등록
3. **API 키** :
   - 웹 서버용 `resolve` 키 : 단축 URL 의 목적지를 조회하는 권한
   - 외부 시스템용 `write` 키 : 링크를 생성·관리하는 권한. 사이트(필요하면 업무 그룹) 단위로 발급

API 키 원문은 발급 직후 한 번만 표시됩니다. 안전한 곳에 보관하세요. 화면에서는 링크 검색과 중지·재개, 클릭 집계, 시스템 상태(백업 복제 시각 포함)도 확인할 수 있습니다.

### 웹 서버 구동

관리자 화면에서 받은 `resolve` 키를 설정하고 기동합니다.

```sh
sudo install -m 0600 /dev/null /etc/zzul/web.env
echo "ZZUL_API_KEY=<resolve 키>" | sudo tee /etc/zzul/web.env >/dev/null
sudo systemctl enable --now zzul-web

curl -I http://127.0.0.1:8090/                 # 404(안내 화면)이면 정상
```

웹 서버의 주요 설정은 `/etc/zzul/web.yaml` 에 있습니다.

| 설정 | 기본값 | 내용 |
|---|---|---|
| `api.url` | `http://127.0.0.1:8080` | API 서버 주소 |
| `api.key` (`ZZUL_API_KEY`) | 필수 | `resolve` 키 |
| `api.timeout` | `2s` | 초과하면 안내 화면(일시 오류) 표시 |
| `trust_forwarded_host` | `false` | 프록시가 `Host` 를 바꾸는 구성에서 `true` 로 설정 |
| `trusted_proxy_hops` | `1` | 앞에 있는 프록시 수. 프록시 없이 직접 받으면 `0` |
| `rate_limit.not_found_per_minute` | `30` | IP 별 제한. `0` 이면 제한 없음 |

그다음 프록시(nginx 또는 Apache)가 단축 URL 의 도메인을 받아 웹 서버(`127.0.0.1:8090`)로 전달하게 합니다. `packaging/nginx/zzul.conf`, `packaging/apache/zzul.conf` 를 고쳐서 사용합니다.

- 도메인(`server_name`/`ServerName`)과 인증서 경로 변경
- **`Host` 유지** : 접속한 도메인으로 사이트를 판정함
- 프록시를 한 대 거치면 `trusted_proxy_hops: 1`(기본), 프록시 없이 직접 받으면 `0`

```sh
curl -I https://s.example.com/<코드>           # 302 Location: 목적지
```

### 백업과 복구

복제를 설정하면 변경 사항이 1초 간격으로 복제본에 반영됩니다. 디스크를 잃은 경우에는 같은 `replica.url` 로 새 서버에 설치하고 DB 파일 없이 기동하면, 복제본에서 복원합니다. 특정 시점으로 되돌리려면 서버를 멈추고 실행합니다.

```sh
sudo systemctl stop zzul-api
sudo -u zzul sh -c 'cd /var/lib/zzul && /opt/zzul/bin/zzul-tool restore --configPath /etc/zzul --configName api --at 2026-01-02T15:04:05+09:00'   # --at 을 빼면 최신
sudo systemctl start zzul-api
```

업그레이드와 롤백, 문제 해결은 [설치 안내](packaging/INSTALL.md)를 참고하세요.

## 외부 시스템에서 API 요청하기

zzul 은 외부 시스템(업무 시스템, 알림 발송 서버 등)이 API 로 단축 URL 을 만들어 사용하는 구조입니다. 요청은 관리자 화면에서 발급한 `write` 키를 `Authorization: Bearer` 로 보냅니다. 아래는 `curl` 예시이며, 어떤 언어의 HTTP 클라이언트로도 같은 요청을 보낼 수 있습니다.

```sh
API=http://127.0.0.1:8080          # API 서버 주소
KEY=<write 키>
```

- API 서버는 기본적으로 `127.0.0.1:8080` 만 개방함. 같은 서버의 시스템이 호출하면 그대로 사용하고, 다른 서버에서 호출하면 `/etc/zzul/api.yaml` 의 `server.listen` 을 사설 IP 로 변경함. 인터넷에 직접 개방하지 않고 방화벽이나 프록시(TLS)로 접근 대상을 제한할 것
- 요청과 응답은 JSON. 오류는 `{"code": "...", "message": "..."}` 형태로 반환됨

### 링크 만들기

```sh
# 임의 코드 : 추측하기 어려운 코드를 자동 생성
curl -s -H "Authorization: Bearer $KEY" \
  -d '{"group_id":"notice","target_url":"https://example.com/events/1"}' $API/v1/links

# 지정 코드(별칭) : 읽기 쉬운 코드를 직접 지정
curl -s -H "Authorization: Bearer $KEY" \
  -d '{"group_id":"notice","target_url":"https://example.com/sale","code":"summer-sale"}' $API/v1/links
```

응답의 `short_url` 이 사용자에게 전달할 단축 URL 입니다. `ttl`(예: `"72h"`)로 링크의 유효 기간을 정할 수 있으며, 생략하면 업무 그룹의 유효 기간을 사용합니다. 임의 코드는 업무 그룹의 유효 기간보다 길게 정할 수 없습니다.

한 번에 최대 1,000건을 만들려면 일괄 생성을 사용합니다.

```sh
curl -s -H "Authorization: Bearer $KEY" \
  -d '{"group_id":"notice","items":[{"target_url":"https://example.com/a"},{"target_url":"https://example.com/b","code":"b-page"}]}' \
  $API/v1/links/batch
```

### 단축 URL 의 목적지 확인

```sh
curl -s -H "Authorization: Bearer $KEY" -G \
  --data-urlencode "short_url=https://s.example.com/summer-sale" $API/v1/resolve
```

만료, 중지, 없는 링크는 `LINK_EXPIRED`, `LINK_DISABLED`, `LINK_NOT_FOUND` 오류로 반환됩니다.

### 링크 조회와 관리

```sh
curl -s -H "Authorization: Bearer $KEY" "$API/v1/links?q=summer" | jq .            # 검색
ID=$(curl -s -H "Authorization: Bearer $KEY" "$API/v1/links?q=summer-sale" | jq -r '.items[0].link_id')

curl -s -H "Authorization: Bearer $KEY" $API/v1/links/$ID | jq .                  # 상세와 변경 이력
curl -H "Authorization: Bearer $KEY" -X PUT -d '{"target_url":"https://example.com/sale2"}' $API/v1/links/$ID/target   # 목적지 변경(별칭만)
curl -H "Authorization: Bearer $KEY" -X POST $API/v1/links/$ID/disable            # 중지
curl -H "Authorization: Bearer $KEY" -X POST $API/v1/links/$ID/enable             # 재개
```

중지하거나 목적지를 바꾸면 웹 서버의 캐시(`cache.ttl`, 기본 30초)가 끝날 때까지 이전 값이 남을 수 있습니다.

## API 목록

### 링크 API

외부 시스템이 사용하는 API 입니다. `write` 키로 호출하며, `resolve` 키는 `resolve` 와 `clicks` 만 호출할 수 있습니다.

| 메서드 | 경로 | 설명 |
|---|---|---|
| POST | `/v1/links` | 링크 생성. 본문 `group_id`, `target_url`, `code`(선택), `ttl`(선택) |
| POST | `/v1/links/batch` | 링크 일괄 생성(최대 1,000건). 본문 `group_id`, `items` |
| GET | `/v1/links` | 링크 목록과 검색. 쿼리 `site_id`, `group_id`, `status_type`, `q`, `limit`, `cursor` |
| GET | `/v1/links/{linkId}` | 링크 상세와 변경 이력 |
| PUT | `/v1/links/{linkId}/target` | 목적지 변경(별칭 링크만). 본문 `target_url` |
| POST | `/v1/links/{linkId}/disable` | 링크 중지 |
| POST | `/v1/links/{linkId}/enable` | 링크 재개 |
| GET | `/v1/resolve` | 단축 URL 의 목적지 조회. 쿼리 `short_url` |
| POST | `/v1/clicks` | 클릭 수 보고(웹 서버가 사용). 본문 `items` |
| GET | `/health/check` | 상태 확인(인증 없음) |

### 관리 API

관리자 화면이 사용하는 API 입니다. `/admin/api/login` 으로 로그인한 세션 쿠키로 호출합니다. 링크 관련 경로는 `/admin/api/links` 아래에 링크 API 와 같은 형태로 있으며, 링크를 만들 때는 본문에 `site_id` 를 추가합니다.

| 메서드 | 경로 (`/admin/api` 아래) | 본문 |
|---|---|---|
| POST | `/login`, `/logout` | `id`, `password` |
| GET, POST | `/sites` | `site_name`, `base_url` |
| PATCH | `/sites/{siteId}` | `site_name`, `base_url`, `status_type`. 호스트를 변경하면 배포한 단축 URL 이 열리지 않음 |
| GET, POST | `/sites/{siteId}/groups` | `group_id`, `group_name`, `link_ttl` |
| PATCH | `/sites/{siteId}/groups/{groupId}` | `group_name`, `link_ttl`, `status_type` |
| GET, POST | `/keys` | `key_name`, `permission_type`, `site_id`, `group_id` |
| DELETE | `/keys/{keyId}` | — (폐기) |

## 성능 및 제약사항

### 성능

최소 사양인 GCP `e2-micro`(공유 vCPU 2개, 메모리 1GB)에 배포판을 설치하고, 링크 100만 건(DB 약 0.4GB)으로 측정한 결과입니다. (2026-12-09, `v0.5.0` 으로 측정. 부하는 `e2-medium` 에서 내부 IP 로 전송)

| 항목 | 목표 | 측정 |
|---|---|---|
| 접속(복원) 지연, 지속 초당 100건 | 95% 의 요청이 20ms 이내 | 95% 의 요청이 5.7ms 이내 |
| 접속 순간 초당 300건 60초 | 처리 | 초당 300건 처리, 95% 의 요청이 2.0ms 이내, 실패 0 |
| 생성 지연, 초당 100건 | 95% 의 요청이 50ms 이내 | 95% 의 요청이 7.2ms 이내 |
| 일괄 생성 1,000건 | 5초 이내 | 0.15초에서 0.20초 |
| 강제 종료(`kill -9`) 후 | 성공 응답한 건 보존 | 보존, 재기동 3.1초 |
| 복제본으로 복원 | 링크 수 일치 | 1,054,602건 일치, 37초 |

표에 쓰인 용어는 다음과 같습니다.

- **지연** : 요청을 보낸 뒤 응답이 끝날 때까지 걸린 시간. "95% 의 요청이 20ms 이내"는 요청 100건 중 95건이 20ms 안에 응답했다는 뜻. 평균은 일부 느린 요청이 묻힐 수 있어 사용하지 않음
- **초당 건수(TPS)** : 서버가 1초 동안 처리한 요청 수. 시험 조건의 "초당 100건"은 그 속도로 요청을 보냈다는 뜻이고, 측정 결과의 "초당 300건 처리"는 서버가 실제로 처리한 수

### 제약사항

- **공유 vCPU 의 성능 저하** : `e2-micro` 같은 공유 vCPU 는 CPU 크레딧을 다 쓰면 순간 성능의 약 1/8 로 제한됨. 같은 생성 시험에서 크레딧 소진 후 95% 의 요청이 1.3초에서 2초 이내에 끝났고, 처리량은 초당 35건에서 63건으로 떨어짐. 지속적으로 높은 요청이 들어오면 공유 코어가 아닌 사양을 사용
- **API 서버 1대 운영** : 로컬 SQLite 를 사용하므로 같은 복제본 주소를 여러 서버가 함께 사용할 수 없음. API 서버는 한 대만 실행하고, 웹 서버는 다른 서버에 따로 배치 가능
- **디스크 용량** : 링크 100만 건에 약 0.5GB 필요. 데이터는 영구 디스크에 배치
- **백업(복제) 저장소** : 설정은 선택이지만 운영에서는 권장함. 설정하지 않으면 서버 디스크가 유일한 사본
- **검증하지 않은 항목** : `arm64` 실행 파일의 실행, Apache 설정 예시, 웹 서버 캐시를 켠 경로의 부하, `e2-medium` 이상 사양의 지속 처리량

## 기여와 보안, 라이선스

- 기여 : [CONTRIBUTING.md](CONTRIBUTING.md) 를 참고해 주세요. 이슈와 PR 은 한국어와 영어 모두 괜찮습니다. 모든 참여자는 [행동 강령](CODE_OF_CONDUCT.md)을 따라 주세요.
- 보안 : 취약점은 공개 이슈로 올리지 말고 [SECURITY.md](SECURITY.md) 의 비공개 신고를 이용해 주세요.
- 라이선스 : [MIT](LICENSE) 입니다. 배포판에는 제3자 라이선스 고지(`THIRD_PARTY_NOTICES.txt`)가 함께 들어 있습니다.
