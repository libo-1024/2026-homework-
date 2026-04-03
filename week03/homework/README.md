# 在线学习管理平台

## 项目基本信息

- 项目名称：在线学习管理平台

- 学校：华中师范大学

- 姓名：李博

- 学号：2023213144

## 开发任务索引

1. `vite`构建前端项目，安装依赖
2. 配置代理，解决跨域问题，实现前后端通信
3. 配置`axios`请求拦截器，每次发请求前带上Token,进行安全验证
4. 页面开发：封装API ->编写页面组件 ->在根组件导入& 配置路由，完成登录页、工作平台、学生管理和课程管理的开发。
5. 打包与后端托管静态资源。用后端 `localhost:3000` 直接访问前端

## 第一阶段 --项目初始化与工具链配置

1.初始化前端 (Client)。在 `course` 目录下使用 `Vite `创建 React + TypeScript 项目。

```bash
npm create vite@latest client -- --template react-ts
cd client
npm install
```

2.安装依赖。

`Ant Design`（UI 组件）`React Router`（路由管理）、`Axios`（网络请求）、`Echarts`（数据可视化）和 `React Markdown`（文本解析），`Tailwindcss`（样式） 

## 第二阶段 前后端联调

1.跨域限制解决。在 `client/vite.config.ts` 中配置代理，把 `/api` 打头的请求全部转发到后端的 3000 端口：伪装成“服务器对服务器”的身份，绕过浏览器检查。

2.创建通用的` Axios` 实例。在 `client/src` 目录下新建一个文件夹 `api`，然后在里面新建 `request.ts`所有的请求统一管理。

2.运行后端。

## 第三阶段 前端页面开发

1.配置 Tailwind CSS，全局应用 Ant Design

2.**登录页**（流程：定义API接口+制作组件+导入根组件+配置路由）

在 `client/src/api` 目录下新建一个 `auth.ts`，专门用来放认证相关的接口。

在 `client/src` 下新建文件夹 `pages`，再在里面新建 `Login.tsx`。

在 `client/src/App.tsx`配置 `react-router-dom`
![image-20260402185046967](./assets/image-20260402185046967.png)

3.**工作台**

在 `client/src/api` 目录下新建 `dashboard.ts`，调用 `GET /api/dashboard `获取统计数据和图表数据，根据文档，接口会返回 `stats` 概览和 `charts` 图表数据

在`client/src/layout` 新建布局组件`MainLayout`。后台系统通常有一个固定的侧边栏、顶部区域和内容区，左边侧边栏 + 顶部导航栏 + 中间内容区+右上角管理账户。

修改 `client/src/App.tsx`，引入 `MainLayout`，并设置嵌套路由

![image-20260402185142646](./assets/image-20260402185142646.png)

4.**课程管理** 本质：增删改查 (CRUD)

在 `client/src/api` 目录下新建 `course.ts`，根据`API.md` 文档封装接口

在 `client/src/pages` 目录下新建 `Course.tsx`,编写页面组件

在 `client/src/App.tsx` 中引入这个组件，并接入路由

![image-20260402185335360](./assets/image-20260402185335360.png)

![image-20260402185358308](./assets/image-20260402185358308.png)

**5.学生管理**

在`server/routes/students.js`下补充完善接口，注意到已有代码没有使用单独的关联表，而是直接将选课记录转换为JSON字符串保存在`students`表的`course_id`字段里。
在`client/src/api` 目录下新建 `student.ts`，封装该组件接口。
在 `client/src/pages` 目录下新建 `Student.tsx`，编写页面组件。

在 `client/src/App.tsx` 中导入这个组件，并接入路由

![image-20260402185435860](./assets/image-20260402185435860.png)

**6.学习总结**

在 `client/src/index.css` 的最下面，末尾追加markdown样式

在 `client/src/api` 目录下新建 `summary.ts`，根据`API.md` 文档封装接口

在 `client/src/pages` 目录下新建 `Summary.tsx`,编写页面组件

在 `client/src/App.tsx` 中引入这个组件，并接入路由

![image-20260402185456039](./assets/image-20260402185456039.png)

## 第四阶段 后端托管前端代码

1. 运行`npm run build`，将浏览器不能识别的代码文件编译压缩为 纯静态文件：`dist`文件夹
2. 托管静态资源。在后端入口文件 用`app.use(serve('../../client/dist'))`托管静态资源，实现访问3000端口进入网页

![image-20260402190334524](./assets/image-20260402190334524.png)

## 核心技术实现

- 代理配置。
  前端运行在：5173，后端运行在：3000。
  前端发请求‘`api/students`，请求先到`Vite `开发服务器 ：5173，看到以`/api`开头，转发至：3000，后端处理完后，结果返回给`vite`,`vite`再返回给前端。                    `    /client/vit.config.ts`

![image-20260402191403401](./assets/image-20260402191403401.png)

- 路由守卫，权限控制。

  没有Token 只能访问登录页 ，管理页面进不去

  `client/App.tsx`

  ![image-20260402193302841](./assets/image-20260402193302841.png)

  ![image-20260402193448780](./assets/image-20260402193448780.png)

- 写页面（以course为例）

  编写封装组件将会调用的接口，根据API.md文档
  <img src="./assets/image-20260402193721133.png" alt="image-20260402193721133"  />

  编写组件

  **`useState`** —— 管理数据、加载状态

  **`useEffect`** —— 查询条件变化时自动请求数据

![image-20260402194126918](./assets/image-20260402194126918.png)

​      在根组件引入子组件，并配置路由

![image-20260402194558032](./assets/image-20260402194558032.png)

- 课程管理和学生管理的数据库操作

​     通过数据库操作指令完成增删改查。

![image-20260402195250707](./assets/image-20260402195250707.png)

![image-20260402195208525](./assets/image-20260402195208525.png)



#### 个人感想

1.充分体会兼容性的重要。 引入的包很多，编写时发现有的包版本太旧会报错or警告，太高也会报错or警告，打破了以往”越新越好“的观念。

2.充分体会到模块化的必要性。上一个作业 把JS/CSS都写在html里，然而这次项目规模大，功能多，不采用模块化根本不利于开发与维护。

### 优化与思考

课程管理：选课信息是存储在学生表里的course_id字段下，这样确实简化了操作，不用再创建课程表。
但实际情况下，学生与课程 是多对多的关系，遇到 某一节课的老师需要获取上这节课的学生名单 这种情况，只能全表扫描，当数据量变大时，性能很差。
应该引入一张关联表`student_course_relation`,存储学生id和课程id，那么就可以利用索引进行关联查询，速度更快。
