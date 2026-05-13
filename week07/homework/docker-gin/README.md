# 辅助英语学习的 Web 应用 (前后端分离)

## 一、项目基本信息

| 项目属性 | 内容 |
| :--- | :--- |
| **开发者姓名** | 李博 |
| **学校** | 华中师范大学 |
| **学号** | 2023213144 |

---

## 二、开发任务索引

本项目已严格按照需求完成以下核心任务：

- [x] **前后端分离架构**：基于 Go (Gin) 与 Vue3 (TypeScript) 构建。
- [x] **跨域处理规范**：开发环境使用 Vite Proxy，生产环境采用 Nginx 反向代理统一路由。
- [x] **第三方 AI 接口对接**：集成通义千问大模型，并支持下拉框动态切换 AI Provider。
- [x] **用户认证模块**：实现密码 Bcrypt 哈希加密与 JWT 无状态鉴权。
- [x] **核心业务模块**：实现单词的智能查询、手动持久化保存、分页获取与软删除逻辑。
- [x] **全栈工程化容器编排**：使用 Docker 多阶段构建与 Docker Compose 实现一键统一部署。

---

## 三、项目简介与架构说明

### 3.1 项目简介

本项目旨在通过调用第三方大语言模型，为用户提供精准的单词释义与例句生成服务，并允许用户建立个人的云端单词本。用户可以：
- 智能查询单词（优先从数据库获取，不存在则调用 AI）
- 手动保存单词到个人单词本
- 分页浏览个人单词列表
- 删除不再需要的单词（软删除机制）

### 3.2 架构说明

**核心技术栈：**

| 层级 | 技术 | 版本 |
| :--- | :--- | :--- |
| 前端 | Vue3 + TypeScript | 3.5.x |
| 前端构建 | Vite | 8.0.x |
| 后端框架 | Gin | 1.10.x |
| 后端语言 | Go | 1.21+ |
| 数据库 | MySQL | 8.0+ |
| ORM | GORM | 1.25+ |
| 认证 | JWT | - |
| 容器 | Docker + Docker Compose | - |

**架构图：**

```
┌─────────────────────────────────────────────────────────────────┐
│                        浏览器客户端                              │
└───────────────────────────┬─────────────────────────────────────┘
                            │ HTTP 请求 (80端口)
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│                     Nginx (frontend 容器)                       │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │  静态资源托管 + 反向代理                                   │  │
│  │  /api/* → backend:8080                                   │  │
│  └───────────────────────────────────────────────────────────┘  │
└───────────────────────────┬─────────────────────────────────────┘
                            │ 内网通信 (app_network)
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Go Gin (backend 容器)                      │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │  API 层: /api/register, /api/login, /api/words/*         │  │
│  │  中间件: JWT 鉴权                                         │  │
│  │  业务逻辑: 用户认证、单词查询/保存/列表/删除                │  │
│  │  AI 调用: 通义千问 API                                    │  │
│  └───────────────────────────────────────────────────────────┘  │
└───────────────────────────┬─────────────────────────────────────┘
                            │ TCP 连接 (3306端口)
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│                      MySQL (db 容器)                           │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │  users 表: 用户认证信息                                    │  │
│  │  words 表: 用户单词本数据                                  │  │
│  └───────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
```

---

## 四、运行指南

### 4.1 前置依赖

确保你的宿主机已安装并启动以下软件：

- **Docker**：版本 20.10+
- **Docker Compose**：版本 2.0+

### 4.2 环境变量配置

**方式一：通过 `.env` 文件（推荐用于开发）**

在 `backend` 目录下创建或修改 `.env` 文件：

```env
# Server 配置
PORT=8080

# 数据库配置 (Docker 环境下 DB_HOST 必须为 "db")
DB_USER=app_user
DB_PASSWORD=app_password
DB_HOST=db
DB_PORT=3306
DB_NAME=english_learning_db

# JWT 密钥 (请务必修改为安全的密钥)
JWT_SECRET=your_super_secret_key_change_me_2024

# AI API 密钥配置
ALIYUN_API_KEY=sk-你的真实通义千问秘钥
DEEPSEEK_API_KEY=你的DeepSeek秘钥(可选)
```

