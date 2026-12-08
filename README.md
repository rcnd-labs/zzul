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
