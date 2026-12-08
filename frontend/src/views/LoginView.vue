<script setup lang="ts">
import { mdiLinkVariant } from '@mdi/js'
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { errorText } from '../api/client'
import { safeRedirect } from '../lib/format'

const route = useRoute()
const router = useRouter()
const account = ref('')
const password = ref('')
const busy = ref(false)
const failed = ref('')

async function login() {
  if (busy.value || !account.value || !password.value) return
  busy.value = true
  failed.value = ''
  try {
    await api.login(account.value, password.value)
    await router.replace(safeRedirect(route.query.redirect))
  } catch (e) {
    failed.value = errorText(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <v-card class="mx-auto mt-12 pa-7" max-width="380">
    <h1 class="d-flex align-center justify-center ga-2 text-headline-small font-weight-bold text-primary mb-6">
      <v-icon :icon="mdiLinkVariant" />zzul
    </h1>
    <v-form @submit.prevent="login">
      <v-text-field v-model="account" label="계정" autocomplete="username" autofocus />
      <v-text-field v-model="password" label="비밀번호" type="password" autocomplete="current-password" />
      <div v-if="failed" role="alert" class="text-error text-body-medium mb-3">{{ failed }}</div>
      <v-btn type="submit" color="primary" size="large" block :loading="busy">로그인</v-btn>
    </v-form>
  </v-card>
</template>
