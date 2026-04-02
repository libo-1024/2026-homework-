import { Form, Input, Button, message } from 'antd';
import { UserOutlined, LockOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { login } from '../api/auth';

const Login = () => {
  const navigate = useNavigate();
  const [messageApi, contextHolder] = message.useMessage();

  const onFinish = async (values: any) => {
    try {
      // 调用登录接口
      const res = await login(values);
      
      // 根据接口文档，code 为 0 表示成功
      if (res.code === 0) {
        messageApi.success('登录成功！');
        // 将 token 存入 localStorage
        localStorage.setItem('token', res.data.token);
        // TODO: 稍后配置好路由后，这里要跳转到工作台
        navigate('/dashboard'); 
      } else {
        messageApi.error(res.msg || '登录失败');
      }
    } catch (error) {
      console.error('Login error:', error);
    }
  };

  return (
    <div className="min-h-screen bg-ccnu-light flex items-center justify-center">
      {contextHolder}
      <div className="bg-white p-8 rounded-lg shadow-md w-96 border border-gray-200">
        <div className="flex flex-col items-center mb-8">
          {/* 这里用一个简单的圆形图标代替头像 */}
          <div className="w-16 h-16 bg-blue-50 rounded-full flex items-center justify-center border-2 border-gray-800 mb-4">
            <UserOutlined className="text-3xl text-gray-700" />
          </div>
          <h1 className="text-2xl font-bold tracking-widest text-gray-800">在线学习管理平台</h1>
        </div>

        <Form
          name="login"
          onFinish={onFinish}
          size="large"
        >
          <Form.Item
            name="username"
            rules={[{ required: true, message: '请输入用户名' }]}
          >
            <Input prefix={<UserOutlined className="text-gray-400" />} placeholder="请输入用户名" />
          </Form.Item>

          <Form.Item
            name="password"
            rules={[{ required: true, message: '请输入密码' }]}
          >
            <Input.Password prefix={<LockOutlined className="text-gray-400" />} placeholder="请输入密码" />
          </Form.Item>

          <Form.Item className="mt-6">
            <Button type="primary" htmlType="submit" className="w-full bg-blue-100 text-gray-800 border-gray-800 hover:!bg-blue-200" style={{ borderColor: '#1f2937', color: '#1f2937'}}>
              登录
            </Button>
          </Form.Item>
        </Form>
        
        <div className="text-center text-gray-400 text-sm mt-4">
          测试账号：admin / admin123
        </div>
      </div>
    </div>
  );
};

export default Login;