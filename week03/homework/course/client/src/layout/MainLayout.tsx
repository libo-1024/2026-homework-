import { useState } from 'react';
import { Layout, Menu, Dropdown, message } from 'antd'; 
import { 
  DashboardOutlined, 
  BookOutlined, 
  TeamOutlined, 
  FileTextOutlined,
  UserOutlined,
  LogoutOutlined,
  SwapOutlined
} from '@ant-design/icons';
import { Outlet, useNavigate, useLocation } from 'react-router-dom';

const { Header, Sider, Content } = Layout;

const MainLayout = () => {
  const navigate = useNavigate();
  const location = useLocation();
  const [collapsed, setCollapsed] = useState(false);

  // --- 退出与重新登录逻辑 ---
  const handleLogout = () => {
    localStorage.removeItem('token'); // 清除 Token
    message.success('已安全退出登录');
    navigate('/login');
  };

  const handleRelogin = () => {
    localStorage.removeItem('token'); 
    message.info('请使用新账号重新登录');
    navigate('/login');
  };

  // --- 右上角下拉菜单配置 ---
  const userMenuItems = [
    {
      key: 'relogin',
      icon: <SwapOutlined />,
      label: '重新登录',
      onClick: handleRelogin,
    },
    {
      type: 'divider' as const, // 强制断言，避免 TypeScript 报错
    },
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: '退出登录',
      danger: true, 
      onClick: handleLogout,
    },
  ];

  // --- 侧边栏菜单配置 ---
  const menuItems = [
    { key: '/dashboard', icon: <DashboardOutlined />, label: '工作台' },
    { key: '/courses', icon: <BookOutlined />, label: '课程管理' },
    { key: '/students', icon: <TeamOutlined />, label: '学生管理' },
    { key: '/summary', icon: <FileTextOutlined />, label: '学习总结' },
  ];

  return (
    <Layout className="min-h-screen">
      {/* 左侧侧边栏 */}
      <Sider 
        collapsible 
        collapsed={collapsed} 
        onCollapse={(value) => setCollapsed(value)}
        theme="light"
        className="shadow-md z-10"
      >
        <div className="h-16 flex items-center justify-center font-bold text-lg text-ccnu-green border-b border-gray-100 whitespace-nowrap overflow-hidden">
          {!collapsed ? '学习管理平台' : '平台'}
        </div>
        <Menu 
          theme="light" 
          mode="inline" 
          selectedKeys={[location.pathname]} 
          items={menuItems}
          onClick={({ key }) => navigate(key)}
          className="mt-2"
        />
      </Sider>

      <Layout>
        {/* 顶部 Header 更新：强制白底，增加胶囊状按钮样式 */}
        <Header 
          className="flex justify-between items-center shadow-sm z-10"
          style={{ background: '#fff', height: '64px', padding: '0 24px' }}
        >
          <div className="text-xl font-medium text-gray-800 leading-none">
            {menuItems.find(item => item.key === location.pathname)?.label || ''}
          </div>
          
          {/* 管理员下拉菜单 */}
          <Dropdown menu={{ items: userMenuItems }} placement="bottomRight" arrow>
            <div className="cursor-pointer flex items-center gap-2 hover:bg-gray-100 px-3 py-1.5 rounded-full border border-gray-200 transition-all shadow-sm">
              {/* 华师绿主题的头像框 */}
              <div className="bg-ccnu-light w-8 h-8 rounded-full flex items-center justify-center">
                <UserOutlined className="text-ccnu-green" />
              </div>
              <span className="text-gray-800 font-medium tracking-wide">管理员</span>
            </div>
          </Dropdown>
        </Header>

        {/* 主体内容区域 (Outlet 相当于子路由的占位符) */}
        <Content className="m-6 bg-transparent">
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  );
};

export default MainLayout;