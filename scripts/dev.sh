#!/usr/bin/env bash
# 로컬 확인용 : API 서버와 웹 서버를 한 번에 띄운다. `make dev` 로 실행한다.
# 설정, DB, 로그는 .dev/ 에 두며 다음 실행에 그대로 쓴다. 처음부터 다시 하려면 `make dev-reset`.
# 127.0.0.1 에서만 열리는 개발용이며 운영 설정에 쓰지 않는다.
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077

API_PORT=${API_PORT:-8080}
WEB_PORT=${WEB_PORT:-8090}
PASSWORD=${DEV_PASSWORD:-zzul-dev-password}
DIR=.dev
API=http://127.0.0.1:$API_PORT

for port in "$API_PORT" "$WEB_PORT"; do
  if lsof -nP -iTCP:"$port" -sTCP:LISTEN >/dev/null 2>&1; then
    echo "$port 포트를 이미 쓰고 있습니다. 그 서버를 끄거나 'make dev API_PORT=18080 WEB_PORT=18090' 처럼 실행하세요." >&2
    exit 1
  fi
done

mkdir -p $DIR
[ -s $DIR/session.key ] || openssl rand -hex 32 >$DIR/session.key
hash=$(printf '%s\n%s\n' "$PASSWORD" "$PASSWORD" | bin/zzul-tool hash-password 2>/dev/null | tail -1)

cat >$DIR/api.yaml <<EOF
app_id: zzul-api-dev
server: { listen: "127.0.0.1:$API_PORT" }
store: { path: $DIR/zzul.db }
click: { flush_interval: 5s }
admin:
  accounts:
    - { id: admin, password_hash: '$hash' }
EOF
cat >$DIR/web.yaml <<EOF
app_id: zzul-web-dev
server: { listen: "127.0.0.1:$WEB_PORT" }
api: { url: "$API" }
cache: { ttl: 10s, negative_ttl: 5s }
click: { report_interval: 5s }
EOF

pids=()
stop() {
  trap - EXIT INT TERM
  # 웹 서버를 먼저 끈다.
  for ((i = ${#pids[@]} - 1; i >= 0; i--)); do
    kill "${pids[i]}" 2>/dev/null || true
    wait "${pids[i]}" 2>/dev/null || true
  done
}
trap stop EXIT
trap 'exit 0' INT TERM

# wait_up <pid> <주소> <이름>
wait_up() {
  for _ in $(seq 100); do
    kill -0 "$1" 2>/dev/null || break
    curl -s -o /dev/null "$2" && return
    sleep 0.1
  done
  echo "$3 가 시작하지 못했습니다. 위의 로그를 확인하세요." >&2
  exit 1
}

ZZUL_ADMIN_SESSION_KEY=$(<$DIR/session.key) bin/zzul-api --configPath $DIR --configName api --logBasePath $DIR/logs &
pids+=($!)
wait_up $! $API/health/check "API 서버"

# 처음 한 번 : 사이트, 업무 그룹, 예시 링크, 웹 서버용 키를 만든다.
if [ ! -s $DIR/web.key ]; then
  cookie=$(curl -sf -D - -o /dev/null $API/admin/api/login -d "{\"id\":\"admin\",\"password\":\"$PASSWORD\"}" |
    sed -n 's/^[Ss]et-[Cc]ookie: \([^;]*\).*/\1/p')
  post() { curl -sS --fail-with-body -H "Cookie: $cookie" "$API/admin/api$1" -d "$2"; }
  field() { sed -n "s/.*\"$1\":\"\([^\"]*\)\".*/\1/p"; }

  site=$(post /sites "{\"site_name\":\"로컬\",\"base_url\":\"http://localhost:$WEB_PORT\"}" | field site_id)
  post "/sites/$site/groups" '{"group_id":"dev","group_name":"개발","link_ttl":"168h"}' >/dev/null
  post /links "{\"site_id\":\"$site\",\"group_id\":\"dev\",\"code\":\"hello\",\"target_url\":\"https://example.com/\"}" >/dev/null
  key=$(post /keys "{\"key_name\":\"web-dev\",\"permission_type\":\"resolve\",\"site_id\":\"$site\"}" | field api_key)
  [ -n "$key" ] || { echo "웹 서버용 키를 만들지 못했습니다. 'make dev-reset' 후 다시 실행하세요." >&2; exit 1; }
  echo "$key" >$DIR/web.key
fi

ZZUL_API_KEY=$(<$DIR/web.key) bin/zzul-web --configPath $DIR --configName web --logBasePath $DIR/logs &
pids+=($!)
wait_up $! "http://127.0.0.1:$WEB_PORT/" "웹 서버"

cat <<EOF

  관리자 화면  http://localhost:$API_PORT/admin/   (admin / $PASSWORD)
  예시 링크    http://localhost:$WEB_PORT/hello
  종료         Ctrl+C

EOF

# 둘 중 하나가 끝나면 함께 끈다.
while kill -0 "${pids[0]}" 2>/dev/null && kill -0 "${pids[1]}" 2>/dev/null; do sleep 1; done
echo "서버가 종료되었습니다. 위의 로그를 확인하세요." >&2
exit 1
