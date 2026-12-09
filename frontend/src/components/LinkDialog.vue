<!-- 새 링크. 만들면 단축 URL 을 보여 준다. -->
<script setup lang="ts">
import { computed, ref } from 'vue'
import { api, type Group, type Link, type Site } from '../api'
import { errorCode, errorText } from '../api/client'
import { dateTime, hostOf, joinTtl, TTL_UNITS, ttlText, type TtlUnit } from '../lib/format'
import CopyButton from './CopyButton.vue'

const props = defineProps<{ sites: { site: Site; groups: Group[] }[]; siteId?: string; groupId?: string }>()
const emit = defineEmits<{ created: []; close: [] }>()

const choices = props.sites.flatMap(({ site, groups }) =>
  site.status_type === 'active'
    ? groups.filter((g) => g.status_type === 'active').map((g) => ({
        value: `${site.site_id}/${g.group_id}`, site, group: g,
        title: `${hostOf(site.base_url)} · ${g.group_name} (유효 기간 ${ttlText(g.link_ttl)})`,
      }))
    : [],
)
const preferred = choices.find((c) => c.site.site_id === props.siteId && (!props.groupId || c.group.group_id === props.groupId))
const choice = ref((preferred ?? choices[0])?.value)
const target = ref('')
const code = ref('')
const ttlValue = ref('')
const unit = ref<TtlUnit>('d')
const busy = ref(false)
const failed = ref<unknown>()
const made = ref<Link>()

const selected = computed(() => choices.find((c) => c.value === choice.value))
const targetError = computed(() => (['INVALID_TARGET_URL', 'TARGET_DOMAIN_NOT_ALLOWED'].includes(errorCode(failed.value) ?? '') ? errorText(failed.value) : ''))
const codeError = computed(() => {
  if (errorCode(failed.value) === 'CODE_ALREADY_USED') return '이미 쓰인 코드입니다'
  if (errorCode(failed.value) === 'INVALID_CODE') return '영문, 숫자, -, _ 로 2~128자. 예약어는 쓸 수 없습니다'
  return ''
})
const ttlError = computed(() =>
  errorCode(failed.value) === 'TTL_OUT_OF_RANGE'
    ? code.value.trim() ? '최소 5분 이상이어야 합니다' : '최소 5분이며 업무 그룹의 유효 기간보다 길 수 없습니다'
    : '',
)
const general = computed(() => failed.value && !targetError.value && !codeError.value && !ttlError.value)

async function create() {
  const s = selected.value
  if (busy.value || !s || !target.value.trim()) return
  busy.value = true
  failed.value = undefined
  try {
    made.value = await api.createLink({
      site_id: s.site.site_id, group_id: s.group.group_id, target_url: target.value.trim(),
      code: code.value.trim() || undefined,
      ttl: ttlValue.value ? joinTtl(Number(ttlValue.value), unit.value) : undefined,
    })
    emit('created')
  } catch (e) {
    failed.value = e
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <v-dialog model-value max-width="560" :persistent="!!made" @update:model-value="emit('close')">
    <v-card v-if="made" title="링크를 만들었습니다">
      <v-card-text>
        <div class="text-mono pa-3 border rounded" style="word-break: break-all; user-select: all">{{ made.short_url }}</div>
        <div class="text-body-small text-medium-emphasis mt-2">
          {{ made.expires_at ? `만료 ${dateTime(made.expires_at)}` : '만료 없음' }}
        </div>
      </v-card-text>
      <v-card-actions>
        <v-spacer />
        <v-btn @click="emit('close')">닫기</v-btn>
        <CopyButton :text="made.short_url" variant="flat" />
      </v-card-actions>
    </v-card>
    <v-card v-else title="새 링크">
      <v-form @submit.prevent="create">
        <v-card-text class="d-flex flex-column ga-2">
          <v-alert v-if="!choices.length" type="warning" variant="tonal">사용 중인 업무 그룹이 없습니다. 사이트 화면에서 먼저 만드세요.</v-alert>
          <v-alert v-if="general" type="error" variant="tonal">{{ errorText(failed) }}</v-alert>
          <v-select v-model="choice" :items="choices" label="업무 그룹" />
          <v-text-field v-model="target" label="목적지 URL" placeholder="https://" :error-messages="targetError" autofocus />
          <v-text-field v-model="code" label="코드 (선택)" placeholder="비우면 임의 코드" maxlength="128" :error-messages="codeError"
            hint="영문 대소문자, 숫자, -, _" persistent-hint />
          <div class="d-flex ga-2 mt-2">
            <v-text-field v-model="ttlValue" label="유효 기간 (선택)" type="number" min="1" :error-messages="ttlError"
              :hint="code.trim() ? '지정 코드는 비우면 만료 없음' : '비우면 업무 그룹의 값'" persistent-hint />
            <v-select v-model="unit" :items="TTL_UNITS" label="단위" style="max-width: 130px" />
          </div>
        </v-card-text>
        <v-card-actions>
          <v-spacer />
          <v-btn @click="emit('close')">취소</v-btn>
          <v-btn type="submit" color="primary" variant="flat" :loading="busy" :disabled="!selected || !target.trim()">만들기</v-btn>
        </v-card-actions>
      </v-form>
    </v-card>
  </v-dialog>
</template>
