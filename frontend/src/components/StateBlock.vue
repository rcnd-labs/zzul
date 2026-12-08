<!-- 불러오는 중, 조회 실패, 빈 목록의 표시 -->
<script setup lang="ts">
import { errorText } from '../api/client'

defineProps<{ loading?: boolean; error?: unknown; title?: string; text?: string }>()
defineEmits<{ retry: [] }>()
</script>

<template>
  <v-card v-if="loading" aria-busy="true">
    <v-skeleton-loader type="heading, table-row@3" />
  </v-card>
  <v-card v-else>
    <div class="d-flex flex-column align-center text-center pa-10">
      <h2 class="text-title-large" :role="error ? 'alert' : undefined">{{ error ? '불러오지 못했습니다' : title }}</h2>
      <div class="text-medium-emphasis mt-1">{{ error ? errorText(error) : text }}</div>
      <v-btn v-if="error" color="primary" class="mt-4" @click="$emit('retry')">다시 시도</v-btn>
      <slot />
    </div>
  </v-card>
</template>
