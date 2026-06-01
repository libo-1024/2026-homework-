# 数据库设计文档

## 概述
本系统采用 MySQL 作为底层关系型数据库。针对 HR 管理和候选人投递的业务隔离需求，设计了 5 张核心数据表。

## 关联关系说明
* **一对一 (1:1)**：`users` (候选人) <-> `candidate_profiles` (结构化档案)。一个候选人仅有一份结构化档案。
* **一对多 (1:N)**：`users` (HR) -> `jobs` (岗位)。一个 HR 可以发布管理多个属于自己的岗位。
* **一对多 (1:N)**：`users` (HR) -> `ai_chat_histories` (AI 对话)。一个 HR 拥有多条自己的 AI 历史对话。
* **多对多 (M:N)**：候选人与岗位之间通过 `job_deliveries` (投递关联表) 建立多对多投递关系。

---

## 数据表字典

### 1. 用户基础表 (`users`)
统一管理系统登录凭证及角色权限。

| 字段名       | 数据类型     | 约束         | 说明                         |
| :----------- | :----------- | :----------- | :--------------------------- |
| `id`         | BIGINT       | 主键, 自增   | 用户唯一标识                 |
| `username`   | VARCHAR(50)  | 唯一, 非空   | 登录用户名                   |
| `password`   | VARCHAR(255) | 非空         | 加密后的密码 Hash            |
| `role`       | TINYINT      | 非空         | 角色: 1=HR管理端, 2=候选人端 |
| `created_at` | DATETIME     | 默认当前时间 | 账号注册时间                 |

### 2. 候选人档案表 (`candidate_profiles`)
存储候选人强制校验的结构化业务信息。

| 字段名           | 数据类型     | 约束       | 说明                    |
| :--------------- | :----------- | :--------- | :---------------------- |
| `id`             | BIGINT       | 主键, 自增 | 档案唯一标识            |
| `user_id`        | BIGINT       | 唯一, 非空 | 关联 `users.id`         |
| `real_name`      | VARCHAR(50)  | 非空       | 真实姓名                |
| `phone`          | VARCHAR(20)  | 非空       | 联系电话                |
| `education`      | VARCHAR(50)  | 非空       | 最高学历                |
| `university`     | VARCHAR(100) | 非空       | 毕业院校                |
| `experience`     | TEXT         | 非空       | 工作/项目经历           |
| `skills`         | VARCHAR(255) | 非空       | 核心技能标签            |
| `resume_oss_url` | VARCHAR(500) | 非空       | 简历在 OSS 上的存储路径 |

### 3. 岗位信息表 (`jobs`)
存储 HR 发布的招聘岗位数据。

| 字段名        | 数据类型     | 约束         | 说明                       |
| :------------ | :----------- | :----------- | :------------------------- |
| `id`          | BIGINT       | 主键, 自增   | 岗位唯一标识               |
| `hr_id`       | BIGINT       | 非空         | 关联发布者 `users.id`      |
| `title`       | VARCHAR(100) | 非空         | 岗位名称                   |
| `description` | TEXT         | 非空         | 岗位详情描述               |
| `status`      | TINYINT      | 默认 1       | 状态: 1=上架展示, 0=已下架 |
| `created_at`  | DATETIME     | 默认当前时间 | 岗位发布时间               |

### 4. 岗位投递关联表 (`job_deliveries`)
记录候选人对岗位的投递行为及状态。

| 字段名         | 数据类型 | 约束         | 说明                       |
| :------------- | :------- | :----------- | :------------------------- |
| `id`           | BIGINT   | 主键, 自增   | 投递记录唯一标识           |
| `job_id`       | BIGINT   | 非空         | 关联 `jobs.id`             |
| `candidate_id` | BIGINT   | 非空         | 关联 `users.id` (候选人)   |
| `status`       | TINYINT  | 默认 0       | 状态: 0=已投递, 1=HR已查看 |
| `created_at`   | DATETIME | 默认当前时间 | 投递发生时间               |

### 5. AI 对话历史表 (`ai_chat_histories`)
留存 HR 与 AI Agent 的自然语言问答上下文。

| 字段名         | 数据类型 | 约束         | 说明                         |
| :------------- | :------- | :----------- | :--------------------------- |
| `id`           | BIGINT   | 主键, 自增   | 聊天记录唯一标识             |
| `hr_id`        | BIGINT   | 非空         | 提问的 HR 账号 `users.id`    |
| `user_message` | TEXT     | 非空         | HR 输入的自然语言问题        |
| `ai_response`  | TEXT     | 非空         | AI 归纳统计后的回答          |
| `created_at`   | DATETIME | 默认当前时间 | 对话发生时间，用于上下文排序 |

```sql
-- 创建数据库（如果不存在则创建，指定字符集以支持复杂文本和Emoji）
CREATE DATABASE IF NOT EXISTS `smart_recruitment` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE `smart_recruitment`;

-- 1. 用户基础表
CREATE TABLE `users` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `username` VARCHAR(50) NOT NULL COMMENT '登录用户名',
  `password` VARCHAR(255) NOT NULL COMMENT '加密后的密码',
  `role` TINYINT NOT NULL COMMENT '1:HR管理端, 2:候选人端',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '注册时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_username` (`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户基础表';

-- 2. 候选人档案表
CREATE TABLE `candidate_profiles` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `user_id` BIGINT NOT NULL COMMENT '关联候选人用户ID',
  `real_name` VARCHAR(50) NOT NULL COMMENT '真实姓名',
  `phone` VARCHAR(20) NOT NULL COMMENT '联系电话',
  `education` VARCHAR(50) NOT NULL COMMENT '最高学历',
  `university` VARCHAR(100) NOT NULL COMMENT '毕业院校',
  `experience` TEXT NOT NULL COMMENT '工作/项目经历',
  `skills` VARCHAR(255) NOT NULL COMMENT '核心技能标签',
  `resume_oss_url` VARCHAR(500) NOT NULL COMMENT '简历私有OSS路径',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='候选人结构化档案表';

-- 3. 岗位信息表
CREATE TABLE `jobs` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `hr_id` BIGINT NOT NULL COMMENT '发布岗位的HR用户ID',
  `title` VARCHAR(100) NOT NULL COMMENT '岗位名称',
  `description` TEXT NOT NULL COMMENT '岗位详情描述',
  `status` TINYINT NOT NULL DEFAULT '1' COMMENT '1:上架, 0:下架',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '发布时间',
  PRIMARY KEY (`id`),
  KEY `idx_hr_id` (`hr_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='岗位信息表';

-- 4. 岗位投递关联表
CREATE TABLE `job_deliveries` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `job_id` BIGINT NOT NULL COMMENT '被投递岗位ID',
  `candidate_id` BIGINT NOT NULL COMMENT '投递候选人ID',
  `status` TINYINT NOT NULL DEFAULT '0' COMMENT '0:已投递, 1:HR已查看',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '投递时间',
  PRIMARY KEY (`id`),
  KEY `idx_job_id` (`job_id`),
  KEY `idx_candidate_id` (`candidate_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='岗位投递关联记录表';

-- 5. AI 对话历史记录表
CREATE TABLE `ai_chat_histories` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `hr_id` BIGINT NOT NULL COMMENT '提问HR的ID',
  `user_message` TEXT NOT NULL COMMENT 'HR输入的自然语言',
  `ai_response` TEXT NOT NULL COMMENT '大模型返回的自然语言回答',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '对话产生时间',
  PRIMARY KEY (`id`),
  KEY `idx_hr_id_time` (`hr_id`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='AI对话历史留存表';
```

