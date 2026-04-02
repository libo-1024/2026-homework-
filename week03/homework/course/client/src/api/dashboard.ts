import request from './request';
import type { ApiResponse } from './auth'; // 复用之前定义的通用响应格式

// 调用 GET /api/dashboard 获取统计数据和图表数据
export const getDashboardData = () => {
  return request.get<any, ApiResponse>('/dashboard');
};