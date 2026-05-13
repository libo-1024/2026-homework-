# 数据库设计文档

---

## 1. 数据库概述

本项目采用 **MySQL 8.0** 作为关系型数据库管理系统。数据库表结构由 `docs/init.sql` 脚本统一创建，确保生产环境的一致性和可控性。

### 1.1 设计原则

| 原则 | 说明 |
| :--- | :--- |
| **安全性** | 密码采用 Bcrypt 哈希存储，禁止明文存储 |
| **数据一致性** | 通过外键约束保证用户与单词记录的关联完整性 |
| **可恢复性** | 采用软删除机制，支持数据恢复 |
| **性能优化** | 合理设置索引，提升查询效率 |

---

## 2. 实体关系设计

### 2.1 ER 关系说明

数据库核心包含两张表：

| 表名 | 实体名称 | 说明 |
| :--- | :--- | :--- |
| `users` | 用户表 | 存储用户认证信息 |
| `words` | 单词记录表 | 存储用户保存的单词数据 |

### 2.2 关系类型

**一对多关系 (1:N)**

- **一个用户** 可以拥有 **多条单词记录**
- **一条单词记录** 只属于 **一个用户**

### 2.3 关联关系设计

通过在 `words` 表中设置 `user_id` 字段作为外键，建立与 `users` 表的关联：

- **外键约束**：`words.user_id` → `users.id`
- **级联操作**：`ON DELETE CASCADE` - 当用户被删除时，其所有单词记录自动删除
- **索引优化**：`user_id` 字段建立普通索引，加速用户单词列表查询

### 2.4 ER 图示意

```
┌─────────────────────────────────────────────────────────────┐
│                      users (用户表)                         │
├─────────────────────────────────────────────────────────────┤
│  id (PK)       │  username     │  password_hash           │
│  ────────────  │  ──────────── │  ──────────────────────  │
│  BIGINT        │  VARCHAR(50)  │  VARCHAR(255)            │
│  AUTO_INCREMENT│  UNIQUE       │  NOT NULL                │
└───────────────────┬─────────────────────────────────────────┘
                    │
                    │ 1:N
                    ▼
┌─────────────────────────────────────────────────────────────┐
│                     words (单词记录表)                      │
├─────────────────────────────────────────────────────────────┤
│  id (PK)       │  user_id (FK) │  word     │  definition   │
│  ────────────  │  ──────────── │  ──────── │  ──────────── │
│  BIGINT        │  BIGINT       │  VARCHAR  │  TEXT         │
│  AUTO_INCREMENT│  NOT NULL     │  NOT NULL │  NOT NULL     │
│                │  INDEX        │          │               │
└─────────────────────────────────────────────────────────────┘
```

---

## 3. 表结构详细设计

### 3.1 用户表 (`users`)

用于存储用户的基本认证信息。

