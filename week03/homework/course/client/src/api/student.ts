import request from './request';
import type { ApiResponse } from './auth';

// 获取学生列表
export const getStudents = (params: any) => {
  return request.get<any, ApiResponse>('/students', { params });
};

// 获取班级列表 (用于筛选和表单)
export const getClasses = () => {
  return request.get<any, ApiResponse>('/students/classes');
};

// 获取全部课程 (用于学生选课复选框，这里把 pageSize 设大一点获取全部)
export const getAllCoursesForSelect = () => {
  return request.get<any, ApiResponse>('/courses', { params: { page: 1, pageSize: 1000 } });
};

// 创建学生
export const createStudent = (data: any) => {
  return request.post<any, ApiResponse>('/students', data);
};

// 更新学生
export const updateStudent = (id: number, data: any) => {
  return request.put<any, ApiResponse>(`/students/${id}`, data);
};

// 删除学生
export const deleteStudent = (id: number) => {
  return request.delete<any, ApiResponse>(`/students/${id}`);
};