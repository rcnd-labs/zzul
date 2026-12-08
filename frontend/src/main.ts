import { createApp } from 'vue'
import App from './App.vue'
import { setUnauthorizedHandler } from './api/client'
import { vuetify } from './plugins/vuetify'
import { router } from './router'

// 세션이 없거나 끝나면 로그인 화면으로 보내고, 로그인하면 보던 주소로 돌아온다.
setUnauthorizedHandler(() => {
  const current = router.currentRoute.value
  if (current.path !== '/login') void router.push({ path: '/login', query: { redirect: current.fullPath } })
})

createApp(App).use(vuetify).use(router).mount('#app')
