# zzul 설치와 운영

zzul 은 API 서버(`zzul-api`, 관리자 화면 포함)와 웹 서버(`zzul-web`)로 이루어진다. 이 문서는 Linux VM 하나에 둘 다 설치하는 절차이다. 웹 서버는 다른 서버(Apache, nginx 가 있는 서버)에 따로 둘 수도 있다.

## 1. 준비

| 항목 | 내용 |
|---|---|
| 운영체제 | Linux x86_64 또는 arm64, systemd |
| 자원 | 1 vCPU, 메모리 1GB 이상. 디스크는 링크 100만 건에 약 0.5GB |
| 프록시 | nginx 또는 Apache (TLS 와 도메인을 맡는다) |
| 백업 저장소 | Cloud Storage, S3 호환 저장소, 다른 디스크 경로 중 하나 (권장) |

- 단축 URL 의 도메인(예: `s.example.com`)과 TLS 인증서를 준비한다.
- 같은 복제본 주소를 두 서버가 함께 쓰지 않는다. API 서버는 한 대만 실행한다.

## 2. 내려받기와 검증

```sh
sha256sum -c SHA256SUMS --ignore-missing      # 받은 압축 파일의 체크섬 확인
tar xzf zzul_<버전>_linux_<arch>.tar.gz
cd zzul_<버전>_linux_<arch>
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

`/var/lib/zzul`(DB), `/var/log/zzul`(로그)는 서비스가 처음 시작할 때 `zzul` 사용자 소유로 만들어진다.

## 4. API 서버 설정

### 관리자 계정과 세션 키

```sh
sudo /opt/zzul/bin/zzul-tool init --configPath /etc/zzul     # 비밀번호를 두 번 입력한다
```

한 번에 두 가지를 한다.
- 입력한 비밀번호의 해시를 `/etc/zzul/api.yaml` 의 `admin.accounts` 에 있는 `admin` 계정에 넣는다. 다른 계정 ID 는 `--admin <ID>` 로 고른다(그 ID 가 `api.yaml` 에 있어야 한다).
- 세션 서명 키(32바이트 난수)를 만들어 `/etc/zzul/api.env` 의 `ZZUL_ADMIN_SESSION_KEY` 에 넣는다(권한 0600). 파일의 다른 줄(복제 인증 정보 등)은 그대로 둔다.

이미 값이 있으면 덮어쓰지 않는다. 비밀번호를 바꾸거나 키를 새로 만들려면 `--force` 를 붙인다. 키를 바꾸면 모든 로그인이 무효가 되고, 계정을 바꾸면 API 서버를 재기동해야 반영된다. 비밀번호는 인자로 받지 않는다.

직접 하려면 `zzul-tool hash-password` 의 출력을 `api.yaml` 의 `password_hash` 에 넣고, `openssl rand -hex 32` 의 값을 `ZZUL_ADMIN_SESSION_KEY=` 로 `api.env` 에 둔다(32자 이상).

### 백업(복제) 설정

`/etc/zzul/api.yaml` 의 `replica.url` 을 정한다.

| 저장소 | 주소 | 인증 |
|---|---|---|
| Cloud Storage | `gs://<버킷>/zzul` | VM 의 서비스 계정에 버킷의 `Storage Object Admin` 을 준다. VM 밖에서는 `GOOGLE_APPLICATION_CREDENTIALS` |
| S3 호환 | `s3://<버킷>/zzul` | `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_REGION` 을 `/etc/zzul/api.env` 에 둔다 |
| 다른 디스크 | `file:///mnt/backup/zzul` | `zzul` 사용자가 쓸 수 있는 경로 |

- **Cloud Storage 는 권한을 먼저 준 뒤 기동한다.** 권한이 없으면 서버는 동작하지만 복제가 되지 않고 `litestream:` 오류(403)가 로그에 쌓인다.
- 주소에 키를 넣을 수 없다. (기동 시 설정 오류)
- 설정하지 않으면 백업 없이 동작하며 시작할 때 경고를 남긴다.

## 5. 기동과 확인

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now zzul-api
curl http://127.0.0.1:8080/health/check        # {"status":"ok"}
journalctl -u zzul-api -n 30                   # 복제를 설정했으면 "storage status" 로그가 1분마다 남는다
```

설정이 잘못되면 기동하지 않고 원인을 로그로 남긴다.

## 6. 사이트·업무 그룹·키 등록

관리자 화면은 API 서버가 `/admin/` 으로 제공한다. 로그인 쿠키가 `Secure` 이므로 HTTPS 이거나 `localhost` 여야 한다. 서버에 직접 접속할 수 없으면 SSH 터널을 쓴다.

```sh
ssh -L 8080:127.0.0.1:8080 <서버>             # 그리고 http://localhost:8080/admin/ 을 연다
```

1. **사이트** : 이름과 기준 주소(`https://s.example.com`)를 등록한다. 기준 주소의 호스트가 단축 URL 의 도메인이다. 링크가 생긴 뒤에는 바꾸지 않는다.
2. **업무 그룹** : `group_id`(API 요청에 쓰는 값), 이름, 링크 유효 기간(5분~1년)을 등록한다.
3. **API 키** :
   - 웹 서버용 `resolve` 키(해당 사이트 또는 전체)
   - 링크를 만드는 시스템용 `write` 키(사이트, 필요하면 업무 그룹)

키 원문은 발급 직후 한 번만 보인다. 안전한 곳에 보관한다.

## 7. 웹 서버

