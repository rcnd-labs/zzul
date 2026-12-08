import { request } from './client'

export type Status = 'active' | 'disabled'
export type Permission = 'write' | 'resolve'
export interface Site { site_id: string; name: string; base_url: string; status: Status }
export interface Group {
  site_id: string; group_id: string; name: string; link_ttl: string; status: Status; link_count?: number
}
export interface ApiKey {
  key_id: string; name: string; permission: Permission; site_id: string; group_id: string
  created_at: string; revoked_at: string | null; last_used_at: string | null
}
type Items<T> = { items: T[] }

const id = encodeURIComponent

export const api = {
  login: (account: string, password: string) => request<void>('POST', '/login', { id: account, password }),
  logout: () => request<void>('POST', '/logout'),
  sites: async () => (await request<Items<Site>>('GET', '/sites')).items,
  createSite: (input: { name: string; base_url: string }) => request<Site>('POST', '/sites', input),
  updateSite: (siteId: string, input: { name: string; base_url: string; status: Status }) =>
    request<Site>('PATCH', `/sites/${id(siteId)}`, input),
  groups: async (siteId: string) => (await request<Items<Group>>('GET', `/sites/${id(siteId)}/groups`)).items,
  createGroup: (siteId: string, input: { group_id: string; name: string; link_ttl: string }) =>
    request<Group>('POST', `/sites/${id(siteId)}/groups`, input),
  updateGroup: (siteId: string, groupId: string, input: { name: string; link_ttl: string; status: Status }) =>
    request<Group>('PATCH', `/sites/${id(siteId)}/groups/${id(groupId)}`, input),
  keys: async () => (await request<Items<ApiKey>>('GET', '/keys')).items,
  createKey: (input: { name: string; permission: Permission; site_id: string; group_id: string }) =>
    request<ApiKey & { api_key: string }>('POST', '/keys', input),
  revokeKey: (keyId: string) => request<void>('DELETE', `/keys/${id(keyId)}`),
}

/** 모든 사이트와 그 업무 그룹. 사이트 수가 적으므로 한 번에 읽는다. */
export async function sitesWithGroups() {
  const sites = await api.sites()
  return Promise.all(sites.map(async (site) => ({ site, groups: await api.groups(site.site_id) })))
}
