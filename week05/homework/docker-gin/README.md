# 辅助英语学习的 Web 应用 (前后端分离)

## 一、 项目基本信息
- **开发者姓名**：[请填写你的姓名]
- **学校**：华中师范大学
- **学号**：[请填写你的学号]

## 二、 开发任务索引
本项目已严格按照需求完成以下核心任务：
- [x] **前后端分离架构**：基于 Go (Gin) 与 Vue3 (TypeScript) 构建。
- [x] **跨域处理规范**：开发环境使用 Vite Proxy，生产环境严禁后端 CORS 中间件，采用 Nginx 反向代理统一路由。
- [x] **第三方 AI 接口对接**：集成通义千问大模型，并支持下拉框动态切换 AI Provider。
- [x] **用户认证模块**：实现密码 Bcrypt 哈希加密与 JWT 无状态鉴权。
- [x] **核心业务模块**：实现单词的智能查询、手动持久化保存、分页获取与软删除逻辑。
- [x] **全栈工程化容器编排**：使用 Docker 多阶段构建与 Docker Compose 实现一键统一部署。

## 三、 项目简介与架构说明
本项目旨在通过调用第三方大语言模型，为用户提供精准的单词释义与例句生成服务，并允许用户建立个人的云端单词本。

**核心技术栈与架构：**
- **前端 UI**：Vite + Vue3 + TypeScript + Axios，通过 Axios 拦截器统一管理 JWT Token。
- **后端 API**：Go 1.21 + Gin 框架，采用 RESTful 风格设计。
- **持久层**：MySQL 8.0 + GORM，采用软删除机制，并通过原生 SQL 脚本进行数据库初始化。
- **容器化部署**：由 `docker-compose` 统一编排 `frontend` (Nginx)、`backend` (Go 二进制产物) 与 `db` (MySQL) 三个容器，通过内网通信保障数据隔离与安全。

## 四、 运行指南 (核心)

### 1. 前置依赖
请确保你的宿主机已安装并启动 **Docker** 与 **Docker Compose**。

### 2. 环境变量配置
在启动前，请在 `backend` 目录下创建 `.env` 文件（可参考现有模板），并填入你的 AI API Key：
```env
PORT=8080
DB_USER=app_user
DB_PASSWORD=app_password
DB_HOST=db
DB_PORT=3306
DB_NAME=english_learning_db
JWT_SECRET=your_super_secret_key_change_me
ALIYUN_API_KEY=sk-你的真实通义千问秘钥