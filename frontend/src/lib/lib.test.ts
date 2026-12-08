import { describe, expect, it } from 'vitest'
import { ApiError, errorText } from '../api/client'
import { actorText, bytes, dateTime, durationSeconds, joinTtl, safeRedirect, splitTtl, ttlText } from './format'

describe('ttl', () => {
  it('서버 표기를 읽고 큰 단위로 보인다', () => {
    expect(durationSeconds('72h0m0s')).toBe(259200)
    expect(splitTtl('72h0m0s')).toEqual({ value: 3, unit: 'd' })
    expect(ttlText('30m0s')).toBe('30분')
    expect(ttlText('36h0m0s')).toBe('36시간')
    expect(ttlText('5m1s')).toBe('5.02분')
  })
  it('보낼 때는 초이다', () => {
    expect(joinTtl(7, 'd')).toBe('604800s')
    expect(joinTtl(splitTtl('5m1s').value, 'm')).toBe('301s')
  })
})

describe('format', () => {
  it('서울 시각', () => {
    expect(dateTime('2026-12-07T15:30:00Z')).toBe('2026-12-08 00:30')
    expect(dateTime(null)).toBe('-')
  })
  it('바깥 주소로 돌려보내지 않는다', () => {
    expect(safeRedirect('/keys')).toBe('/keys')
    for (const bad of ['//evil.test', 'https://evil.test', '/login', undefined]) expect(safeRedirect(bad)).toBe('/')
  })
  it('크기와 이력의 주체', () => {
    expect(bytes(512)).toBe('512B')
    expect(bytes(42 * 1024 * 1024)).toBe('42MB')
    expect(actorText('admin:root', () => undefined)).toBe('root')
    expect(actorText('key:K1', (id) => (id === 'K1' ? 'writer' : undefined))).toBe('API: writer')
    expect(actorText('key:K2', () => undefined)).toBe('API: K2')
  })
  it('오류 문구', () => {
    expect(errorText(new ApiError('LOGIN_FAILED', 401))).toContain('맞지 않습니다')
    expect(errorText(new ApiError('X', 500, 'r1'))).toContain('r1')
  })
})
