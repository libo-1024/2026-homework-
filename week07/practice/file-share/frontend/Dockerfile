FROM nginx:alpine

# 复制网页文件
COPY index.html /usr/share/nginx/html/index.html

# ====== 新增：把我们的反向代理规则覆盖进去 ======
COPY nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]