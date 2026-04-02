import request from './request';
import type { ApiResponse } from './auth';

// 获取学习总结内容
export const getSummary = () => {
  return request.get<any, ApiResponse>('/summary');
};