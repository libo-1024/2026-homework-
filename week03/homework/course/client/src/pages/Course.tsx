import { useEffect, useState } from 'react';
import { Table, Button, Input, Select, Space, Tag, Popconfirm, Modal, Form, InputNumber, message } from 'antd';
import { SearchOutlined, PlusOutlined } from '@ant-design/icons';
import { getCourses, getCategories, createCourse, updateCourse, deleteCourse, toggleCourseStatus } from '../api/course';



const Course = () => {
  // --- 状态管理 ---
  const [data, setData] = useState([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(false);
  const [categories, setCategories] = useState<string[]>([]);
  
  // 查询参数状态
  const [queryParams, setQueryParams] = useState({
    page: 1,
    pageSize: 10,
    keyword: '',
    status: undefined,
    category: undefined,
    sortField: undefined,
    sortOrder: undefined,
  });

  // 弹窗状态
  const [isModalVisible, setIsModalVisible] = useState(false);
  const [editingCourse, setEditingCourse] = useState<any>(null);
  const [form] = Form.useForm();

  // --- 初始化与数据获取 ---
  useEffect(() => {
    fetchCategories();
  }, []);

  useEffect(() => {
    fetchData();
  }, [queryParams]); // 当查询参数变化时自动重新获取数据

  const fetchCategories = async () => {
    const res = await getCategories();
    if (res.code === 0) setCategories(res.data);
  };

  const fetchData = async () => {
    setLoading(true);
    try {
      const res = await getCourses(queryParams);
      if (res.code === 0) {
        setData(res.data.list);
        setTotal(res.data.total);
      }
    } finally {
      setLoading(false);
    }
  };

  // --- 表格交互处理 ---
  const handleTableChange = (pagination: any, _filters: any, sorter: any) => {
    setQueryParams({
      ...queryParams,
      page: pagination.current,
      pageSize: pagination.pageSize,
      // 处理 AntD 排序字段到后端的映射
      sortField: sorter.field,
      sortOrder: sorter.order, 
    });
  };

  const handleDelete = async (id: number) => {
    const res = await deleteCourse(id);
    if (res.code === 0) {
      message.success('删除成功');
      fetchData();
    }
  };

  const handleToggleStatus = async (id: number) => {
    const res = await toggleCourseStatus(id);
    if (res.code === 0) {
      message.success('状态切换成功');
      fetchData();
    }
  };

  // --- 弹窗与表单处理 ---
  const openModal = (record?: any) => {
    setEditingCourse(record || null);
    if (record) {
      form.setFieldsValue(record); // 编辑：回显数据
    } else {
      form.resetFields(); // 新增：清空表单
      form.setFieldsValue({ status: 'draft', lesson_count: 0 }); // 默认值
    }
    setIsModalVisible(true);
  };

  const handleModalOk = async () => {
    try {
      const values = await form.validateFields();
      let res;
      if (editingCourse) {
        res = await updateCourse(editingCourse.id, values);
      } else {
        res = await createCourse(values);
      }
      
      if (res.code === 0) {
        message.success(editingCourse ? '更新成功' : '创建成功');
        setIsModalVisible(false);
        fetchData(); // 刷新表格
      } else {
        message.error(res.msg);
      }
    } catch (error) {
      console.error('Validate Failed:', error);
    }
  };

  // --- 表格列定义 ---
  const columns: any = [
    { title: '课程名称', dataIndex: 'name', key: 'name' },
    { title: '讲师', dataIndex: 'instructor', key: 'instructor' },
    { 
      title: '分类', 
      dataIndex: 'category', 
      key: 'category',
      render: (text: string) => <Tag color="blue">{text}</Tag>
    },
    { title: '课时', dataIndex: 'lesson_count', key: 'lesson_count' },
    { 
      title: '选课人数', 
      dataIndex: 'student_count', 
      key: 'student_count', 
      sorter: true // 开启服务端排序
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => (
        <Tag color={status === 'published' ? 'green' : 'default'}>
          {status === 'published' ? '已发布' : '草稿'}
        </Tag>
      )
    },
    {
      title: '操作',
      key: 'action',
      render: (_: any, record: any) => (
        <Space size="middle">
          <a className="text-blue-500" onClick={() => openModal(record)}>编辑</a>
          <Popconfirm 
            title={`确定要${record.status === 'published' ? '下架' : '发布'}吗？`}
            onConfirm={() => handleToggleStatus(record.id)}
          >
            <a className={record.status === 'published' ? 'text-gray-500' : 'text-green-600'}>
              {record.status === 'published' ? '下架' : '发布'}
            </a>
          </Popconfirm>
          <Popconfirm title="确定要删除此课程吗？" onConfirm={() => handleDelete(record.id)}>
            <a className="text-red-500">删除</a>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <div className="bg-white p-6 rounded-lg shadow-sm">
      {/* 顶部工具栏 */}
      <div className="flex justify-between mb-4">
        <Space>
          <Input 
            placeholder="搜索课程名/讲师" 
            prefix={<SearchOutlined className="text-gray-400" />}
            value={queryParams.keyword}
            onChange={e => setQueryParams({ ...queryParams, keyword: e.target.value })}
            onPressEnter={fetchData} // 回车触发搜索
            className="w-64"
          />
       <Select 
            placeholder="全部状态" 
            allowClear
            className="w-32"
            value={queryParams.status}
            onChange={val => setQueryParams({ ...queryParams, status: val })}
            // 新写法：直接传入 options 数组
            options={[
              { value: 'published', label: '已发布' },
              { value: 'draft', label: '草稿' }
            ]}
          />
          <Select 
            placeholder="全部分类" 
            allowClear
            className="w-32"
            value={queryParams.category}
            onChange={val => setQueryParams({ ...queryParams, category: val })}
            // 新写法：把 categories 字符串数组映射成 { value, label } 格式的数组
            options={categories.map(cat => ({ value: cat, label: cat }))}
          />
          <Button type="primary" onClick={() => setQueryParams({...queryParams, page: 1})}>搜索</Button>
        </Space>
        
        <Button type="primary" icon={<PlusOutlined />} onClick={() => openModal()}>
          新增课程
        </Button>
      </div>

      {/* 数据表格 */}
      <Table 
        columns={columns} 
        dataSource={data} 
        rowKey="id" 
        loading={loading}
        pagination={{ 
          current: queryParams.page, 
          pageSize: queryParams.pageSize, 
          total: total,
          showSizeChanger: true,
          showTotal: (total) => `共 ${total} 条`
        }}
        onChange={handleTableChange}
      />

      {/* 新增/编辑弹窗 */}
      <Modal 
        title={editingCourse ? "编辑课程" : "新增课程"} 
        open={isModalVisible} 
        onOk={handleModalOk} 
        onCancel={() => setIsModalVisible(false)}
  
      >
        <Form form={form} layout="vertical" className="mt-4">
          <Form.Item name="name" label="课程名称" rules={[{ required: true, message: '请输入课程名称' }]}>
            <Input placeholder="请输入课程名称" />
          </Form.Item>
          <Form.Item name="description" label="课程描述">
            <Input.TextArea placeholder="请输入课程描述" rows={3} />
          </Form.Item>
          <div className="flex gap-4">
            <Form.Item name="instructor" label="讲师" className="flex-1" rules={[{ required: true, message: '请输入讲师姓名' }]}>
              <Input placeholder="请输入讲师" />
            </Form.Item>
           <Form.Item name="category" label="分类" className="flex-1" rules={[{ required: true, message: '请选择分类' }]}>
              <Select 
                placeholder="请选择" 
                options={categories.map(cat => ({ value: cat, label: cat }))} 
              />
            </Form.Item>
          </div>
          <div className="flex gap-4">
            <Form.Item name="lesson_count" label="课时数" className="flex-1">
              <InputNumber min={0} className="w-full" />
            </Form.Item>
            <Form.Item name="status" label="状态" className="flex-1">
              <Select 
                options={[
                  { value: 'draft', label: '草稿' },
                  { value: 'published', label: '已发布' }
                ]}
              />
            </Form.Item>          </div>
        </Form>
      </Modal>
    </div>
  );
};

export default Course;