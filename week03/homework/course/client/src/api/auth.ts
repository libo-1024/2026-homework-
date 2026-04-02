import request from './request';

// 定义接口返回的通用结构
export interface ApiResponse<T = any> {
  code: number;
  msg: string;
  data: T;
}

// 登录接口
export const login = (data: any) => {
  // 根据文档，调用 POST /api/auth/login
  return request.post<any, ApiResponse>('/auth/login', data);
};