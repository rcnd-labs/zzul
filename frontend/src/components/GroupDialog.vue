<!-- 업무 그룹 추가와 수정. group 이 없으면 추가이다. -->
<script setup lang="ts">
import { computed, ref } from 'vue'
import { api, type Group } from '../api'
import { errorCode, errorText } from '../api/client'
import { joinTtl, splitTtl, TTL_UNITS } from '../lib/format'

const props = defineProps<{ siteId: string; group?: Group }>()
const emit = defineEmits<{ saved: []; close: [] }>()

const ttl = splitTtl(props.group?.link_ttl ?? '168h0m0s')
const name = ref(props.group?.group_name ?? '')
const groupId = ref(props.group?.group_id ?? '')
const value = ref(String(ttl.value))
const unit = ref(ttl.unit)
const enabled = ref(props.group?.status_type !== 'disabled')
const busy = ref(false)
const failed = ref<unknown>()

const idError = computed(() => (errorCode(failed.value) === 'ALREADY_EXISTS' ? '이미 쓰는 group_id 입니다' : ''))
const ttlError = computed(() => (errorCode(failed.value) === 'TTL_OUT_OF_RANGE' ? '최소 5분, 최대 1년까지 설정할 수 있습니다' : ''))
const ready = computed(() => name.value.trim() && groupId.value.trim() && Number(value.value) > 0)

async function save() {
  if (busy.value || !ready.value) return
  busy.value = true
  failed.value = undefined
  const input = { group_name: name.value.trim(), link_ttl: joinTtl(Number(value.value), unit.value) }
  try {
    if (props.group) {
      await api.updateGroup(props.siteId, props.group.group_id, { ...input, status_type: enabled.value ? 'active' : 'disabled' })
    } else {
      await api.createGroup(props.siteId, { ...input, group_id: groupId.value.trim() })
    }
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
    <v-card :title="group ? '업무 그룹 수정' : '업무 그룹 추가'">
      <v-form @submit.prevent="save">
        <v-card-text class="d-flex flex-column ga-2">
          <v-alert v-if="failed && !idError && !ttlError" type="error" variant="tonal">{{ errorText(failed) }}</v-alert>
          <v-text-field v-model="name" label="이름" maxlength="100" autofocus />
          <v-text-field v-model="groupId" label="group_id" maxlength="64" :disabled="!!group" :error-messages="idError"
            hint="API 요청에 쓰는 값. 영문, 숫자, -, _ (만든 뒤에는 바꿀 수 없음)" persistent-hint />
          <div class="d-flex ga-2 mt-2">
            <v-text-field v-model="value" label="유효 기간" type="number" min="1" :error-messages="ttlError" />
            <v-select v-model="unit" :items="TTL_UNITS" label="단위" style="max-width: 130px" />
          </div>
          <v-switch v-if="group" v-model="enabled" color="primary" :label="enabled ? '사용' : '중지 (생성과 전달을 막음)'" hide-details />
        </v-card-text>
        <v-card-actions>
          <v-spacer />
          <v-btn @click="emit('close')">취소</v-btn>
          <v-btn type="submit" color="primary" variant="flat" :loading="busy" :disabled="!ready">저장</v-btn>
        </v-card-actions>
      </v-form>
    </v-card>
  </v-dialog>
</template>
