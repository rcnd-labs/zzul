<!-- 되돌리기 어려운 동작의 확인 -->
<script setup lang="ts">
defineProps<{ open: boolean; title: string; action: string; busy?: boolean; error?: string }>()
defineEmits<{ confirm: []; cancel: [] }>()
</script>

<template>
  <v-dialog :model-value="open" max-width="460" @update:model-value="$emit('cancel')">
    <v-card :title="title">
      <v-card-text>
        <v-alert v-if="error" type="error" variant="tonal" class="mb-3">{{ error }}</v-alert>
        <slot />
      </v-card-text>
      <v-card-actions>
        <v-spacer />
        <v-btn @click="$emit('cancel')">취소</v-btn>
        <v-btn color="error" variant="flat" :loading="busy" @click="$emit('confirm')">{{ action }}</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>
