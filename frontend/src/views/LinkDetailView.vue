<!-- S04 링크 상세 -->
<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, sitesWithGroups, type LinkDetail } from '../api'
import { errorText } from '../api/client'
import ConfirmDialog from '../components/ConfirmDialog.vue'
import CopyButton from '../components/CopyButton.vue'
import StateBlock from '../components/StateBlock.vue'
import { actorText, dateTime, LINK_STATUS, shortText } from '../lib/format'
import { useLoad } from '../lib/load'

const props = defineProps<{ linkId: string }>()
const router = useRouter()

// 목록에서 들어왔으면 이전 화면(필터와 위치 유지)으로, 직접 열었으면 목록으로 간다.
// vue-router 는 이전 위치를 브라우저 history.state 의 back 에 둔다.
function goBack() {
  if (window.history.state?.back) router.back()
  else router.push('/links')
}

const link = ref<LinkDetail>()
const target = ref('')
function show(l: LinkDetail) {
  link.value = l
  target.value = l.target_url
}
const page = useLoad(async () => {
  const [l, sites, keys] = await Promise.all([api.link(props.linkId), sitesWithGroups(), api.keys()])
  show(l)
  return { sites, keys }
})
void page.load()

const owner = computed(() => page.data.value?.sites.find((s) => s.site.site_id === link.value?.site_id))
const group = computed(() => owner.value?.groups.find((g) => g.group_id === link.value?.group_id))
const blocked = computed(() => owner.value?.site.status_type === 'disabled' || group.value?.status_type === 'disabled')
const keyName = (keyId: string) => page.data.value?.keys.find((k) => k.key_id === keyId)?.key_name
const ACTIONS = { target: '목적지 변경', disable: '중지', enable: '재개' }

const asking = ref<'target' | 'disable'>()
const busy = ref(false)
const failed = ref('')

function ask(what: 'target' | 'disable') {
  failed.value = ''
  asking.value = what
}

async function change(fn: () => Promise<LinkDetail>) {
  if (busy.value) return
  busy.value = true
  failed.value = ''
  try {
    show(await fn())
    asking.value = undefined
  } catch (e) {
    failed.value = errorText(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <RouterLink to="/links" class="text-primary text-decoration-none" @click.prevent="goBack">‹ 링크</RouterLink>

  <StateBlock v-if="!page.data.value || !link" class="mt-4" :loading="page.loading.value" :error="page.error.value" @retry="page.load" />
  <template v-else>
    <div class="d-flex flex-wrap align-center ga-3 mt-3">
      <h1 class="text-title-large text-mono" style="word-break: break-all">{{ shortText(link.short_url) }}</h1>
      <v-chip size="small" :color="LINK_STATUS[link.status_type].color">{{ LINK_STATUS[link.status_type].text }}</v-chip>
      <CopyButton :text="link.short_url" />
      <v-spacer />
      <v-btn v-if="link.status_type === 'active' && !link.purged_at" variant="outlined" color="error" @click="ask('disable')">중지</v-btn>
      <v-btn v-if="link.status_type === 'disabled' && !link.purged_at" color="primary" :loading="busy" @click="change(() => api.setEnabled(linkId, true))">재개</v-btn>
    </div>
    <div class="text-medium-emphasis my-3">
      {{ link.code_type === 'alias' ? '지정' : '임의' }} 코드 · {{ group?.group_name ?? link.group_id }} · 만료
      {{ link.expires_at ? dateTime(link.expires_at) : '없음' }} · 생성 {{ dateTime(link.created_at) }} · 클릭 {{ link.clicks.toLocaleString() }}<template v-if="link.last_clicked_at"> (마지막 {{ dateTime(link.last_clicked_at) }})</template>
    </div>
    <v-alert v-if="blocked" type="warning" variant="tonal" class="mb-4">사이트 또는 업무 그룹이 중지되어 이 주소는 열리지 않습니다.</v-alert>
    <v-alert v-if="failed && !asking" type="error" variant="tonal" class="mb-4">{{ failed }}</v-alert>

    <v-alert v-if="link.purged_at" type="info" variant="tonal">
      보관 기간이 지나 목적지와 이력을 삭제했습니다 ({{ dateTime(link.purged_at) }})
    </v-alert>
    <v-card v-if="!link.purged_at" title="목적지" class="mb-4">
      <v-card-text>
        <v-form v-if="link.code_type === 'alias'" class="d-flex ga-2 align-start" @submit.prevent="target.trim() !== link.target_url && ask('target')">
          <v-text-field v-model="target" aria-label="목적지 URL" hide-details />
          <v-btn type="submit" color="primary" size="large" :disabled="!target.trim() || target.trim() === link.target_url">변경</v-btn>
        </v-form>
        <template v-else>
          <div class="pa-3 border rounded bg-background" style="word-break: break-all">{{ link.target_url }}</div>
          <div class="text-body-small text-medium-emphasis mt-2">임의 코드는 목적지를 바꿀 수 없습니다</div>
        </template>
      </v-card-text>
    </v-card>

    <v-card v-if="!link.purged_at" title="변경 이력">
      <v-table v-if="link.history.length">
        <thead>
          <tr><th>시각</th><th>구분</th><th>이전 목적지</th><th>새 목적지</th><th>주체</th></tr>
        </thead>
        <tbody>
          <tr v-for="(h, i) in link.history" :key="i">
            <td class="text-no-wrap">{{ dateTime(h.changed_at) }}</td>
            <td class="text-no-wrap">{{ ACTIONS[h.action_type] }}</td>
            <td style="word-break: break-all">{{ h.action_type === 'target' ? shortText(h.old_value) : '' }}</td>
            <td style="word-break: break-all">{{ h.action_type === 'target' ? shortText(h.new_value) : '' }}</td>
            <td class="text-no-wrap">{{ actorText(h.actor, keyName) }}</td>
          </tr>
        </tbody>
      </v-table>
      <v-card-text v-else class="text-medium-emphasis">변경 이력이 없습니다</v-card-text>
    </v-card>

    <ConfirmDialog :open="asking === 'target'" title="목적지를 변경할까요?" action="변경" :busy="busy" :error="failed"
      @confirm="change(() => api.updateTarget(linkId, target.trim()))" @cancel="asking = undefined">
      <div style="word-break: break-all">이전 : {{ link.target_url }}</div>
      <div class="mt-1" style="word-break: break-all">새 값 : <b>{{ target }}</b></div>
      <div class="text-medium-emphasis mt-2">이미 배포한 링크가 새 목적지로 연결됩니다.</div>
    </ConfirmDialog>
    <ConfirmDialog :open="asking === 'disable'" title="전달을 중지할까요?" action="중지" :busy="busy" :error="failed"
      @confirm="change(() => api.setEnabled(linkId, false))" @cancel="asking = undefined">
      <b class="text-mono">{{ shortText(link.short_url) }}</b>
      <div class="text-medium-emphasis mt-1">이 주소를 연 사용자에게 "사용이 중지된 주소입니다"가 보입니다. 다시 재개할 수 있습니다.</div>
    </ConfirmDialog>
  </template>
</template>
