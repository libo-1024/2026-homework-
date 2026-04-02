import request from './request';
import type { ApiResponse } from './auth';

// 获取课程列表 (支持分页、搜索、排序)
export const getCourses = (params: any) => {
  return request.get<any, ApiResponse>('/courses', { params });
};

// 获取课程分类列表
export const getCategories = () => {
  return request.get<any, ApiResponse>('/courses/categories');
};

// 创建课程
export const createCourse = (data: any) => {
  return request.post<any, ApiResponse>('/courses', data);
};

// 更新课程
export const updateCourse = (id: number, data: any) => {
  return request.put<any, ApiResponse>(`/courses/${id}`, data);
};

// 删除课程
export const deleteCourse = (id: number) => {
  return request.delete<any, ApiResponse>(`/courses/${id}`);
};

// 切换课程状态 (发布/下架)
export const toggleCourseStatus = (id: number) => {
  return request.patch<any, ApiResponse>(`/courses/${id}/status`);
};