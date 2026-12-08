export type TtlUnit = 'm' | 'h' | 'd'
export const TTL_UNITS: { value: TtlUnit; title: string; seconds: number }[] = [
  { value: 'm', title: '분', seconds: 60 },
  { value: 'h', title: '시간', seconds: 3600 },
  { value: 'd', title: '일', seconds: 86400 },
]

/** 서버의 기간 표기("72h0m0s")를 초로 바꾼다. */
export function durationSeconds(text: string): number {
  const m = /^(?:(\d+)h)?(?:(\d+)m)?(?:(\d+)s)?$/.exec(text)
  return m ? Number(m[1] ?? 0) * 3600 + Number(m[2] ?? 0) * 60 + Number(m[3] ?? 0) : 0
}

/** 나누어떨어지는 가장 큰 단위의 값과 단위. 분으로도 나뉘지 않으면 분의 소수이다. */
export function splitTtl(text: string): { value: number; unit: TtlUnit } {
  const seconds = durationSeconds(text)
  const unit = [...TTL_UNITS].reverse().find((u) => seconds % u.seconds === 0) ?? TTL_UNITS[0]
  return { value: seconds / unit.seconds, unit: unit.value }
}

/** 값과 단위를 서버에 보낼 기간 표기로 바꾼다. 서버의 표기에는 일 단위가 없다. */
export function joinTtl(value: number, unit: TtlUnit): string {
  return `${Math.round(value * TTL_UNITS.find((u) => u.value === unit)!.seconds)}s`
}

export function ttlText(text: string): string {
  const { value, unit } = splitTtl(text)
  const title = TTL_UNITS.find((u) => u.value === unit)!.title
  return `${Number(value.toFixed(2))}${title}`
}

const seoul = new Intl.DateTimeFormat('sv-SE', {
  timeZone: 'Asia/Seoul', year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit',
})

/** 서울 시각 "2026-12-08 14:05". 값이 없으면 "-". */
export const dateTime = (iso: string | null | undefined) => (iso ? seoul.format(new Date(iso)) : '-')
export const date = (iso: string) => dateTime(iso).slice(0, 10)

export const hostOf = (baseUrl: string) => baseUrl.replace(/^https?:\/\//, '')

/** 로그인 뒤에 돌아갈 화면 경로. 이 앱 안의 경로만 받는다. */
export function safeRedirect(value: unknown): string {
  return typeof value === 'string' && value.startsWith('/') && !value.startsWith('//') && !value.startsWith('/login')
    ? value
    : '/'
}

export const LINK_STATUS = {
  active: { text: '사용', color: 'success' },
  disabled: { text: '중지', color: undefined },
  expired: { text: '만료', color: undefined },
} as const

export const shortText = (url: string) => url.replace(/^https?:\/\//, '')

export function bytes(n: number): string {
  if (n < 1024) return `${n}B`
  const units = ['KB', 'MB', 'GB']
  let i = -1
  do {
    n /= 1024
    i++
  } while (n >= 1024 && i < units.length - 1)
  return `${n < 10 ? n.toFixed(1) : Math.round(n)}${units[i]}`
}

/** 이력의 주체. "admin:<계정>" 또는 "key:<key_id>". */
export function actorText(actor: string, keyName: (keyId: string) => string | undefined): string {
  const [kind, name = ''] = actor.split(/:(.*)/s)
  return kind === 'key' ? `API: ${keyName(name) ?? name}` : name
}
