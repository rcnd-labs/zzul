<script setup lang="ts">
import { mdiLinkVariant } from '@mdi/js'
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api'
import { errorText } from '../api/client'

const router = useRouter()
const failed = ref('')

async function logout() {
  try {
    await api.logout()
    await router.push('/login')
  } catch (e) {
    failed.value = errorText(e)
  }
}
</script>

<template>
  <v-app-bar color="header">
    <!-- CI 영역. 메뉴가 아니므로 선택 상태를 표시하지 않는다. -->
    <RouterLink to="/" class="d-flex align-center text-title-large font-weight-bold text-decoration-none mx-4" style="color: inherit">
      <v-icon :icon="mdiLinkVariant" class="mr-2" />zzul
    </RouterLink>
    <!-- 대시보드에서는 어느 메뉴도 선택하지 않는다. -->
    <v-tabs :mandatory="false" slider-color="header-line" height="64" class="ml-2">
      <v-tab to="/links">링크</v-tab>
      <v-tab to="/sites">사이트</v-tab>
      <v-tab to="/keys">API 키</v-tab>
    </v-tabs>
    <v-spacer />
    <v-btn @click="logout">로그아웃</v-btn>
  </v-app-bar>
  <v-snackbar :model-value="!!failed" @update:model-value="failed = ''">{{ failed }}</v-snackbar>
</template>