**方式二：通过 docker-compose.yaml 环境变量覆盖（生产环境）**

直接在 `docker-compose.yaml` 中设置环境变量，会自动覆盖 `.env` 文件中的配置。

### 4.3 一键启动命令

在项目根目录（`docker-gin` 文件夹）下执行：

```bash
# 启动所有服务（后台运行）
docker-compose up -d

# 查看运行状态
docker-compose ps

# 查看日志
docker-compose logs -f
```

**首次启动说明：**
- Docker 会自动拉取 MySQL 8.0、构建前端和后端镜像
- 数据库会自动执行 `docs/init.sql` 脚本初始化表结构
- 整个过程约需 1-3 分钟（取决于网络速度）

### 4.4 访问服务

| 服务 | 访问地址 | 说明 |
| :--- | :--- | :--- |
| 前端页面 | http://localhost | 主应用入口 |
| 后端 API | http://localhost/api | API 接口根路径 |
| 数据库 | localhost:3306 | 开发环境暴露端口（生产环境应关闭） |

**测试示例：**

```bash
# 注册用户
curl -X POST http://localhost/api/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"123456"}'

# 登录获取 Token
curl -X POST http://localhost/api/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"123456"}'

# 查询单词（替换 <token> 为实际返回的 token）
curl -X GET "http://localhost/api/words/query?word=hello" \
  -H "Authorization: Bearer <token>"
```

### 4.5 停止服务

```bash
# 停止并保留容器
docker-compose stop

# 停止并删除容器（保留数据卷）
docker-compose down

# 停止并删除所有（包括数据卷，会清空数据库）
docker-compose down -v
```

---

## 五、项目结构

```
docker-gin/
├── backend/                    # Go 后端代码
│   ├── handlers/              # HTTP 处理器
│   │   ├── auth.go           # 用户认证接口
│   │   └── word.go           # 单词相关接口
│   ├── models/               # 数据模型
│   │   ├── user.go           # 用户模型
│   │   └── word.go           # 单词模型
│   ├── services/             # 业务服务
│   │   └── ai.go             # AI 接口调用
│   ├── utils/                # 工具函数
│   │   ├── auth.go           # JWT 与密码处理
│   │   └── middleware.go     # 中间件
│   ├── .env                  # 环境变量配置
│   ├── dockerfile            # 后端 Dockerfile
│   ├── go.mod                # Go 模块依赖
│   ├── go.sum                # 依赖校验
│   └── main.go               # 应用入口
├── frontend/                  # Vue3 前端代码
│   ├── src/                  # 源码目录
│   ├── index.html            # HTML 入口
│   ├── package.json          # Node 依赖
│   ├── vite.config.ts        # Vite 配置
│   └── tsconfig.json         # TypeScript 配置
├── docs/                     # 文档目录
│   ├── api.md                # API 接口文档
│   ├── db.md                 # 数据库设计文档
│   └── init.sql              # 数据库初始化脚本
├── docker-compose.yaml       # Docker Compose 编排配置
└── README.md                 # 项目说明文档
```

---

## 六、核心设计要点

### 6.1 跨域处理

- **开发环境**：通过 Vite Proxy 将 `/api` 请求代理到后端
- **生产环境**：通过 Nginx 反向代理统一处理，后端不配置 CORS 中间件

### 6.2 安全性

- 密码使用 Bcrypt 哈希存储，永不存储明文
- JWT Token 设置合理过期时间（7天）
- 数据库密码通过环境变量注入，不硬编码
- 生产环境数据库不对外暴露端口

### 6.3 数据持久化

- 使用 GORM 软删除机制，支持数据恢复
- 数据库初始化通过 SQL 脚本完成，不依赖 AutoMigrate
- 用户与单词通过外键关联，保证数据一致性

---

## 七、其他说明

- **API 文档**：详见 `docs/api.md`
- **数据库设计**：详见 `docs/db.md`
- **数据库初始化脚本**：详见 `docs/init.sql`

---

