import { createRouter, createWebHistory } from 'vue-router'
import KeysView from './views/KeysView.vue'
import LoginView from './views/LoginView.vue'
import SitesView from './views/SitesView.vue'

export const router = createRouter({
  history: createWebHistory('/admin/'),
  routes: [
    { path: '/login', component: LoginView },
    { path: '/', redirect: '/sites' }, // 대시보드(S02)를 만들기 전의 첫 화면
    { path: '/sites', component: SitesView },
    { path: '/keys', component: KeysView },
    { path: '/:rest(.*)*', redirect: '/' },
  ],
})
