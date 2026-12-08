# zzul

단축 URL 서버. API 서버(`zzul-api`)와 웹 서버(`zzul-web`)로 구성한다.

## 개발

rcnd 워크스페이스(`go.work`) 안에서 빌드한다. `rcnd-common` 은 `go.mod` 에 두지 않는다.

```sh
make check     # 빌드, vet, gofmt, 테스트(의존 규칙 포함)
make run-api   # config/api.yaml
make run-web   # config/web.yaml
curl http://127.0.0.1:8080/health/check
```

- `experiments/` : 설계 확인용 시험. 제품 코드가 아니다.

## 관리 API 와 링크 API 사용 예

관리 화면이 없는 동안 사이트·업무 그룹·API 키는 관리 API(`/admin/api`)로 등록한다. `jq` 가 필요하다.

### 1. 관리자 계정

```sh
make build
cp config/api.yaml config/api-local.yaml   # git 에 넣지 않는 파일
bin/zzul-tool hash-password                # 비밀번호를 두 번 입력하면 해시를 출력한다
```

`config/api-local.yaml` 끝에 더한다.

```yaml
admin:
  accounts:
    - id: admin
      password_hash: "<hash-password 의 출력>"
```

세션 서명 키(32자 이상)는 환경변수로 준다.

```sh
export ZZUL_ADMIN_SESSION_KEY=$(openssl rand -hex 32)
make run-api ARGS="--configName api-local"
```

### 2. 등록 (다른 터미널)

```sh
B=http://127.0.0.1:8080
curl -c .token -d '{"id":"admin","password":"<비밀번호>"}' $B/admin/api/login

SITE=$(curl -s -b .token -d '{"name":"main","base_url":"https://s.example.com"}' $B/admin/api/sites | jq -r .site_id)
curl -b .token -d '{"group_id":"notice","name":"공지","link_ttl":"72h"}' $B/admin/api/sites/$SITE/groups
KEY=$(curl -s -b .token -d "{\"name\":\"dev\",\"permission\":\"write\",\"site_id\":\"$SITE\"}" $B/admin/api/keys | jq -r .api_key)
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
| GET, POST | `/sites` | `name`, `base_url` |
| PATCH | `/sites/{siteId}` | `name`, `status` |
| GET, POST | `/sites/{siteId}/groups` | `group_id`, `name`, `link_ttl` |
| PATCH | `/sites/{siteId}/groups/{groupId}` | `name`, `link_ttl`, `status` |
| GET, POST | `/keys` | `name`, `permission`, `site_id`, `group_id` |
| DELETE | `/keys/{keyId}` | — (폐기) |
