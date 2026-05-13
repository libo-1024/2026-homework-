# API设计文档

---

## 1. 接口概览

| 模块 | 接口 | 方法 | 认证 | 描述 |
|------|------|------|------|------|
| 认证 | `/api/register` | POST | 否 | 用户注册 |
| 认证 | `/api/login` | POST | 否 | 用户登录 |
| 单词 | `/api/words/query` | GET | 是 | 智能查询单词（AI） |
| 单词 | `/api/words` | POST | 是 | 手动保存单词 |
| 单词 | `/api/words` | GET | 是 | 获取单词列表（分页） |
| 单词 | `/api/words/:id` | DELETE | 是 | 删除单词（软删除） |

---

## 2. 认证机制

### 2.1 JWT Token

成功登录后，服务端返回 JWT Token，后续请求需在请求头中携带：

```http
Authorization: Bearer <your_token>
```

### 2.2 Token 有效期

Token 默认有效期为 **7天**，可在 `utils/auth.go` 中配置。

---

## 3. 接口详情

### 3.1 用户注册

**请求**

```http
POST /api/register
Content-Type: application/json
```

**请求体**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| username | string | 是 | 用户名 |
| password | string | 是 | 密码（最少6位） |

```json
{
  "username": "john_doe",
  "password": "secure123"
}
```

**成功响应** (201 Created)

```json
{
  "message": "注册成功",
  "user_id": 1
}
```

**失败响应**

| HTTP状态码 | 场景 |
|------------|------|
| 400 | 参数错误（密码少于6位） |
| 409 | 用户名已被注册 |
| 500 | 服务器内部错误 |

---

### 3.2 用户登录

**请求**

```http
POST /api/login
Content-Type: application/json
```

**请求体**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| username | string | 是 | 用户名 |
| password | string | 是 | 密码 |

```json
{
  "username": "john_doe",
  "password": "secure123"
}
```

**成功响应** (200 OK)

```json
{
  "message": "登录成功",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**失败响应**

| HTTP状态码 | 场景 |
|------------|------|
| 400 | 参数错误 |
| 401 | 用户名或密码错误 |

---

### 3.3 智能查询单词

**请求**

```http
GET /api/words/query?word=<word>&ai_provider=<provider>
Authorization: Bearer <token>
```

**查询参数**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| word | string | 是 | 要查询的单词 |
| ai_provider | string | 否 | AI服务提供商（如 `deepseek`） |

**成功响应** (200 OK)

**情况一：数据库已存在**

```json
{
  "id": 5,
  "user_id": 1,
  "word": "ephemeral",
  "definition": "短暂的，瞬息的",
  "examples": [
    "Fame is ephemeral.",
    "The ephemeral beauty of cherry blossoms"
  ],
  "ai_provider": "deepseek",
  "created_at": "2024-01-15T10:30:00Z"
}
```

**情况二：调用AI获取**

```json
{
  "word": "ephemeral",
  "definition": "短暂的，瞬息的",
  "examples": [
    "Fame is ephemeral.",
    "The ephemeral beauty of cherry blossoms"
  ],
  "ai_provider": "deepseek"
}
```

**失败响应**

| HTTP状态码 | 场景 |
|------------|------|
| 400 | 单词为空 |
| 401 | 未登录或Token无效 |
| 500 | AI调用失败 |

---

### 3.4 手动保存单词

**请求**

```http
POST /api/words
Content-Type: application/json
Authorization: Bearer <token>
```

**请求体**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| word | string | 是 | 单词 |
| definition | string | 是 | 释义 |
| examples | array | 否 | 例句列表 |
| ai_provider | string | 否 | AI服务来源 |

```json
{
  "word": "serendipity",
  "definition": "意外发现珍宝的能力或运气",
  "examples": [
    "Finding that book was pure serendipity.",
    "It was serendipity that we met."
  ],
  "ai_provider": "manual"
}
```

**成功响应** (200 OK)

```json
{
  "message": "保存成功",
  "data": {
    "id": 6,
    "user_id": 1,
    "word": "serendipity",
    "definition": "意外发现珍宝的能力或运气",
    "examples": [
      "Finding that book was pure serendipity.",
      "It was serendipity that we met."
    ],
    "ai_provider": "manual",
    "created_at": "2024-01-15T11:00:00Z"
  }
}
```

**失败响应**

| HTTP状态码 | 场景 |
|------------|------|
| 400 | 参数格式错误 |
| 401 | 未登录或Token无效 |
| 500 | 保存失败 |

---

### 3.5 获取单词列表（分页）

**请求**

```http
GET /api/words?page=<page>&page_size=<size>
Authorization: Bearer <token>
```

**查询参数**

| 字段 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| page | int | 否 | 1 | 页码 |
| page_size | int | 否 | 10 | 每页数量 |

**成功响应** (200 OK)

```json
{
  "total": 42,
  "page": 2,
  "page_size": 10,
  "data": [
    {
      "id": 15,
      "user_id": 1,
      "word": "ubiquitous",
      "definition": "无处不在的",
      "examples": ["Smartphones are ubiquitous."],
      "ai_provider": "deepseek",
      "created_at": "2024-01-15T09:00:00Z"
    }
  ]
}
```

**失败响应**

| HTTP状态码 | 场景 |
|------------|------|
| 401 | 未登录或Token无效 |

---

### 3.6 删除单词（软删除）

**请求**

```http
DELETE /api/words/:id
Authorization: Bearer <token>
```

**路径参数**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | int | 是 | 单词记录ID |

**成功响应** (200 OK)

```json
{
  "message": "删除成功"
}
```

**失败响应**

| HTTP状态码 | 场景 |
|------------|------|
| 401 | 未登录或Token无效 |
| 404 | 记录不存在或无权限 |

---

## 4. 数据模型

### 4.1 User（用户）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | uint | 主键，自增 |
| username | string | 用户名，唯一 |
| password_hash | string | 密码哈希（不返回前端） |
| created_at | time | 创建时间 |
| updated_at | time | 更新时间 |

### 4.2 Word（单词）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | uint | 主键，自增 |
| user_id | uint | 所属用户ID |
| word | string | 单词 |
| definition | string | 释义 |
| examples | array | 例句列表（JSON序列化） |
| ai_provider | string | AI服务提供商 |
| created_at | time | 创建时间 |
| deleted_at | time | 软删除时间（不返回前端） |

---

## 5. 错误码规范

| HTTP状态码 | 错误类型 | 使用场景 |
|------------|----------|----------|
| 400 | Bad Request | 参数校验失败、格式错误 |
| 401 | Unauthorized | 未登录、Token无效/过期 |
| 403 | Forbidden | 权限不足 |
| 404 | Not Found | 资源不存在 |
| 409 | Conflict | 资源冲突（如用户名重复） |
| 500 | Internal Server Error | 服务器内部错误 |

---

## 6. 使用示例

### 6.1 使用 curl

```bash
# 注册
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{"username":"test","password":"123456"}'

# 登录
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"username":"test","password":"123456"}'

# 查询单词（需替换token）
curl -X GET "http://localhost:8080/api/words/query?word=serendipity" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."

# 获取列表
curl -X GET "http://localhost:8080/api/words?page=1&page_size=10" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

## 7. 技术栈

- **框架**: Gin (Go)
- **数据库**: MySQL 8.0 + GORM
- **认证**: JWT
- **容器**: Docker + Docker Compose

---

