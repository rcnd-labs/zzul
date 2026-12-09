import { request } from './client'

export type Status = 'active' | 'disabled'
export type Permission = 'write' | 'resolve'
export interface Site { site_id: string; site_name: string; base_url: string; allowed_domains: string[]; status_type: Status }
export interface Group {
  site_id: string; group_id: string; group_name: string; link_ttl: string; status_type: Status; link_count?: number
}
export interface ApiKey {
  key_id: string; key_name: string; permission_type: Permission; site_id: string; group_id: string
  created_at: string; revoked_at: string | null; last_used_at: string | null
}
export type LinkStatus = Status | 'expired'
export interface Link {
  link_id: string; site_id: string; group_id: string; code: string; short_url: string
  code_type: 'random' | 'alias'; status_type: LinkStatus; target_url: string; created_at: string; expires_at: string | null
  clicks: number; last_clicked_at: string | null; purged_at: string | null
}
export interface History {
  action_type: 'target' | 'disable' | 'enable'; old_value: string; new_value: string; actor: string; changed_at: string
}
export type LinkDetail = Link & { history: History[] }
export interface LinkQuery { site_id?: string; group_id?: string; status_type?: string; q?: string; cursor?: string }
export interface ServerStatus {
  version: string; started_at: string; requests_1h: number; errors_1h: number; resolve_p95_ms: number | null
  db_size_bytes: number
  replica: { enabled: boolean; last_sync_at: string | null; lagging: boolean }
  web_servers: { id: string; last_request_at: string; requests_1h: number }[]
}
type Items<T> = { items: T[] }

const id = encodeURIComponent

export const api = {
  login: (account: string, password: string) => request<void>('POST', '/login', { id: account, password }),
  logout: () => request<void>('POST', '/logout'),
  sites: async () => (await request<Items<Site>>('GET', '/sites')).items,
  createSite: (input: { site_name: string; base_url: string; allowed_domains: string[] }) => request<Site>('POST', '/sites', input),
  updateSite: (siteId: string, input: { site_name: string; base_url: string; allowed_domains: string[]; status_type: Status }) =>
    request<Site>('PATCH', `/sites/${id(siteId)}`, input),
  groups: async (siteId: string, counts = false) =>
    (await request<Items<Group>>('GET', `/sites/${id(siteId)}/groups${counts ? '?counts=true' : ''}`)).items,
  links: (query: LinkQuery) => {
    const q = new URLSearchParams(Object.entries(query).filter(([, v]) => v) as [string, string][])
    return request<{ items: Link[]; next_cursor: string | null }>('GET', `/links?${q}`)
  },
  link: (linkId: string) => request<LinkDetail>('GET', `/links/${id(linkId)}`),
  createLink: (input: { site_id: string; group_id: string; target_url: string; code?: string; ttl?: string }) =>
    request<Link>('POST', '/links', input),
  updateTarget: (linkId: string, target_url: string) => request<LinkDetail>('PUT', `/links/${id(linkId)}/target`, { target_url }),
  setEnabled: (linkId: string, enabled: boolean) =>
    request<LinkDetail>('POST', `/links/${id(linkId)}/${enabled ? 'enable' : 'disable'}`),
  status: () => request<ServerStatus>('GET', '/status'),
  createGroup: (siteId: string, input: { group_id: string; group_name: string; link_ttl: string }) =>
    request<Group>('POST', `/sites/${id(siteId)}/groups`, input),
  updateGroup: (siteId: string, groupId: string, input: { group_name: string; link_ttl: string; status_type: Status }) =>
    request<Group>('PATCH', `/sites/${id(siteId)}/groups/${id(groupId)}`, input),
  keys: async () => (await request<Items<ApiKey>>('GET', '/keys')).items,
  createKey: (input: { key_name: string; permission_type: Permission; site_id: string; group_id: string }) =>
    request<ApiKey & { api_key: string }>('POST', '/keys', input),
  revokeKey: (keyId: string) => request<void>('DELETE', `/keys/${id(keyId)}`),
}

/** 모든 사이트와 그 업무 그룹. 사이트 수가 적으므로 한 번에 읽는다. */
export async function sitesWithGroups(counts = false) {
  const sites = await api.sites()
  return Promise.all(sites.map(async (site) => ({ site, groups: await api.groups(site.site_id, counts) })))
}
