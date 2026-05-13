# 数据库设计文档

本项目采用 MySQL 8.0 作为关系型数据库。表结构由 DBA 规范下的 `init.sql` 脚本统一创建，严禁在应用层使用 GORM 的 `AutoMigrate` 自动建表。

## 1. 实体关系图 (ER) 说明
数据库核心包含两张表：用户表 (`users`) 和 单词记录表 (`words`)。
二者属于 **一对多 (1:N)** 关系：一个用户可以保存多条单词记录，一条单词记录仅属于一个特定的用户。

通过在 `words` 表中设置 `user_id` 作为外键，并加上 `ON DELETE CASCADE` 约束，保证了当用户注销/被删除时，其关联的个人单词本数据也能被安全清理。

---

## 2. 表结构详细设计

### 2.1 用户表 (`users`)
用于存储用户的基本认证信息。考虑到安全性，密码字段严禁明文存储。

| 字段名 | 数据类型 | 约束条件 | 业务含义 |
| :--- | :--- | :--- | :--- |
| `id` | BIGINT | 主键, AUTO_INCREMENT | 用户唯一标识 |
| `username` | VARCHAR(50) | NOT NULL, UNIQUE | 用户登录名，保证全局唯一 |
| `password_hash` | VARCHAR(255)| NOT NULL | Bcrypt 哈希加密后的密码 |
| `created_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP | 账号注册时间 |
| `updated_at` | DATETIME | ON UPDATE CURRENT_TIMESTAMP | 账号信息最后更新时间 |

### 2.2 单词记录表 (`words`)
用于存储用户查询并手动保存的单词详情。包含软删除设计。

| 字段名 | 数据类型 | 约束条件 | 业务含义 |
| :--- | :--- | :--- | :--- |
| `id` | BIGINT | 主键, AUTO_INCREMENT | 单词记录的唯一标识 |
| `user_id` | BIGINT | NOT NULL, 外键 | 关联至 `users.id`，标识该记录所属用户 |
| `word` | VARCHAR(100) | NOT NULL | 目标查询的英文单词 |
| `definition` | TEXT | NOT NULL | AI 生成的单词中文释义 |
| `examples` | JSON | NOT NULL | AI 生成的3条例句列表 (JSON 数组存储) |
| `ai_provider`| VARCHAR(50) | NOT NULL | 提供此解析的 AI 来源 (如 qwen, deepseek) |
| `created_at` | DATETIME | DEFAULT CURRENT_TIMESTAMP | 单词保存入库时间 |
| `deleted_at` | DATETIME | DEFAULT NULL | 软删除标记。有值则代表记录已被用户删除 |

**索引设置：**
除了主键索引外，为 `user_id` 字段单独建立了普通索引 (`idx_user_id`)。因为在“获取单词列表”业务中，系统会高频执行 `WHERE user_id = ?` 查询，建立该索引可显著提升检索性能。