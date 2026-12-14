#!/usr/bin/env bash
# 배포판 만들기 : VERSION=0.5.0 scripts/dist.sh   (보통 `make dist VERSION=0.5.0`)
# linux/amd64, linux/arm64 의 압축 파일과 SHA256SUMS 를 dist/ 에 만든다.
# 커밋하지 않은 변경이 있으면 실패한다. (배포판의 버전이 커밋과 일치하게 함)
# 워크스페이스(go.work)를 쓰지 않고 go.mod 의 태그된 rcnd-common 으로만 빌드한다. (로컬의 태그되지 않은 변경이 섞이지 않게 함)
set -euo pipefail
export GOWORK=off
cd "$(dirname "$0")/.."

VERSION=${VERSION:?"VERSION 이 필요합니다. 예: make dist VERSION=0.5.0"}
case "$VERSION" in *[!0-9A-Za-z.+-]* | "") echo "VERSION 형식이 잘못되었습니다: $VERSION" >&2; exit 1 ;; esac

if [ -n "$(git status --porcelain)" ]; then
  echo "커밋하지 않은 변경이 있습니다." >&2
  git status --short >&2
  exit 1
fi
common=$(go list -m -f '{{.Version}}' github.com/rcnd-labs/rcnd-common)
build="$(git rev-parse --short=12 HEAD)+common.$common"

rm -rf dist
mkdir -p dist
make web
scripts/notices.sh dist/THIRD_PARTY_NOTICES.txt

# macOS 의 tar(bsdtar)는 확장 속성(com.apple.*)을 담아 Linux 에서 풀 때 경고가 난다. 담지 않는다.
if tar --version | grep -q GNU; then owner=(--owner=0 --group=0); noxattr=(); else owner=(--uid 0 --gid 0 --uname root --gname root); noxattr=(--no-xattrs --no-mac-metadata); fi

for arch in amd64 arm64; do
  name="zzul_${VERSION}_linux_${arch}"
  stage="dist/$name"
  mkdir -p "$stage/bin"
  for b in zzul-api zzul-web zzul-tool; do
    CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath \
      -ldflags "-s -w -X main.version=$VERSION -X main.build=$build" -o "$stage/bin/$b" "./cmd/$b"
  done
  cp -R packaging "$stage/packaging"
  cp LICENSE dist/THIRD_PARTY_NOTICES.txt "$stage/"
  COPYFILE_DISABLE=1 tar -C dist "${owner[@]}" "${noxattr[@]}" -czf "dist/$name.tar.gz" "$name"
  rm -rf "$stage"
done
rm -f dist/THIRD_PARTY_NOTICES.txt
(cd dist && shasum -a 256 ./*.tar.gz | sed 's# \./# #' >SHA256SUMS && cat SHA256SUMS)
echo "version $VERSION build $build"
