---

现在，我用四个反引号重新为你包裹了这份企业级 API 文档。你现在点击右上角的“复制”按钮，绝对可以完美带走所有格式！

````markdown
# 任务管理系统 API 接口文档

## 全局规范说明

- **基础 URL (Base URL)**: `https://api.example.com/v1`
- **数据交互格式**: `application/json`
- **状态码规范**:
  - `200`: 请求成功
  - `201`: 创建成功
  - `400`: 客户端参数错误
  - `401`: 身份认证失败 (未登录或 Token 过期)
  - `403`: 无权限操作
  - `404`: 资源不存在
  - `500`: 服务器内部异常

---

## 1. 用户认证模块

### 1.1 用户登录
验证用户凭证并返回用于后续请求的 JWT Token。

- **接口路径**: `/auth/login`
- **请求方法**: `POST`
- **鉴权要求**: 无需鉴权

**请求参数 (Body):**

| 字段名 | 类型 | 必填 | 描述 | 示例值 |
| :--- | :--- | :---: | :--- | :--- |
| `username` | String | 是 | 用户登录名，最小长度 4 | `"admin"` |
| `password` | String | 是 | 用户密码 | `"123456"` |

**请求示例:**
```json
{
  "username": "admin",
  "password": "secure_password_123"
}
```

**成功响应 (200 OK):**
```json
{
  "code": 0,
  "message": "登录成功",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5c...",
    "expires_in": 7200,
    "user_info": {
      "id": 1001,
      "username": "admin"
    }
  }
}
```

**失败响应 (401 Unauthorized):**
```json
{
  "code": 10401,
  "message": "用户名或密码错误"
}
```

---

## 2. 任务 (Task) 模块

### 2.1 获取任务列表
获取当前登录用户的任务列表，支持分页与状态过滤。

- **接口路径**: `/tasks`
- **请求方法**: `GET`
- **鉴权要求**: 需要在请求头携带 `Authorization: Bearer <Token>`

**请求参数 (Query):**

| 字段名 | 类型 | 必填 | 描述 | 示例值 |
| :--- | :--- | :---: | :--- | :--- |
| `page` | Integer | 否 | 当前页码，默认 `1` | `1` |
| `page_size`| Integer | 否 | 每页数据量，默认 `10` | `20` |
| `status` | String | 否 | 任务状态过滤：`pending` / `completed` | `"pending"` |

**请求示例:**
`GET /tasks?page=1&page_size=10&status=pending`

**成功响应 (200 OK):**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "total": 42,
    "page": 1,
    "page_size": 10,
    "list": [
      {
        "id": 1,
        "title": "学习 Node.js 核心模块",
        "description": "复习 fs 和 http 模块的底层逻辑",
        "status": "pending",
        "created_at": "2023-10-27T10:00:00Z"
      }
    ]
  }
}
```

### 2.2 创建新任务
创建一个属于当前用户的待办任务。

- **接口路径**: `/tasks`
- **请求方法**: `POST`
- **鉴权要求**: 需要在请求头携带 `Authorization: Bearer <Token>`

**请求参数 (Body):**

| 字段名 | 类型 | 必填 | 描述 | 示例值 |
| :--- | :--- | :---: | :--- | :--- |
| `title` | String | 是 | 任务标题，最大长度 50 | `"编写 API 文档"` |
| `description`| String | 否 | 任务详细描述 | `"参考 RESTful 标准进行编写"` |

**请求示例:**
```json
{
  "title": "编写 API 文档",
  "description": "参考 RESTful 标准进行编写"
}
```

**成功响应 (201 Created):**
```json
{
  "code": 0,
  "message": "创建成功",
  "data": {
    "id": 2,
    "title": "编写 API 文档",
    "description": "参考 RESTful 标准进行编写",
    "status": "pending",
    "created_at": "2023-10-27T10:30:00Z"
  }
}
```

### 2.3 删除指定任务
根据任务 ID 物理或逻辑删除一条任务记录。

- **接口路径**: `/tasks/:id`
- **请求方法**: `DELETE`
- **鉴权要求**: 需要在请求头携带 `Authorization: Bearer <Token>`

**请求参数 (Path):**

| 字段名 | 类型 | 必填 | 描述 | 示例值 |
| :--- | :--- | :---: | :--- | :--- |
| `id` | Integer | 是 | 需要删除的任务唯一 ID | `2` |

**成功响应 (200 OK):**
```json
{
  "code": 0,
  "message": "删除成功",
  "data": null
}
```

**失败响应 (404 Not Found):**
```json
{
  "code": 10404,
  "message": "该任务不存在或您无权操作"
}
```