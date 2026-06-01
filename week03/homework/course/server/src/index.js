import 'dotenv/config';
import Koa from 'koa';
import Router from '@koa/router';
import cors from '@koa/cors';
import bodyParser from 'koa-bodyparser';
import { initDatabase } from './database/init.js';
import authRoutes from './routes/auth.js';
import dashboardRoutes from './routes/dashboard.js';
import courseRoutes from './routes/courses.js';
import studentRoutes from './routes/students.js';
import summaryRoutes from './routes/summary.js';
import staticRoutes from './routes/static.js';
import serve from 'koa-static';
import path from 'path';
import { fileURLToPath } from 'url';
import historyApiFallback from 'koa2-history-api-fallback';

const app = new Koa();
const router = new Router(); // 只定义一次

initDatabase();

// 修复 __dirname
const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

// 托管前端 dist
app.use(serve(path.join(__dirname, '../../client/dist')));

// 解决 React 路由刷新 404
app.use(historyApiFallback());

// 跨域 + 解析请求体
app.use(cors({ credentials: true }));
app.use(bodyParser());

// 统一错误处理
app.use(async (ctx, next) => {
  try {
    await next();
  } catch (err) {
    const status = err.status || 500;
    ctx.status = status;
    ctx.body = { code: status, msg: err.message || '服务器内部错误', data: null };
    console.error(`[${new Date().toISOString()}] ${err.message}`);
  }
});

// 路由挂载
router.use('/api/auth', authRoutes.routes());
router.use('/api/dashboard', dashboardRoutes.routes());
router.use('/api/courses', courseRoutes.routes());
router.use('/api/students', studentRoutes.routes());
router.use('/api/summary', summaryRoutes.routes());
router.use('/api/static', staticRoutes.routes());

app.use(router.routes());
app.use(router.allowedMethods());

// 启动端口 3000
const PORT = process.env.PORT || 3000;
app.listen(PORT, () => {
  console.log(`✅ 服务端已启动: http://localhost:${PORT}`);
});