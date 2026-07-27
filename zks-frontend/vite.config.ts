import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      // This tells React: "If I ask for /api, secretly send it to the Go backend!"
      '/api': 'http://localhost:8080'
    }
  }
})