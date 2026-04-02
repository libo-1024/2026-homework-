import axios from 'axios';
import { message } from 'antd';

const request = axios.create({
  baseURL: '/api', // 这里的 /api 会被 Vite 代理转发
  timeout: 5000,
});

// 请求拦截器：自动带上 Token
request.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// 响应拦截器：统一处理错误
request.interceptors.response.use(
  (response) => response.data,
  (error) => {
    if (error.response?.status === 401) {
      message.error('登录已过期，请重新登录');
      // 这里可以写跳转登录页的逻辑
    } else {
      message.error(error.response?.data?.message || '网络请求错误');
    }
    return Promise.reject(error);
  }
);

export default request;