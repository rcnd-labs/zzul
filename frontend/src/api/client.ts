// /admin/api 호출. 오류는 코드와 요청 ID 를 담은 ApiError 로 던진다.
export class ApiError extends Error {
  constructor(
    readonly code: string,
    readonly status: number,
    readonly requestId = '',
    readonly detail = '',
  ) {
    super(code)
  }
}

let onUnauthorized = () => {}

/** 세션이 없거나 끝났을 때 할 일을 등록한다. */
export function setUnauthorizedHandler(fn: () => void) {
  onUnauthorized = fn
}

export async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  let res: Response
  try {
    res = await fetch(`/admin/api${path}`, {
      method,
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch {
    throw new ApiError('NETWORK', 0)
  }
  if (!res.ok) {
    const e = await res.json().catch(() => ({}))
    const err = new ApiError(e.code ?? 'INTERNAL_ERROR', res.status, e.request_id ?? '', e.message ?? '')
    // 로그인 실패(LOGIN_FAILED)도 401 이지만 이동할 일이 아니다.
    if (err.code === 'LOGIN_REQUIRED') onUnauthorized()
    throw err
  }
  return (res.status === 204 ? undefined : await res.json()) as T
}

export const errorCode = (err: unknown) => (err instanceof ApiError ? err.code : '')

/** 오류를 화면에 보일 문구로 바꾼다. */
export function errorText(err: unknown): string {
  const e = err instanceof ApiError ? err : new ApiError('INTERNAL_ERROR', 0)
  switch (e.code) {
    case 'LOGIN_REQUIRED':
      return '로그인이 필요합니다'
    case 'LOGIN_FAILED':
      return '계정 또는 비밀번호가 맞지 않습니다'
    case 'RATE_LIMITED':
      return '시도가 많습니다. 잠시 후 다시 시도하세요'
    case 'STORE_UNAVAILABLE':
      return '데이터를 읽거나 쓸 수 없습니다'
    case 'LINK_PURGED':
      return '보관 기간이 지나 삭제한 링크는 바꿀 수 없습니다'
    case 'LINK_NOT_FOUND':
      return '링크를 찾을 수 없습니다'
    case 'GROUP_DISABLED':
      return '중지한 사이트나 업무 그룹에는 링크를 만들 수 없습니다'
    case 'INVALID_TARGET_URL':
      return 'http(s) 주소를 입력하세요. 단축 URL 사이트는 목적지로 쓸 수 없습니다'
    case 'TARGET_DOMAIN_NOT_ALLOWED':
      return '이 사이트에서 허용하지 않은 도메인입니다'
    case 'NOT_FOUND':
      return '대상을 찾을 수 없습니다. 새로 고쳐 주세요'
    case 'BAD_REQUEST':
      return `입력한 값을 확인하세요 (${e.detail})`
    case 'NETWORK':
      return '서버에 연결하지 못했습니다'
    default:
      return e.requestId ? `처리하지 못했습니다 · 요청 ID ${e.requestId}` : '처리하지 못했습니다'
  }
}
