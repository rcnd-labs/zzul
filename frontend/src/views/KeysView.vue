<!-- S06 API 키. 키 원문은 발급 직후에만 화면(메모리)에 둔다. -->
<script setup lang="ts">
import { mdiPlus } from '@mdi/js'
import { computed, ref } from 'vue'
import { api, sitesWithGroups, type ApiKey } from '../api'
import { errorText } from '../api/client'
import ConfirmDialog from '../components/ConfirmDialog.vue'
import KeyDialog from '../components/KeyDialog.vue'
import StateBlock from '../components/StateBlock.vue'
import { date, dateTime, hostOf } from '../lib/format'
import { useLoad } from '../lib/load'

const list = useLoad(async () => {
  const [keys, sites] = await Promise.all([api.keys(), sitesWithGroups()])
  return { keys, sites }
})
void list.load()
const sites = computed(() => list.data.value?.sites ?? [])

function siteName(k: ApiKey) {
  const s = sites.value.find((v) => v.site.site_id === k.site_id)
  return k.site_id ? (s ? hostOf(s.site.base_url) : k.site_id) : '전체 사이트'
}
function groupName(k: ApiKey) {
  const s = sites.value.find((v) => v.site.site_id === k.site_id)
  return k.group_id ? (s?.groups.find((g) => g.group_id === k.group_id)?.group_name ?? k.group_id) : '전체'
}

const issuing = ref(false)
const token = ref('')
const copied = ref('')
const revoking = ref<ApiKey>()
const busy = ref(false)
const failed = ref('')

function issued(value: string) {
  issuing.value = false
  copied.value = ''
  token.value = value
  void list.load()
}

async function copy() {
  try {
    await navigator.clipboard.writeText(token.value)
    copied.value = '복사했습니다'
  } catch {
    copied.value = '복사하지 못했습니다. 직접 선택해 복사하세요'
  }
}

function openRevoke(k: ApiKey) {
  failed.value = ''
  revoking.value = k
}

async function revoke() {
  if (busy.value || !revoking.value) return
  busy.value = true
  failed.value = ''
  try {
    await api.revokeKey(revoking.value.key_id)
    revoking.value = undefined
    await list.load()
  } catch (e) {
    failed.value = errorText(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="d-flex align-center ga-2 mb-4">
    <h1 class="text-headline-small">API 키</h1>
    <v-spacer />
    <v-btn color="primary" :prepend-icon="mdiPlus" :disabled="!list.data.value" @click="issuing = true">키 발급</v-btn>
  </div>

  <StateBlock v-if="!list.data.value" :loading="list.loading.value" :error="list.error.value" @retry="list.load" />
  <StateBlock v-else-if="!list.data.value.keys.length" title="발급한 키가 없습니다" text="외부 시스템과 웹 서버에 쓸 키를 발급하세요.">
    <v-btn color="primary" class="mt-4" @click="issuing = true">키 발급</v-btn>
  </StateBlock>
  <v-card v-else>
    <v-table>
      <thead>
        <tr><th>이름</th><th>사이트</th><th>업무 그룹</th><th>권한</th><th>발급일</th><th>마지막 사용</th><th /></tr>
      </thead>
      <tbody>
        <tr v-for="k in list.data.value.keys" :key="k.key_id" :class="{ 'text-disabled': k.revoked_at }">
          <td class="font-weight-bold" style="word-break: break-all">{{ k.key_name }}</td>
          <td>{{ siteName(k) }}</td>
          <td>{{ groupName(k) }}</td>
          <td>{{ k.permission_type }}</td>
          <td class="text-no-wrap">{{ date(k.created_at) }}</td>
          <td class="text-no-wrap">{{ dateTime(k.last_used_at) }}</td>
          <td class="text-right">
            <v-chip v-if="k.revoked_at" size="small">폐기</v-chip>
            <v-btn v-else size="small" variant="outlined" color="error" @click="openRevoke(k)">폐기</v-btn>
          </td>
        </tr>
      </tbody>
    </v-table>
  </v-card>

  <KeyDialog v-if="issuing" :sites="sites" @issued="issued" @close="issuing = false" />

  <!-- 바깥을 눌러 닫으면 키를 잃으므로 "닫기"로만 닫는다 -->
  <v-dialog :model-value="!!token" max-width="520" persistent>
    <v-card title="키를 발급했습니다">
      <v-card-text>
        <v-alert type="warning" variant="tonal" class="mb-4">키 원문은 지금 한 번만 볼 수 있습니다.</v-alert>
        <div class="text-mono pa-3 border rounded" style="word-break: break-all; user-select: all">{{ token }}</div>
        <div role="status" class="text-body-small mt-2">{{ copied }}</div>
      </v-card-text>
      <v-card-actions>
        <v-spacer />
        <v-btn @click="token = ''">닫기</v-btn>
        <v-btn color="primary" variant="flat" @click="copy">복사</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>

  <ConfirmDialog :open="!!revoking" title="키를 폐기할까요?" action="폐기" :busy="busy" :error="failed" @confirm="revoke" @cancel="revoking = undefined">
    <b>{{ revoking?.key_name }}</b>
    <div class="text-medium-emphasis mt-1">이 키를 쓰는 시스템의 요청이 즉시 거부됩니다. 되돌릴 수 없습니다.</div>
  </ConfirmDialog>
</template>
