#!/usr/bin/env bash
# 배포판에 들어가는 제3자 소프트웨어(Go 모듈, 화면의 npm 패키지)의 라이선스 전문을 모은다.
# 사용법: scripts/notices.sh [출력 파일]   (기본 dist/THIRD_PARTY_NOTICES.txt)
# 라이선스 파일이 없는 패키지가 있으면 실패한다. (배포하기 전에 확인하게 함)
set -euo pipefail
cd "$(dirname "$0")/.."
out=${1:-dist/THIRD_PARTY_NOTICES.txt}
mkdir -p "$(dirname "$out")"
missing="$out.missing"
: >"$missing"

# section <이름> <버전> <라이선스 표기> <디렉터리>
section() {
  local files=()
  while IFS= read -r f; do files+=("$f"); done < <(find "$4" -maxdepth 1 -type f \
    \( -iname 'LICEN[SC]E*' -o -iname 'COPYING*' -o -iname 'NOTICE*' \) | sort)
  if [ ${#files[@]} -eq 0 ]; then
    echo "$1" >>"$missing"
    return
  fi
  printf '\n================================================================\n%s %s' "$1" "$2"
  [ -n "$3" ] && printf '  (%s)' "$3"
  printf '\n================================================================\n'
  for f in "${files[@]}"; do
    printf -- '--- %s ---\n' "$(basename "$f")"
    cat "$f"
    printf '\n'
  done
}

{
  echo "zzul 은 MIT 라이선스(LICENSE)로 배포한다. 이 배포판의 실행 파일과 관리자 화면은 아래 소프트웨어를 포함한다."
  echo "MPL-2.0 등 소스 공개 조건이 있는 구성 요소는 변경하지 않고 그대로 포함하며, 소스는 각 모듈의 공개 저장소에서 같은 버전으로 받을 수 있다."

  echo
  echo "# Go 모듈"
  for b in zzul-api zzul-web zzul-tool; do
    GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go list -deps \
      -f '{{with .Module}}{{if not .Main}}{{.Path}}|{{.Version}}|{{.Dir}}{{end}}{{end}}' "./cmd/$b"
  done | sort -u | while IFS='|' read -r path version dir; do
    section "$path" "$version" "" "$dir"
  done

  echo
  echo "# 관리자 화면의 npm 패키지"
  (cd frontend && npm ls --omit=dev --all --parseable 2>/dev/null) | tail -n +2 | sort -u | while read -r dir; do
    name=$(node -p "require('$dir/package.json').name")
    case "$name" in @rolldown/*|lightningcss|lightningcss-*) continue ;; esac # 빌드 도구의 실행 파일이며 산출물에 들어가지 않는다
    version=$(node -p "require('$dir/package.json').version")
    license=$(node -p "const l=require('$dir/package.json').license; typeof l==='string'?l:JSON.stringify(l||'')")
    section "$name" "$version" "$license" "$dir"
  done
} >"$out.tmp" 2>"$out.err" || { cat "$out.err" >&2; exit 1; }
rm -f "$out.err"
if [ -s "$missing" ]; then
  echo "라이선스 파일이 없는 패키지:" >&2
  cat "$missing" >&2
  rm -f "$out.tmp" "$missing"
  exit 1
fi
rm -f "$missing"
mv "$out.tmp" "$out"
echo "wrote $out ($(wc -c <"$out") bytes)"
