<script setup lang="ts">
import { useRoute } from 'vue-router'
import AppHeader from './components/AppHeader.vue'

const route = useRoute()
</script>

<template>
  <v-app>
    <AppHeader v-if="route.path !== '/login'" />
    <v-main>
      <v-container style="max-width: 1120px">
        <RouterView />
      </v-container>
    </v-main>
  </v-app>
</template>