```sh
sudo install -m 0600 /dev/null /etc/zzul/web.env
echo "ZZUL_API_KEY=<resolve 키>" | sudo tee /etc/zzul/web.env >/dev/null
sudo systemctl enable --now zzul-web
curl -I http://127.0.0.1:8090/               # 404 (안내 화면). 연결되면 정상
```

### 프록시 연결

`packaging/nginx/zzul.conf` 또는 `packaging/apache/zzul.conf` 를 고쳐 쓴다.

- 도메인(`server_name`/`ServerName`)과 인증서 경로를 바꾼다.
- **`Host` 를 유지한다.** (접속한 도메인으로 사이트를 판정한다)
- 프록시를 한 대 거치면 `trusted_proxy_hops: 1`(기본)이다. 프록시 없이 직접 받으면 `0` 이다.

```sh
curl -I https://s.example.com/<코드>          # 302 Location: 목적지
```

## 8. 백업과 복구

- 복제를 설정하면 변경이 1초 간격으로 복제본에 반영된다(비정상 종료 직전의 변경만 유실될 수 있다). 대시보드의 "복제"에서 마지막 복제 시각을 본다.
- **디스크를 잃은 경우** : 같은 설정(`replica.url`)으로 새 VM 에 설치하고 DB 파일 없이 기동하면 복제본에서 복원한다. 복제본에 파일이 있는데 복원에 실패하면 기동하지 않는다. (빈 DB 로 시작해 복제본을 덮어쓰는 일을 막기 위함)
- **특정 시점으로 되돌리기** : 서버를 멈추고 실행한다. 기존 DB 파일은 `.before-restore-<시각>` 으로 남는다.

```sh
sudo systemctl stop zzul-api
sudo -u zzul sh -c 'cd /var/lib/zzul && /opt/zzul/bin/zzul-tool restore --configPath /etc/zzul --configName api --at 2026-01-02T15:04:05+09:00'   # --at 을 빼면 최신
sudo systemctl start zzul-api
```

- 도구는 **현재 디렉터리의 `.env` 를 읽으므로** `zzul` 사용자가 읽을 수 있는 디렉터리(`/var/lib/zzul`)에서 실행한다. (다른 사용자의 홈 디렉터리에서 실행하면 `open .env: permission denied` 로 실패한다)
- 링크 100만 건(DB 약 0.4GB)의 복원은 기준 VM 에서 약 40초였다.

- 되돌릴 수 있는 기간은 `replica.retention`(기본 72시간)이다.

## 9. 업그레이드와 롤백

1. 대시보드에서 복제가 지연이 아닌지 확인한다.
2. 새 압축 파일의 체크섬을 확인하고 풀어 둔다.
3. 웹 서버 → API 서버 순서로 멈추고 실행 파일을 바꾼 뒤 API 서버 → 웹 서버 순서로 시작한다.

```sh
sudo systemctl stop zzul-web zzul-api
sudo cp -a /opt/zzul/bin /opt/zzul/bin.prev
sudo install -m 0755 bin/zzul-api bin/zzul-web bin/zzul-tool /opt/zzul/bin/
sudo systemctl start zzul-api zzul-web
```

- API 서버는 시작할 때 DB 스키마를 올린다. **스키마는 앞으로만 올라간다.** 이전 버전의 실행 파일은 더 높은 스키마의 DB 를 열지 않고 기동을 중단한다.
- 롤백이 필요하면 실행 파일을 `bin.prev` 로 되돌리고 `zzul-tool restore --at <업그레이드 전 시각>` 으로 DB 도 되돌린다. (업그레이드 이후의 변경은 사라진다)
- 업그레이드 중에는 짧은 중단이 있다. 웹 서버가 API 서버에 닿지 못하는 동안 안내 화면(일시 오류)이 보인다.

## 10. 설정

전체 예시와 설명은 `packaging/config/api.yaml.example`, `web.yaml.example` 에 있다. 비밀값은 환경변수로 준다.

| 환경변수 | 대상 | 내용 |
|---|---|---|
| `ZZUL_ADMIN_SESSION_KEY` | API 서버 | 관리자 세션 서명 키 (32자 이상) |
| `ZZUL_API_KEY` | 웹 서버 | `resolve` 키 |

## 11. 문제 해결

| 증상 | 확인 |
|---|---|
| API 서버가 기동하지 않는다 | `journalctl -u zzul-api -n 50`. 설정 오류, 잠금(`/var/lib/zzul/zzul.db.lock`, 다른 프로세스가 같은 DB 사용), 복원 실패 |
| 링크가 열리지 않고 "지금은 연결할 수 없습니다" | 웹 서버 로그의 `resolve failed`, `api.url`, 키. `api server rejected the key` 이면 `ZZUL_API_KEY` 가 틀렸거나 폐기됨 |
| 항상 "주소를 찾을 수 없습니다" | 프록시가 `Host` 를 바꾸지 않았는지, 사이트의 기준 주소 도메인이 접속 도메인과 같은지 |
| 429 (일시 오류 화면) | 없는 코드를 반복한 IP 의 제한. 1분 뒤 풀린다. `rate_limit.not_found_per_minute` |
| 대시보드에 "백업 복제가 지연" | `journalctl` 의 복제 오류, 저장소 인증과 네트워크 |
| 로그인이 안 된다 | HTTPS 또는 `localhost` 인지, `admin.accounts` 의 해시, 세션 키 |
| 중지·목적지 변경이 바로 반영되지 않는다 | 웹 서버의 `cache.ttl`(기본 30초) 동안 이전 값이 남는다 |
