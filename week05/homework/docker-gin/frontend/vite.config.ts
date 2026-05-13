import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue' // 如果你选的 React，这里就是 react 的插件

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5173,
    // 配置跨域代理
    proxy: {
      // 拦截所有以 '/api' 开头的请求
      '/api': {
        target: 'http://localhost:8080', // 代理的目标地址（你的 Go 后端）
        changeOrigin: true, // 允许改变请求的 Origin 请求头，欺骗后端这就像是本地发出的
        // rewrite: (path) => path.replace(/^\/api/, '') // 注意：因为我们的 Go 路由本来就带有 /api，所以这里【不需要】重写路径
      }
    }
  }
})