<!-- S05 사이트와 업무 그룹 -->
<script setup lang="ts">
import { mdiPlus } from '@mdi/js'
import { ref } from 'vue'
import { sitesWithGroups, type Group, type Site } from '../api'
import GroupDialog from '../components/GroupDialog.vue'
import SiteDialog from '../components/SiteDialog.vue'
import StateBlock from '../components/StateBlock.vue'
import { ttlText } from '../lib/format'
import { useLoad } from '../lib/load'

const list = useLoad(() => sitesWithGroups(true))
void list.load()

const editingSite = ref<{ site?: Site; links: number }>()
const editingGroup = ref<{ siteId: string; group?: Group }>()
const links = (groups: Group[]) => groups.reduce((n, g) => n + (g.link_count ?? 0), 0)

function saved() {
  editingSite.value = undefined
  editingGroup.value = undefined
  void list.load()
}
</script>

<template>
  <div class="d-flex align-center ga-2 mb-4">
    <h1 class="text-headline-small">사이트 · 업무 그룹</h1>
    <v-spacer />
    <v-btn color="primary" :prepend-icon="mdiPlus" @click="editingSite = { links: 0 }">사이트 추가</v-btn>
  </div>

  <StateBlock v-if="!list.data.value" :loading="list.loading.value" :error="list.error.value" @retry="list.load" />
  <StateBlock v-else-if="!list.data.value.length" title="사이트를 먼저 등록하세요" text="사이트와 업무 그룹이 있어야 링크를 만들 수 있습니다.">
    <v-btn color="primary" class="mt-4" @click="editingSite = { links: 0 }">사이트 추가</v-btn>
  </StateBlock>
  <template v-else>
    <v-card v-for="{ site, groups } in list.data.value" :key="site.site_id" class="mb-4">
      <div class="d-flex flex-wrap align-center ga-2 pa-4">
        <h2 class="text-title-large">{{ site.site_name }}</h2>
        <v-chip v-if="site.status_type === 'disabled'" size="small">중지</v-chip>
        <span class="text-body-small text-medium-emphasis">{{ site.base_url }}</span>
        <span v-if="site.allowed_domains.length" class="text-body-small text-medium-emphasis">
          · 허용 도메인 {{ site.allowed_domains.slice(0, 3).join(', ') }}<template v-if="site.allowed_domains.length > 3"> 외 {{ site.allowed_domains.length - 3 }}개</template>
        </span>
        <v-spacer />
        <v-btn size="small" variant="outlined" color="primary" @click="editingSite = { site, links: links(groups) }">수정</v-btn>
        <v-btn size="small" variant="outlined" color="primary" @click="editingGroup = { siteId: site.site_id }">+ 업무 그룹</v-btn>
      </div>
      <v-table v-if="groups.length">
        <thead>
          <tr><th>업무 그룹</th><th>group_id</th><th>유효 기간</th><th class="text-right">링크</th><th>상태</th><th /></tr>
        </thead>
        <tbody>
          <tr v-for="g in groups" :key="g.group_id">
            <td class="font-weight-bold">{{ g.group_name }}</td>
            <td class="text-mono">{{ g.group_id }}</td>
            <td>{{ ttlText(g.link_ttl) }}</td>
            <td class="text-right">{{ (g.link_count ?? 0).toLocaleString() }}</td>
            <td><v-chip size="small" :color="g.status_type === 'active' ? 'success' : undefined">{{ g.status_type === 'active' ? '사용' : '중지' }}</v-chip></td>
            <td class="text-right">
              <v-btn size="small" variant="outlined" color="primary" @click="editingGroup = { siteId: site.site_id, group: g }">수정</v-btn>
            </td>
          </tr>
        </tbody>
      </v-table>
      <div v-else class="px-4 pb-4 text-medium-emphasis">업무 그룹이 없습니다</div>
    </v-card>
  </template>

  <SiteDialog v-if="editingSite" :site="editingSite.site" :links="editingSite.links" @saved="saved" @close="editingSite = undefined" />
  <GroupDialog v-if="editingGroup" :site-id="editingGroup.siteId" :group="editingGroup.group" @saved="saved" @close="editingGroup = undefined" />
</template>
