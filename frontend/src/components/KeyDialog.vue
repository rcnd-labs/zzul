<!-- API 키 발급. 원문은 부모에게 넘겨 한 번만 보인다. -->
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { api, type Group, type Permission, type Site } from '../api'
import { errorText } from '../api/client'
import { hostOf } from '../lib/format'

const props = defineProps<{ sites: { site: Site; groups: Group[] }[] }>()
const emit = defineEmits<{ issued: [token: string]; close: [] }>()

const name = ref('')
const permission = ref<Permission>('write')
const siteId = ref(props.sites[0]?.site.site_id ?? '')
const groupId = ref('')
const busy = ref(false)
const failed = ref<unknown>()

const permissions = [
  { value: 'write', title: 'write (생성 · 변경 · 복원)' },
  { value: 'resolve', title: 'resolve (복원만, 웹 서버용)' },
]
const siteItems = computed(() => [
  ...(permission.value === 'resolve' ? [{ value: '', title: '전체 사이트' }] : []),
  ...props.sites.map((s) => ({ value: s.site.site_id, title: hostOf(s.site.base_url) })),
])
const groupItems = computed(() => [
  { value: '', title: '전체' },
  ...(props.sites.find((s) => s.site.site_id === siteId.value)?.groups ?? []).map((g) => ({ value: g.group_id, title: g.group_name })),
])
watch([permission, siteId], () => {
  groupId.value = ''
  if (permission.value === 'write' && !siteId.value) siteId.value = props.sites[0]?.site.site_id ?? ''
})
const ready = computed(() => name.value.trim() && (permission.value === 'resolve' || siteId.value))

async function issue() {
  if (busy.value || !ready.value) return
  busy.value = true
  failed.value = undefined
  try {
    const k = await api.createKey({
      key_name: name.value.trim(), permission_type: permission.value, site_id: siteId.value, group_id: groupId.value,
    })
    emit('issued', k.api_key)
  } catch (e) {
    failed.value = e
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <v-dialog model-value max-width="500" @update:model-value="emit('close')">
    <v-card title="키 발급">
      <v-form @submit.prevent="issue">
        <v-card-text class="d-flex flex-column ga-2">
          <v-alert v-if="failed" type="error" variant="tonal">{{ errorText(failed) }}</v-alert>
          <v-text-field v-model="name" label="이름" maxlength="100" autofocus />
          <v-select v-model="permission" :items="permissions" label="권한" />
          <v-select v-model="siteId" :items="siteItems" label="사이트" />
          <v-select v-if="permission === 'write'" v-model="groupId" :items="groupItems" label="업무 그룹"
            hint="전체를 고르면 사이트의 모든 업무 그룹" persistent-hint />
        </v-card-text>
        <v-card-actions>
          <v-spacer />
          <v-btn @click="emit('close')">취소</v-btn>
          <v-btn type="submit" color="primary" variant="flat" :loading="busy" :disabled="!ready">발급</v-btn>
        </v-card-actions>
      </v-form>
    </v-card>
  </v-dialog>
</template>
