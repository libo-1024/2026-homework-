# 在线学习管理平台（自己撰写版）复盘

![image-20260331194030566](./assets/image-20260331194030566.png)



能回忆起来的几个点：
1.版本不是越新越好，稳定性更重要。tailwind 和 beter-sql.

2.根组件、布局组件、页面组件

3.写组件、写接口、根组件导入，重复

4.database 指令



## 第一阶段 --项目初始化与工具链配置

1.初始化前端 (Client)。在 `course` 目录下使用 Vite 创建 React + TypeScript 项目。

```bash
npm create vite@latest client -- --template react-ts
cd client
npm install
```

2.安装依赖。

```bash
# 安装 Ant Design 组件库和图标
npm install antd @ant-design/icons

# 安装 React 路由
npm install react-router-dom

# 安装 Axios 发送网络请求
npm install axios

# 安装 Echarts 和对应的 React 封装（用于工作台的数据可视化）
npm install echarts echarts-for-react

# 安装 Markdown 解析器（处理学习总结页面）
npm install react-markdown

# 安装 Tailwind CSS 及其相关的 PostCSS 插件 (作为开发依赖)
npm install -D tailwindcss postcss autoprefixer

# 初始化 Tailwind 配置文件 (会生成 tailwind.config.js 和 postcss.config.js)
npx tailwindcss init -p
```



引入了 Ant Design（UI 组件）、React Router（路由管理）、Axios（网络请求）、Echarts（数据可视化）和 React Markdown（文本解析），Tailwindcss（样式） 、better-sqlite3

3.node 版本一高一低，tailwind 太新 Ant Design 从 v4 版本（弃用声明）

## 第二阶段 前后端联调

1.跨域限制解决。在 `client/vite.config.ts` 中配置代理，把 `/api` 打头的请求全部转发到后端的 3000 端口：伪装成“服务器对服务器”的身份，绕过浏览器检查。

2.创建通用的 Axios 实例。在 `client/src` 目录下新建一个文件夹 `api`，然后在里面新建 `request.ts`所有的请求统一管理。

2.运行后端。

？？？？？

**配置静态托管**：作业要求“正式环境中，要求打开 3000 端口直接查看打包后的项目”。在后端的 `app.js` 或 `index.js` 中，引入 `koa-static`，并将目录指向前端打包后的 `dist`：

## 第三阶段 前端页面开发

待开发：登录页 整体布局 工作台 课程&学生管理 学习总结

![image-20260331204837073](./assets/image-20260331204837073.png)

![image-20260401084130561](./assets/image-20260401084130561.png)

1.配置 Tailwind CSS，全局应用 Ant Design

2.**Tailwind CSS v4**（最近刚发布的版本） 安装报错，配置与前代版本方式差异大。

3.登录页（定义API接口+制作组件+配置路由）

在 `client/src/api` 目录下新建一个 `auth.ts`，专门用来放认证相关的接口。

在 `client/src` 下新建文件夹 `pages`，再在里面新建 `Login.tsx`。

在 `client/src/App.tsx`配置 `react-router-dom`

4.工作台

在 `client/src/api` 目录下新建 `dashboard.ts`，调用 GET /api/dashboard 获取统计数据和图表数据，根据文档，接口会返回 `stats` 概览和 `charts` 图表数据

在`client/src/layout` 新建布局组件`MainLayout`。后台系统通常有一个固定的侧边栏、顶部区域和内容区，左边侧边栏 + 顶部导航栏 + 中间内容区+右上角管理账户。

修改 `client/src/App.tsx`，引入 `MainLayout`，并设置嵌套路由

5.课程管理 本质：增删改查 (CRUD)

在 `client/src/api` 目录下新建 `course.ts`，根据`API.md` 文档封装接口

在 `client/src/pages` 目录下新建 `Course.tsx`,编写页面组件

在 `client/src/App.tsx` 中引入这个组件，并接入路由

6.学生管理

在`server/routes/students.js`下补充完善接口，注意到已有代码没有使用单独的关联表，而是直接将选课记录转换为JSON字符串保存在`students`表的`course_id`字段里。
在`client/src/api` 目录下新建 `student.ts`，封装该组件接口。
在 `client/src/pages` 目录下新建 `Student.tsx`，编写页面组件。

在 `client/src/App.tsx` 中导入这个组件，并接入路由

7.学习总结

在 `client/src/index.css` 的最下面，末尾追加markdown样式

在 `client/src/api` 目录下新建 `summary.ts`，根据`API.md` 文档封装接口

在 `client/src/pages` 目录下新建 `Summary.tsx`,编写页面组件

在 `client/src/App.tsx` 中引入这个组件，并接入路由



