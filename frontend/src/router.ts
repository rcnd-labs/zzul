import { createRouter, createWebHistory } from 'vue-router'
import DashboardView from './views/DashboardView.vue'
import KeysView from './views/KeysView.vue'
import LinkDetailView from './views/LinkDetailView.vue'
import LinkListView from './views/LinkListView.vue'
import LoginView from './views/LoginView.vue'
import SitesView from './views/SitesView.vue'

export const router = createRouter({
  history: createWebHistory('/admin/'),
  routes: [
    { path: '/login', component: LoginView },
    { path: '/', component: DashboardView },
    // 상세에서도 "링크" 메뉴가 선택되도록 묶는다.
    { path: '/links', children: [
      { path: '', component: LinkListView },
      { path: ':linkId', component: LinkDetailView, props: true },
    ] },
    { path: '/sites', component: SitesView },
    { path: '/keys', component: KeysView },
    { path: '/:rest(.*)*', redirect: '/' },
  ],
})
