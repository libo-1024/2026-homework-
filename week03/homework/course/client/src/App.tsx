import React from 'react';
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import Login from './pages/Login';
import MainLayout from './layout/MainLayout';
import Dashboard from './pages/Dashboard';
import Course from './pages/Course';
import Student from './pages/Student';
import Summary from './pages/Summary';
// 简单的路由守卫：判断有没有 token，没有就踢回登录页
const RequireAuth = ({ children }: { children: React.ReactElement }) => {
  const token = localStorage.getItem('token');
  if (!token) {
    return <Navigate to="/login" replace />;
  }
  return children;
};

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<Login />} />
        
        {/* 需要登录才能访问的布局和页面 */}
        <Route path="/" element={<RequireAuth><MainLayout /></RequireAuth>}>
          <Route index element={<Navigate to="/dashboard" replace />} />
          <Route path="dashboard" element={<Dashboard />} />
          
          {/* 这里预留后面要开发的页面路由 */}
          <Route path="courses" element={<Course />} />
          <Route path="students" element={<Student />} />
          <Route path="summary" element={<Summary />} />
        </Route>
      </Routes>
    </BrowserRouter>
  );
}

export default App;