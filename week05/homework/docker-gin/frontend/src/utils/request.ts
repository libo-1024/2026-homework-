// frontend/src/utils/request.ts
// 导入真实存在的 axios 实例/函数
import axios from 'axios';

// 使用 import type 专门导入类型
import type { InternalAxiosRequestConfig, AxiosResponse, AxiosError } from 'axios';
// 1. 创建 Axios 实例
const request = axios.create({
  baseURL: '', // 配合 Vite proxy，使用相对路径
  timeout: 10000, 
});

// 2. 请求拦截器
request.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const token = localStorage.getItem('token');
    if (token && config.headers) {
      config.headers['Authorization'] = `Bearer ${token}`;
    }
    return config;
  },
  (error: AxiosError) => {
    return Promise.reject(error);
  }
);

// 3. 响应拦截器
request.interceptors.response.use(
  (response: AxiosResponse) => {
    // 核心改造：在这里直接 return response.data
    // 这样我们在业务代码里就不需要再写 .data.data 了
    return response.data;
  },
  (error: AxiosError) => {
    if (error.response?.status === 401) {
      console.error('身份验证失败或已过期，请重新登录');
      localStorage.removeItem('token');
      // 可选：跳转到登录页 window.location.href = '/login'
    }
    return Promise.reject(error);
  }
);

// 4. 终极技巧：导出一个带有泛型的通用请求方法
// T 代表后端返回的具体数据类型 (默认是 any)
const http = {
  get<T = any>(url: string, config?: any): Promise<T> {
    return request.get(url, config);
  },
  post<T = any>(url: string, data?: any, config?: any): Promise<T> {
    return request.post(url, data, config);
  },
  delete<T = any>(url: string, config?: any): Promise<T> {
    return request.delete(url, config);
  }
};

export default http;