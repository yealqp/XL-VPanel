import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  server: {
    port: 3000,
    cors: true,
    proxy: {
      '/api': {
        target: 'https://',
        changeOrigin: true,
        secure: false
      }
    }
  }
})