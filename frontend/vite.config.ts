import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      // gRPC-Web: proxy scheduler service to backend (avoids CORS)
      '/scheduler.SchedulerService': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
})
