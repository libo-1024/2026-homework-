import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react-swc'
import tailwindcss from '@tailwindcss/vite' 

export default defineConfig({
  plugins: [
    react(),
    tailwindcss(), // 激活插件
    
  ],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:3000',
        changeOrigin: true,
        // 如果后端接口确实没写 /api，记得取消下面这行的注释
        // rewrite: (path) => path.replace(/^\/api/, '') 
      }
    }
  }
})
