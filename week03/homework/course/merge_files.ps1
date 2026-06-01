$ErrorActionPreference = "Stop"
$baseDir = "d:\桌面\libo\week03\homework\course"
$outputFile = Join-Path $baseDir "学生课程管理平台.txt"

$projectOverview = @"
============================================================
项目名称：学生课程管理平台 (Student Course Management Platform)
============================================================

【项目概述】
本项目是一个全栈的学生课程管理平台，采用前后端分离架构：
- 前端：使用 React + TypeScript + Vite 构建，搭配 Tailwind CSS 进行样式设计
- 后端：使用 Node.js + Express 构建 RESTful API 服务
- 数据库：使用 SQLite 进行数据存储

【功能模块】
1. 用户认证（登录/登出）
2. 仪表盘（Dashboard）- 数据概览
3. 课程管理（Course）- 课程 CRUD 操作
4. 学生管理（Student）- 学生信息 CRUD 操作
5. 数据汇总（Summary）- 统计报表

【项目结构】
course/
├── .vscode/
│   └── settings.json          # VS Code 工作区配置
├── client/                    # 前端项目
│   ├── public/                # 静态资源
│   ├── src/
│   │   ├── api/               # API 请求模块
│   │   │   ├── request.ts     # Axios 请求封装
│   │   │   ├── auth.ts        # 认证 API
│   │   │   ├── course.ts      # 课程 API
│   │   │   ├── dashboard.ts   # 仪表盘 API
│   │   │   ├── student.ts     # 学生 API
│   │   │   └── summary.ts     # 汇总 API
│   │   ├── layout/            # 布局组件
│   │   │   └── MainLayout.tsx # 主布局
│   │   ├── pages/             # 页面组件
│   │   │   ├── Login.tsx      # 登录页
│   │   │   ├── Dashboard.tsx  # 仪表盘页
│   │   │   ├── Course.tsx     # 课程管理页
│   │   │   ├── Student.tsx    # 学生管理页
│   │   │   └── Summary.tsx    # 汇总页
│   │   ├── App.tsx            # 根组件
│   │   ├── App.css            # 根样式
│   │   ├── index.css          # 全局样式
│   │   └── main.tsx           # 入口文件
│   ├── index.html             # HTML 模板
│   ├── package.json           # 依赖配置
│   ├── vite.config.ts         # Vite 配置
│   ├── tsconfig.json          # TypeScript 配置
│   ├── tsconfig.app.json      # TypeScript 应用配置
│   ├── tsconfig.node.json     # TypeScript Node 配置
│   ├── tailwind.config.js     # Tailwind CSS 配置
│   ├── postcss.config.js      # PostCSS 配置
│   ├── eslint.config.js       # ESLint 配置
│   └── .gitignore             # Git 忽略规则
└── server/                    # 后端项目
    ├── src/
    │   ├── database/
    │   │   ├── db.js          # 数据库连接
    │   │   └── init.js        # 数据库初始化
    │   ├── middleware/
    │   │   └── auth.js        # 认证中间件
    │   ├── routes/
    │   │   ├── auth.js        # 认证路由
    │   │   ├── courses.js     # 课程路由
    │   │   ├── dashboard.js   # 仪表盘路由
    │   │   ├── students.js    # 学生路由
    │   │   ├── summary.js     # 汇总路由
    │   │   └── static.js      # 静态资源路由
    │   ├── utils/
    │   │   └── response.js    # 响应工具
    │   └── index.js           # 服务入口
    ├── data/
    │   └── summary.md         # 汇总说明文档
    ├── package.json           # 依赖配置
    └── API.md                 # API 接口文档

============================================================

"@

$separatorTop = @"

================================================================
文件：{0}
================================================================

"@

$files = @(
    # 客户端文件
    ".vscode/settings.json",
    "client/.gitignore",
    "client/index.html",
    "client/package.json",
    "client/vite.config.ts",
    "client/tsconfig.json",
    "client/tsconfig.app.json",
    "client/tsconfig.node.json",
    "client/tailwind.config.js",
    "client/postcss.config.js",
    "client/eslint.config.js",
    "client/src/main.tsx",
    "client/src/App.tsx",
    "client/src/App.css",
    "client/src/index.css",
    "client/src/api/request.ts",
    "client/src/api/auth.ts",
    "client/src/api/course.ts",
    "client/src/api/dashboard.ts",
    "client/src/api/student.ts",
    "client/src/api/summary.ts",
    "client/src/layout/MainLayout.tsx",
    "client/src/pages/Login.tsx",
    "client/src/pages/Dashboard.tsx",
    "client/src/pages/Course.tsx",
    "client/src/pages/Student.tsx",
    "client/src/pages/Summary.tsx",
    # 服务端文件
    "server/package.json",
    "server/src/index.js",
    "server/src/database/db.js",
    "server/src/database/init.js",
    "server/src/middleware/auth.js",
    "server/src/utils/response.js",
    "server/src/routes/auth.js",
    "server/src/routes/courses.js",
    "server/src/routes/dashboard.js",
    "server/src/routes/students.js",
    "server/src/routes/summary.js",
    "server/src/routes/static.js",
    "server/API.md",
    "server/data/summary.md"
)

$utf8NoBom = New-Object System.Text.UTF8Encoding $false

# 写入项目概述
[System.IO.File]::WriteAllText($outputFile, $projectOverview, $utf8NoBom)

$successCount = 0
$failCount = 0

foreach ($file in $files) {
    $fullPath = Join-Path $baseDir $file
    
    if (-not (Test-Path $fullPath)) {
        Write-Host "警告: 文件不存在 - $file"
        $failCount++
        continue
    }
    
    $header = $separatorTop -f $file
    [System.IO.File]::AppendAllText($outputFile, $header, $utf8NoBom)
    
    try {
        $content = [System.IO.File]::ReadAllText($fullPath, $utf8NoBom)
        [System.IO.File]::AppendAllText($outputFile, $content, $utf8NoBom)
        $successCount++
        Write-Host "已追加: $file"
    }
    catch {
        Write-Host "错误: 无法读取文件 - $file : $_"
        $failCount++
    }
}

# 追加结尾
$footer = @"

============================================================
文件合并完成
============================================================
"@
[System.IO.File]::AppendAllText($outputFile, $footer, $utf8NoBom)

Write-Host ""
Write-Host "===== 合并完成 ====="
Write-Host "成功: $successCount 个文件"
Write-Host "失败: $failCount 个文件"

# 统计输出文件信息
$outputInfo = Get-Item $outputFile
$lines = (Get-Content $outputFile).Count
$sizeKB = [math]::Round($outputInfo.Length / 1024, 2)
$sizeMB = [math]::Round($outputInfo.Length / 1048576, 2)

Write-Host ""
Write-Host "输出文件: $outputFile"
Write-Host "总行数: $lines"
Write-Host "文件大小: $sizeKB KB ($sizeMB MB)"