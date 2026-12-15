# zzul 설치와 운영

zzul 은 API 서버(`zzul-api`, 관리자 화면 포함)와 웹 서버(`zzul-web`)로 이루어집니다. 이 문서는 [README](https://github.com/rcnd-labs/zzul#설치)에서 간단히 설명한 설치 방법을 자세히 설명하고, 문제가 생겼을 때 해결 방법을 찾아볼 수 있도록 정리한 상세 문서입니다. Linux VM 하나에 둘 다 설치하는 절차를 기준으로 하며, 웹 서버는 다른 서버(Apache, nginx 가 있는 서버)에 따로 둘 수도 있습니다.

## 1. 준비

| 항목 | 내용 |
|---|---|
| 운영체제 | Linux x86_64 또는 arm64, systemd |
| 최소 사양 | 1 vCPU, 메모리 1GB (GCP `e2-micro` 급). 디스크는 링크 100만 건에 약 0.5GB |
| 프록시 | nginx 또는 Apache. TLS 와 도메인을 담당 |
| 백업 저장소 | Cloud Storage, S3 호환 저장소, 다른 디스크 경로 중 하나 (권장) |

- 단축 URL 의 도메인(예: `s.example.com`)과 TLS 인증서를 준비
- 같은 복제본 주소를 두 서버가 함께 사용하지 않음. API 서버는 한 대만 실행

## 2. 내려받기와 검증

[Releases](https://github.com/rcnd-labs/zzul/releases) 에서 서버의 CPU 에 맞는 압축 파일과 `SHA256SUMS` 를 받아 체크섬을 확인하고 압축을 풉니다.

```sh
VERSION=0.5.1
ARCH=$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/')
BASE=https://github.com/rcnd-labs/zzul/releases/download/v$VERSION

curl -LO $BASE/zzul_${VERSION}_linux_${ARCH}.tar.gz
curl -LO $BASE/SHA256SUMS

sha256sum -c SHA256SUMS --ignore-missing      # "OK" 가 나오면 정상
tar xzf zzul_${VERSION}_linux_${ARCH}.tar.gz
cd zzul_${VERSION}_linux_${ARCH}
bin/zzul-api --version
```

## 3. 설치

```sh
sudo useradd --system --home-dir /var/lib/zzul --shell /usr/sbin/nologin zzul

sudo install -d /opt/zzul/bin
sudo install -m 0755 bin/zzul-api bin/zzul-web bin/zzul-tool /opt/zzul/bin/

sudo install -d -m 0750 -o root -g zzul /etc/zzul
sudo install -m 0640 -o root -g zzul packaging/config/api.yaml.example /etc/zzul/api.yaml
sudo install -m 0640 -o root -g zzul packaging/config/web.yaml.example /etc/zzul/web.yaml

sudo install -m 0644 packaging/systemd/zzul-api.service packaging/systemd/zzul-web.service /etc/systemd/system/
```

`/var/lib/zzul`(DB)과 `/var/log/zzul`(로그)은 서비스가 처음 시작할 때 `zzul` 사용자 소유로 만들어집니다.

## 4. API 서버 설정

### 관리자 계정과 세션 키

```sh
sudo /opt/zzul/bin/zzul-tool init --configPath /etc/zzul     # 비밀번호를 두 번 입력
```

한 번에 두 가지를 설정합니다.

- 입력한 비밀번호의 해시를 `/etc/zzul/api.yaml` 의 `admin.accounts` 에 있는 `admin` 계정에 설정. 다른 계정 ID 는 `--admin <ID>` 로 선택(그 ID 가 `api.yaml` 에 있어야 함)
- 세션 서명 키(32바이트 난수)를 생성해 `/etc/zzul/api.env` 의 `ZZUL_ADMIN_SESSION_KEY` 에 설정(권한 0600). 파일의 다른 줄(복제 인증 정보 등)은 유지

이미 값이 있으면 덮어쓰지 않습니다. 비밀번호를 바꾸거나 키를 새로 만들려면 `--force` 를 붙입니다. 키를 바꾸면 모든 로그인이 무효가 되고, 계정을 바꾸면 API 서버를 재기동해야 반영됩니다. 비밀번호는 인자로 받지 않습니다.

직접 설정하려면 `zzul-tool hash-password` 의 출력을 `api.yaml` 의 `password_hash` 에 넣고, `openssl rand -hex 32` 의 값을 `api.env` 에 `ZZUL_ADMIN_SESSION_KEY=` 로 설정합니다(32자 이상).

### 백업(복제) 설정

`/etc/zzul/api.yaml` 의 `replica.url` 을 정합니다.

| 저장소 | 주소 | 인증 |
|---|---|---|
| Cloud Storage | `gs://<버킷>/zzul` | VM 의 서비스 계정에 버킷의 `Storage Object Admin` 부여. VM 밖에서는 `GOOGLE_APPLICATION_CREDENTIALS` 설정 |
| S3 호환 | `s3://<버킷>/zzul` | `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_REGION` 을 `/etc/zzul/api.env` 에 설정 |
| 다른 디스크 | `file:///mnt/backup/zzul` | `zzul` 사용자가 쓸 수 있는 경로 |

- **Cloud Storage 는 권한을 먼저 부여한 뒤 기동**. 권한이 없으면 서버는 동작하지만 복제가 되지 않고 `litestream:` 오류(403)가 로그에 쌓임
- 주소에 키를 넣을 수 없음. (기동 시 설정 오류)
- 설정하지 않으면 백업 없이 동작하며 시작할 때 경고를 남김

## 5. 기동과 확인

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now zzul-api
curl http://127.0.0.1:8080/health/check        # {"status":"ok"}
journalctl -u zzul-api -n 30                   # 복제를 설정했으면 "storage status" 로그가 1분마다 남음
```

설정이 잘못되면 기동하지 않고 원인을 로그로 남깁니다.

## 6. 사이트·업무 그룹·키 등록

관리자 화면은 API 서버가 `/admin/` 으로 제공합니다. 로그인 쿠키가 `Secure` 이므로 HTTPS 이거나 `localhost` 여야 합니다. 서버에 직접 접속할 수 없으면 SSH 터널을 사용합니다.

```sh
ssh -L 8080:127.0.0.1:8080 <서버>             # 이후 브라우저에서 http://localhost:8080/admin/ 접속
```

1. **사이트** : 이름과 기준 주소(`https://s.example.com`) 등록. 기준 주소의 호스트가 단축 URL 의 도메인이 됨. 링크 생성 후에는 변경하지 않음
2. **업무 그룹** : `group_id`(API 요청에 사용), 이름, 링크 유효 기간(5분에서 1년) 등록
3. **API 키** :
   - 웹 서버용 `resolve` 키(해당 사이트 또는 전체)
   - 링크를 만드는 시스템용 `write` 키(사이트, 필요하면 업무 그룹)

키 원문은 발급 직후 한 번만 표시됩니다. 안전한 곳에 보관하세요.

## 7. 웹 서버

```sh
sudo install -m 0600 /dev/null /etc/zzul/web.env
echo "ZZUL_API_KEY=<resolve 키>" | sudo tee /etc/zzul/web.env >/dev/null
sudo systemctl enable --now zzul-web
curl -I http://127.0.0.1:8090/               # 404(안내 화면)이면 정상
```

### 프록시 연결

`packaging/nginx/zzul.conf` 또는 `packaging/apache/zzul.conf` 를 고쳐서 사용합니다.

- 도메인(`server_name`/`ServerName`)과 인증서 경로 변경
- **`Host` 유지** : 접속한 도메인으로 사이트를 판정함
- 프록시를 한 대 거치면 `trusted_proxy_hops: 1`(기본), 프록시 없이 직접 받으면 `0`

```sh
curl -I https://s.example.com/<코드>          # 302 Location: 목적지
```

## 8. 백업과 복구

- 복제를 설정하면 변경이 1초 간격으로 복제본에 반영됨(비정상 종료 직전의 변경만 유실될 수 있음). 대시보드의 "복제"에서 마지막 복제 시각 확인
- **디스크를 잃은 경우** : 같은 설정(`replica.url`)으로 새 VM 에 설치하고 DB 파일 없이 기동하면 복제본에서 복원함. 복제본에 파일이 있는데 복원에 실패하면 기동하지 않음. (빈 DB 로 시작해 복제본을 덮어쓰는 일을 막기 위함)
- **특정 시점으로 되돌리기** : 서버를 멈추고 실행. 기존 DB 파일은 `.before-restore-<시각>` 으로 남음

```sh
sudo systemctl stop zzul-api
sudo -u zzul sh -c 'cd /var/lib/zzul && /opt/zzul/bin/zzul-tool restore --configPath /etc/zzul --configName api --at 2026-01-02T15:04:05+09:00'   # --at 을 빼면 최신
sudo systemctl start zzul-api
```

- 도구는 **현재 디렉터리의 `.env` 를 읽으므로** `zzul` 사용자가 읽을 수 있는 디렉터리(`/var/lib/zzul`)에서 실행. (다른 사용자의 홈 디렉터리에서 실행하면 `open .env: permission denied` 로 실패)
- 링크 100만 건(DB 약 0.4GB)의 복원은 기준 VM 에서 약 40초 소요
- 되돌릴 수 있는 기간은 `replica.retention`(기본 72시간)

## 9. 업그레이드와 롤백

1. 대시보드에서 복제가 지연이 아닌지 확인
2. 새 압축 파일의 체크섬을 확인하고 압축 해제
3. 웹 서버 → API 서버 순서로 정지하고 실행 파일을 교체한 뒤, API 서버 → 웹 서버 순서로 시작

```sh
sudo systemctl stop zzul-web zzul-api
sudo cp -a /opt/zzul/bin /opt/zzul/bin.prev
sudo install -m 0755 bin/zzul-api bin/zzul-web bin/zzul-tool /opt/zzul/bin/
sudo systemctl start zzul-api zzul-web
```

- API 서버는 시작할 때 DB 스키마를 올림. **스키마는 앞으로만 올라감.** 이전 버전의 실행 파일은 더 높은 스키마의 DB 를 열지 않고 기동을 중단
- 롤백이 필요하면 실행 파일을 `bin.prev` 로 되돌리고 `zzul-tool restore --at <업그레이드 전 시각>` 으로 DB 도 복원. (업그레이드 이후의 변경은 사라짐)
- 업그레이드 중에는 짧은 중단이 있음. 웹 서버가 API 서버에 닿지 못하는 동안 안내 화면(일시 오류) 표시

## 10. 설정

전체 예시와 설명은 `packaging/config/api.yaml.example`, `web.yaml.example` 에 있습니다. 비밀값은 환경변수로 줍니다.

| 환경변수 | 대상 | 내용 |
|---|---|---|
| `ZZUL_ADMIN_SESSION_KEY` | API 서버 | 관리자 세션 서명 키 (32자 이상) |
| `ZZUL_API_KEY` | 웹 서버 | `resolve` 키 |

## 11. 문제 해결

설치와 운영 중에 자주 만나는 상황입니다. 서비스 로그는 `sudo journalctl -u zzul-api -n 50`(API 서버), `sudo journalctl -u zzul-web -n 50`(웹 서버)으로 확인합니다. 해결되지 않으면 로그와 함께 [이슈](https://github.com/rcnd-labs/zzul/issues/new/choose)로 알려 주세요.

| 상황 | 원인 | 해결 |
|---|---|---|
| API 서버가 시작되지 않음 | 설정 오류, 같은 DB 를 쓰는 다른 프로세스가 이미 실행 중(`/var/lib/zzul/zzul.db.lock`), 복제본 복원 실패 | API 서버 로그의 마지막 줄에 원인이 적혀 있음. 설정을 고치거나 중복 실행 중인 프로세스를 종료한 뒤 `sudo systemctl restart zzul-api` |
| 단축 URL 을 열면 "지금은 연결할 수 없습니다" 표시 | 웹 서버가 API 서버에 연결하지 못하거나 API 키가 거부됨 | 웹 서버 로그에서 `resolve failed` 확인. `/etc/zzul/web.yaml` 의 `api.url` 이 API 서버 주소인지 확인. `api server rejected the key` 가 보이면 관리자 화면에서 `resolve` 키를 새로 발급해 `/etc/zzul/web.env` 의 `ZZUL_API_KEY` 를 바꾸고 `sudo systemctl restart zzul-web` |
| 단축 URL 을 열면 항상 "주소를 찾을 수 없습니다" 표시 | 접속한 도메인과 일치하는 사이트를 찾지 못함 | 관리자 화면의 사이트 기준 주소 도메인이 접속 도메인과 같은지 확인. 프록시가 `Host` 를 바꾸지 않도록 설정(`packaging/nginx/zzul.conf` 참고) |
| 관리자 화면에서 로그인이 안 됨 | 로그인 쿠키가 HTTPS 또는 `localhost` 에서만 동작 | HTTPS 주소로 접속하거나 SSH 터널(6장)로 `http://localhost:8080/admin/` 접속. 비밀번호를 잊었으면 `zzul-tool init --force` 로 새로 설정 |
| 백업 복제가 되지 않음(대시보드에 "복제 지연" 표시) | 저장소 권한 또는 네트워크 문제 | API 서버 로그에서 `litestream:` 오류 확인. Cloud Storage 에서 403 이면 VM 의 서비스 계정에 버킷의 `Storage Object Admin` 부여 |
| 링크를 중지하거나 목적지를 바꿨는데 바로 반영되지 않음 | 웹 서버가 조회 결과를 잠시 보관(`cache.ttl`, 기본 30초) | 정상 동작. 최대 30초 후 반영됨 |
| 안내 화면(일시 오류)이 나오고 로그에 429 | 없는 코드를 반복해서 요청한 IP 를 일시적으로 제한 | 1분 후 자동 해제. 기준은 `rate_limit.not_found_per_minute` |
