<!-- 사이트 추가와 수정. site 가 없으면 추가이다. -->
<script setup lang="ts">
import { computed, ref } from 'vue'
import { api, type Site } from '../api'
import { errorCode, errorText } from '../api/client'
import ConfirmDialog from './ConfirmDialog.vue'

const props = defineProps<{ site?: Site; links: number }>()
const emit = defineEmits<{ saved: []; close: [] }>()

const name = ref(props.site?.site_name ?? '')
const baseUrl = ref(props.site?.base_url ?? '')
// 한 줄에 하나. 쉼표로 이어 붙여 넣어도 된다.
const domains = ref(props.site?.allowed_domains.join('\n') ?? '')
const enabled = ref(props.site?.status_type !== 'disabled')
const busy = ref(false)
const failed = ref<unknown>()
const confirming = ref(false)

const urlError = computed(() => (errorCode(failed.value) === 'ALREADY_EXISTS' ? '다른 사이트가 사용 중입니다' : ''))
const domainError = computed(() =>
  errorCode(failed.value) === 'BAD_REQUEST' && errorText(failed.value).includes('allowed_domains')
    ? 'example.com 처럼 도메인만 100개까지 적을 수 있습니다 (https://, 경로, * 제외)'
    : '',
)
const changed = computed(() => !!props.site && baseUrl.value.trim().replace(/\/+$/, '') !== props.site.base_url)

function submit() {
  if (busy.value || !name.value.trim() || !baseUrl.value.trim()) return
  if (changed.value && props.links > 0) confirming.value = true
  else void save()
}

async function save() {
  confirming.value = false
  busy.value = true
  failed.value = undefined
  const input = {
    site_name: name.value.trim(), base_url: baseUrl.value.trim(),
    allowed_domains: domains.value.split(/[\s,]+/).filter(Boolean),
  }
  try {
    if (props.site) await api.updateSite(props.site.site_id, { ...input, status_type: enabled.value ? 'active' : 'disabled' })
    else await api.createSite(input)
    emit('saved')
  } catch (e) {
    failed.value = e
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <v-dialog model-value max-width="500" @update:model-value="emit('close')">
    <v-card :title="site ? '사이트 수정' : '사이트 추가'">
      <v-form @submit.prevent="submit">
        <v-card-text class="d-flex flex-column ga-2">
          <v-alert v-if="failed && !urlError && !domainError" type="error" variant="tonal">{{ errorText(failed) }}</v-alert>
          <v-text-field v-model="name" label="이름" maxlength="100" autofocus />
          <v-text-field v-model="baseUrl" label="기준 주소" placeholder="https://s.example.com" :error-messages="urlError" />
          <v-textarea v-model="domains" variant="outlined" label="허용 목적지 도메인 (선택)" rows="3" auto-grow placeholder="example.com"
            :error-messages="domainError" hint="한 줄에 하나. 하위 도메인도 허용합니다. 비우면 제한하지 않습니다" persistent-hint />
          <v-switch v-if="site" v-model="enabled" color="primary" :label="enabled ? '사용' : '중지 (이 사이트의 모든 링크가 열리지 않음)'" hide-details />
        </v-card-text>
        <v-card-actions>
          <v-spacer />
          <v-btn @click="emit('close')">취소</v-btn>
          <v-btn type="submit" color="primary" variant="flat" :loading="busy" :disabled="!name.trim() || !baseUrl.trim()">저장</v-btn>
        </v-card-actions>
      </v-form>
    </v-card>
    <ConfirmDialog :open="confirming" title="기준 주소를 바꿀까요?" action="변경" @confirm="save" @cancel="confirming = false">
      <b>이미 배포한 링크가 열리지 않을 수 있습니다.</b>
      <div class="text-medium-emphasis mt-2">{{ site?.base_url }} → {{ baseUrl }} · 링크 {{ links.toLocaleString() }}건</div>
    </ConfirmDialog>
  </v-dialog>
</template>
