<script setup lang="ts">
import { ref } from 'vue'

const props = defineProps<{ text: string; variant?: 'flat' | 'outlined' }>()
const label = ref('복사')

async function copy() {
  try {
    await navigator.clipboard.writeText(props.text)
    label.value = '복사됨'
  } catch {
    label.value = '직접 선택해 복사하세요'
  }
}
</script>

<template>
  <v-btn color="primary" :variant="variant ?? 'outlined'" @click="copy">{{ label }}</v-btn>
</template>
