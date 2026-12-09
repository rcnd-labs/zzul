<!-- S03 링크 목록. 조건은 주소에 둔다. (상세에서 돌아와도 유지) -->
<script setup lang="ts">
import { mdiPlus } from '@mdi/js'
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, sitesWithGroups, type Link } from '../api'
import { errorText } from '../api/client'
import LinkDialog from '../components/LinkDialog.vue'
import StateBlock from '../components/StateBlock.vue'
import { dateTime, hostOf, LINK_STATUS, shortText } from '../lib/format'
import { useLoad } from '../lib/load'

const route = useRoute()
const router = useRouter()
const param = (name: string) => (typeof route.query[name] === 'string' ? (route.query[name] as string) : '')

const filter = computed(() => ({ site_id: param('site_id'), group_id: param('group_id'), status_type: param('status_type'), q: param('q') }))
const search = ref(filter.value.q)
function apply(change: Partial<typeof filter.value>) {
  const next = { ...filter.value, ...change }
  void router.replace({ query: Object.fromEntries(Object.entries(next).filter(([, v]) => v)) })
}

const sites = useLoad(sitesWithGroups)
void sites.load()

const more = ref(false)
const moreFailed = ref('')
const items = ref<Link[]>([])
const cursor = ref<string | null>(null)
const list = useLoad(async () => {
  const page = await api.links(filter.value)
  items.value = page.items
  cursor.value = page.next_cursor
  return true
})
function reload() {
  moreFailed.value = ''
  list.data.value = undefined
  void list.load()
  if (sites.error.value) void sites.load()
}
watch(() => JSON.stringify(filter.value), () => {
  search.value = filter.value.q
  if (route.path === '/links') reload()
}, { immediate: true })

async function loadMore() {
  if (more.value || !cursor.value) return
  more.value = true
  moreFailed.value = ''
  const asked = JSON.stringify(filter.value)
  try {
    const page = await api.links({ ...filter.value, cursor: cursor.value })
    if (asked !== JSON.stringify(filter.value)) return
    items.value = [...items.value, ...page.items]
    cursor.value = page.next_cursor
  } catch (e) {
    moreFailed.value = errorText(e)
  } finally {
    more.value = false
  }
}

const siteItems = computed(() => [
  { value: '', title: '전체' },
  ...(sites.data.value ?? []).map((s) => ({ value: s.site.site_id, title: hostOf(s.site.base_url) })),
])
const groupItems = computed(() => [
  { value: '', title: '전체' },
  ...(sites.data.value?.find((s) => s.site.site_id === filter.value.site_id)?.groups ?? []).map((g) => ({ value: g.group_id, title: g.group_name })),
])
const statusItems = [{ value: '', title: '전체' }, ...Object.entries(LINK_STATUS).map(([value, v]) => ({ value, title: v.text }))]
const groupName = (l: Link) =>
  sites.data.value?.find((s) => s.site.site_id === l.site_id)?.groups.find((g) => g.group_id === l.group_id)?.group_name ?? l.group_id
const filtered = computed(() => Object.values(filter.value).some(Boolean))
const creating = ref(false)
</script>

<template>
  <div class="d-flex align-center ga-2 mb-4">
    <h1 class="text-headline-small">링크</h1>
    <v-spacer />
    <v-btn variant="outlined" color="primary" @click="reload">새로 고침</v-btn>
    <v-btn color="primary" :prepend-icon="mdiPlus" :disabled="!sites.data.value" @click="creating = true">새 링크</v-btn>
  </div>

  <v-row density="compact">
    <v-col cols="3">
      <v-select :model-value="filter.site_id" :items="siteItems" label="사이트" @update:model-value="apply({ site_id: $event, group_id: '' })" />
    </v-col>
    <v-col cols="2">
      <v-select :model-value="filter.group_id" :items="groupItems" label="업무 그룹" :disabled="!filter.site_id" @update:model-value="apply({ group_id: $event })" />
    </v-col>
    <v-col cols="2">
      <v-select :model-value="filter.status_type" :items="statusItems" label="상태" @update:model-value="apply({ status_type: $event })" />
    </v-col>
    <v-col cols="5">
      <v-form @submit.prevent="apply({ q: search.trim() })">
        <v-text-field v-model="search" label="검색" placeholder="코드 앞부분 · 목적지 URL (Enter)" maxlength="200" clearable @click:clear="apply({ q: '' })" />
      </v-form>
    </v-col>
  </v-row>

  <StateBlock v-if="!list.data.value" :loading="list.loading.value" :error="list.error.value" @retry="reload" />
  <StateBlock v-else-if="!items.length" :title="filtered ? '조건에 맞는 링크가 없습니다' : '링크가 없습니다'" :text="filtered ? '' : '새 링크를 만들거나 API 로 생성하세요.'">
    <v-btn v-if="!filtered && sites.data.value" color="primary" class="mt-4" @click="creating = true">새 링크</v-btn>
  </StateBlock>
  <template v-else>
    <v-card>
      <v-table>
        <thead>
          <tr><th>코드</th><th>유형</th><th>업무 그룹</th><th>목적지</th><th>상태</th><th>만료</th><th class="text-right">클릭</th></tr>
        </thead>
        <tbody>
          <tr v-for="l in items" :key="l.link_id">
            <td class="text-truncate" style="max-width: 200px">
              <RouterLink :to="`/links/${l.link_id}`" class="text-primary text-mono font-weight-bold">{{ l.code }}</RouterLink>
            </td>
            <td class="text-no-wrap">{{ l.code_type === 'alias' ? '지정' : '임의' }}</td>
            <td class="text-no-wrap">{{ groupName(l) }}</td>
            <td class="text-truncate" style="max-width: 300px">
              <span v-if="l.purged_at" class="text-medium-emphasis">삭제됨</span>
              <template v-else>{{ shortText(l.target_url) }}</template>
            </td>
            <td><v-chip size="small" :color="LINK_STATUS[l.status_type].color">{{ LINK_STATUS[l.status_type].text }}</v-chip></td>
            <td class="text-no-wrap">{{ l.expires_at ? dateTime(l.expires_at) : '없음' }}</td>
            <td class="text-right">{{ l.clicks.toLocaleString() }}</td>
          </tr>
        </tbody>
      </v-table>
    </v-card>
    <div class="text-center mt-4">
      <v-btn v-if="cursor" variant="outlined" color="primary" :loading="more" @click="loadMore">더 보기</v-btn>
      <div v-if="moreFailed" role="alert" class="text-error mt-2">{{ moreFailed }}</div>
    </div>
  </template>

  <LinkDialog v-if="creating && sites.data.value" :sites="sites.data.value" :site-id="filter.site_id" :group-id="filter.group_id"
    @created="reload" @close="creating = false" />
</template>
