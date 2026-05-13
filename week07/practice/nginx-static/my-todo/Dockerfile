
# 第一阶段：构建阶段 (命名为 builder)
FROM node:20-alpine AS builder
# 设置工作目录
WORKDIR /app

# 优先拷贝 package.json，利用 Docker 缓存机制加速 npm install
COPY package*.json ./
RUN npm install

# 拷贝所有源代码并执行打包，在 /app 目录下生成一个包含静态资源的 dist 文件夹
COPY . .
RUN npm run build 
#=============================
# 第二阶段：运行阶段 (Nginx 托管静态资源)
FROM nginx:alpine

# 跨阶段资源拷贝：从上面名为 'builder' 的阶段中，把编译好的 dist 文件夹内容，拷贝到 Nginx 的默认静态资源目录
COPY --from=builder /app/dist /usr/share/nginx/html

# 把我们第二步写好的自定义 Nginx 配置文件，替换掉 Nginx 默认的配置
COPY nginx.conf /etc/nginx/conf.d/default.conf

# 暴露 80 端口
EXPOSE 80

# 启动 Nginx，并保持前台运行
CMD ["nginx", "-g", "daemon off;"]