<!-- S02 대시보드. 자동으로 새로 고치지 않는다. -->
<script setup lang="ts">
import { computed } from 'vue'
import { api } from '../api'
import StateBlock from '../components/StateBlock.vue'
import { bytes, dateTime } from '../lib/format'
import { useLoad } from '../lib/load'

const status = useLoad(api.status)
void status.load()
const s = computed(() => status.data.value)

const lagMinutes = computed(() => {
  const at = s.value?.replica.last_sync_at
  return at ? Math.floor((Date.now() - Date.parse(at)) / 60000) : 0
})
const cards = computed(() =>
  s.value
    ? [
        ['요청 (1시간)', s.value.requests_1h.toLocaleString()],
        ['오류 (1시간)', s.value.errors_1h.toLocaleString()],
        ['복원 p95', s.value.resolve_p95_ms === null ? '-' : `${s.value.resolve_p95_ms < 10 ? s.value.resolve_p95_ms.toFixed(1) : Math.round(s.value.resolve_p95_ms)}ms`],
        ['DB 크기', bytes(s.value.db_size_bytes)],
      ]
    : [],
)
</script>

<template>
  <div class="d-flex align-center ga-2 mb-4">
    <h1 class="text-headline-small">대시보드</h1>
    <v-spacer />
    <v-btn variant="outlined" color="primary" :loading="status.loading.value" @click="status.load">새로 고침</v-btn>
  </div>

  <StateBlock v-if="!s" :loading="status.loading.value" :error="status.error.value" @retry="status.load" />
  <template v-else>
    <v-alert v-if="s.replica.lagging" type="error" variant="tonal" class="mb-4">
      백업 복제가 {{ lagMinutes ? `${lagMinutes}분째 ` : '' }}지연되고 있습니다. 서비스는 계속 동작합니다.
    </v-alert>
    <v-row>
      <v-col v-for="[label, value] in cards" :key="label" cols="3">
        <v-card class="pa-4">
          <div class="text-medium-emphasis">{{ label }}</div>
          <div class="text-headline-large">{{ value }}</div>
        </v-card>
      </v-col>
    </v-row>

    <v-card class="mt-4 pa-4">
      <h2 class="text-title-large">저장소</h2>
      <div class="text-body-small text-medium-emphasis mb-3">요청 수와 지연은 API 서버가 시작한 뒤의 값</div>
      <div style="display: grid; grid-template-columns: 140px 1fr; row-gap: 8px">
        <span class="text-medium-emphasis">마지막 복제</span>
        <span v-if="!s.replica.enabled">백업 설정 안 함</span>
        <span v-else>
          {{ dateTime(s.replica.last_sync_at) }}
          <v-chip size="small" class="ml-2" :color="s.replica.lagging ? 'warning' : 'success'">{{ s.replica.lagging ? '지연' : '정상' }}</v-chip>
        </span>
        <span class="text-medium-emphasis">서버 시작</span><span>{{ dateTime(s.started_at) }}</span>
        <span class="text-medium-emphasis">버전</span><span>{{ s.version }}</span>
      </div>
    </v-card>

    <v-card title="웹 서버" class="mt-4">
      <v-table v-if="s.web_servers.length">
        <thead>
          <tr><th>웹 서버</th><th>마지막 요청</th><th class="text-right">요청 (1시간)</th></tr>
        </thead>
        <tbody>
          <tr v-for="w in s.web_servers" :key="w.id">
            <td>{{ w.id }}</td>
            <td>{{ dateTime(w.last_request_at) }}</td>
            <td class="text-right">{{ w.requests_1h.toLocaleString() }}</td>
          </tr>
        </tbody>
      </v-table>
      <v-card-text v-else class="text-medium-emphasis">API 서버가 시작한 뒤 요청한 웹 서버가 없습니다</v-card-text>
    </v-card>
  </template>
</template>