| 字段名 | 数据类型 | 约束条件 | 是否主键 | 索引设置 | 业务含义 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `id` | BIGINT | AUTO_INCREMENT | **是** | 主键索引 | 用户唯一标识 |
| `username` | VARCHAR(50) | NOT NULL, UNIQUE | 否 | 唯一索引 | 用户登录名，全局唯一 |
| `password_hash` | VARCHAR(255) | NOT NULL | 否 | 无 | Bcrypt 哈希加密后的密码 |
| `created_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP | 否 | 无 | 账号注册时间 |
| `updated_at` | DATETIME | ON UPDATE CURRENT_TIMESTAMP | 否 | 无 | 账号信息最后更新时间 |

**DDL 定义：**

```sql
CREATE TABLE IF NOT EXISTS users (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_users_username (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

### 3.2 单词记录表 (`words`)

用于存储用户查询并手动保存的单词详情。

| 字段名 | 数据类型 | 约束条件 | 是否主键 | 索引设置 | 业务含义 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `id` | BIGINT | AUTO_INCREMENT | **是** | 主键索引 | 单词记录的唯一标识 |
| `user_id` | BIGINT | NOT NULL, FOREIGN KEY | 否 | 普通索引 | 关联至 `users.id`，标识所属用户 |
| `word` | VARCHAR(100) | NOT NULL | 否 | 无 | 目标查询的英文单词 |
| `definition` | TEXT | NOT NULL | 否 | 无 | AI 生成的单词中文释义 |
| `examples` | JSON | NOT NULL | 否 | 无 | AI 生成的例句列表（JSON 数组） |
| `ai_provider` | VARCHAR(50) | NOT NULL | 否 | 无 | 提供解析的 AI 来源（如 qwen, deepseek） |
| `created_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP | 否 | 无 | 单词保存入库时间 |
| `deleted_at` | DATETIME | DEFAULT NULL | 否 | 无 | 软删除标记（有值表示已删除） |

**DDL 定义：**

```sql
CREATE TABLE IF NOT EXISTS words (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT NOT NULL,
    word VARCHAR(100) NOT NULL,
    definition TEXT NOT NULL,
    examples JSON NOT NULL,
    ai_provider VARCHAR(50) NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME DEFAULT NULL,
    INDEX idx_words_user_id (user_id),
    INDEX idx_words_deleted_at (deleted_at),
    CONSTRAINT fk_words_user FOREIGN KEY (user_id) 
        REFERENCES users(id) 
        ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

---

## 4. 索引设计说明

### 4.1 索引列表

| 表名 | 索引名 | 字段 | 索引类型 | 用途 |
| :--- | :--- | :--- | :--- | :--- |
| `users` | `PRIMARY` | `id` | 主键索引 | 主键查询、外键关联 |
| `users` | `idx_users_username` | `username` | 唯一索引 | 加速用户名查询（登录场景） |
| `words` | `PRIMARY` | `id` | 主键索引 | 主键查询、删除操作 |
| `words` | `idx_words_user_id` | `user_id` | 普通索引 | 加速用户单词列表查询 |
| `words` | `idx_words_deleted_at` | `deleted_at` | 普通索引 | 加速软删除记录筛选 |

### 4.2 索引优化策略

1. **用户登录场景**：通过 `username` 唯一索引，快速定位用户记录
2. **单词列表查询**：通过 `user_id` 索引，高效过滤用户的单词记录
3. **软删除查询**：通过 `deleted_at` 索引，快速排除已删除记录

---

## 5. 软删除机制说明

### 5.1 设计原理

采用 GORM 软删除机制，删除操作不物理删除记录，而是更新 `deleted_at` 字段：

- **删除前**：`deleted_at = NULL`
- **删除后**：`deleted_at = CURRENT_TIMESTAMP`

### 5.2 查询过滤

GORM 自动为查询添加 `deleted_at IS NULL` 条件，确保只返回未删除的记录：

```sql
-- 实际执行的查询（自动添加软删除过滤）
SELECT * FROM words WHERE user_id = ? AND deleted_at IS NULL;
```

### 5.3 数据恢复

如需恢复已删除的记录，可手动将 `deleted_at` 字段设为 `NULL`：

```sql
UPDATE words SET deleted_at = NULL WHERE id = ?;
```

---

## 6. 数据完整性约束

### 6.1 约束列表

| 约束类型 | 涉及表 | 字段 | 说明 |
| :--- | :--- | :--- | :--- |
| **主键约束** | `users`, `words` | `id` | 保证记录唯一性 |
| **唯一约束** | `users` | `username` | 保证用户名全局唯一 |
| **非空约束** | `users`, `words` | 多个字段 | 保证必填字段不为空 |
| **外键约束** | `words` | `user_id` | 保证数据关联完整性 |
| **级联删除** | `words` | `user_id` | 用户删除时级联删除单词记录 |

### 6.2 约束实施效果

- **用户名重复**：插入重复用户名会触发 `1062 (Duplicate entry)` 错误
- **用户不存在**：插入单词记录时 `user_id` 不存在会触发外键约束错误
- **用户删除**：删除用户时，其所有单词记录自动删除

---

## 7. 数据库初始化

数据库初始化通过 `docs/init.sql` 脚本执行，包含：

1. **创建数据库**（如果不存在）
2. **创建用户表** `users`
3. **创建单词表** `words`
4. **设置索引和约束**

**执行方式**：Docker 启动时自动执行，或手动执行：

```bash
mysql -u root -p english_learning_db < docs/init.sql
```

---

## 8. 总结

本数据库设计遵循以下核心原则：

1. **安全性**：密码哈希存储，敏感信息保护
2. **完整性**：外键约束保证数据关联正确性
3. **可恢复性**：软删除机制支持数据恢复
4. **性能**：合理索引设计提升查询效率
5. **工程化**：SQL 脚本初始化，避免 ORM 自动迁移的不确定性

---

*文档版本：1.0*  
*最后更新：2026-05-13*