import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'
import vuetify from 'vite-plugin-vuetify'

export default defineConfig({
  base: '/admin/',
  plugins: [vue(), vuetify({ autoImport: true })],
  publicDir: false,
  build: { outDir: 'dist', emptyOutDir: false }, // .gitkeep 을 남긴다
  // 개발 서버. Host 를 바꾸지 않아야 API 서버의 출처 확인을 통과한다.
  server: { proxy: { '/admin/api': 'http://127.0.0.1:8080' } },
  test: { server: { deps: { inline: ['vuetify'] } } },
})
