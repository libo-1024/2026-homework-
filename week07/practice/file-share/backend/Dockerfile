# ========== 第一阶段：编译环境 ==========
# 选用带有 Go 环境的镜像作为编译者 (Builder)
FROM golang:alpine AS builder
# ====== 新增这两行：安装时区数据并设置为上海时区 ======
RUN apk add --no-cache tzdata
ENV TZ=Asia/Shanghai
# ===================================================
# 设置工作目录
WORKDIR /app

# 配置 Go 代理，加速国内下载依赖
ENV GOPROXY=https://goproxy.cn,direct

# 先复制 go.mod 和 go.sum 并下载依赖（利用 Docker 缓存机制）
COPY go.mod go.sum ./
RUN go mod download

# 复制所有源代码到容器内
COPY . .

# 将 Go 代码编译成名为 main 的二进制执行文件
RUN go build -o main .

# ========== 第二阶段：运行环境 ==========
# 选用一个极其纯净、只有 5MB 大小的 alpine 镜像作为最终运行环境
FROM alpine:latest

WORKDIR /app

# 从第一阶段(builder)把编译好的二进制文件拿过来
COPY --from=builder /app/main .

# 暴露 8080 端口
EXPOSE 8080

# 启动程序
CMD ["./main"]