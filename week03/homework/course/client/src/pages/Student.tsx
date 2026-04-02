import { useEffect, useState } from 'react';
import { Table, Button, Input, Select, Space, Tag, Popconfirm, Modal, Form, message, Checkbox } from 'antd';
import { SearchOutlined, PlusOutlined } from '@ant-design/icons';
import { getStudents, getClasses, createStudent, updateStudent, deleteStudent, getAllCoursesForSelect } from '../api/student';

const Student = () => {
  const [data, setData] = useState([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(false);
  const [classes, setClasses] = useState<string[]>([]);
  const [courseOptions, setCourseOptions] = useState<{label: string, value: number}[]>([]);
  
  const [queryParams, setQueryParams] = useState({
    page: 1,
    pageSize: 10,
    keyword: '',
    className: undefined,
    status: undefined,
  });

  const [isModalVisible, setIsModalVisible] = useState(false);
  const [editingStudent, setEditingStudent] = useState<any>(null);
  const [form] = Form.useForm();

  useEffect(() => {
    fetchClassesAndCourses();
  }, []);

  useEffect(() => {
    fetchData();
  }, [queryParams]);

  const fetchClassesAndCourses = async () => {
    // 获取班级下拉列表
    const classRes = await getClasses();
    if (classRes.code === 0) setClasses(classRes.data);

    // 获取课程列表供复选框使用
    const courseRes = await getAllCoursesForSelect();
    if (courseRes.code === 0) {
      const options = courseRes.data.list.map((c: any) => ({ label: c.name, value: c.id }));
      setCourseOptions(options);
    }
  };

  const fetchData = async () => {
    setLoading(true);
    try {
      const res = await getStudents(queryParams);
      if (res.code === 0) {
        setData(res.data.list);
        setTotal(res.data.total);
      }
    } finally {
      setLoading(false);
    }
  };

  const handleDelete = async (id: number) => {
    const res = await deleteStudent(id);
    if (res.code === 0) {
      message.success('删除成功');
      fetchData();
    } else {
      message.error(res.msg);
    }
  };

  const openModal = (record?: any) => {
    setEditingStudent(record || null);
    if (record) {
      form.setFieldsValue(record);
    } else {
      form.resetFields();
      form.setFieldsValue({ status: 'active', course_ids: [] });
    }
    setIsModalVisible(true);
  };

  const handleModalOk = async () => {
    try {
      const values = await form.validateFields();
      let res;
      if (editingStudent) {
        res = await updateStudent(editingStudent.id, values);
      } else {
        res = await createStudent(values);
      }
      
      if (res.code === 0) {
        message.success(editingStudent ? '更新成功' : '创建成功');
        setIsModalVisible(false);
        fetchData(); 
      } else {
        message.error(res.msg);
      }
    } catch (error) {
      console.error('Validate Failed:', error);
    }
  };

  const columns: any = [
    { title: '姓名', dataIndex: 'name', key: 'name' },
    { title: '学号', dataIndex: 'student_no', key: 'student_no' },
    { 
      title: '班级', 
      dataIndex: 'class_name', 
      key: 'class_name',
      render: (text: string) => <Tag color="purple">{text}</Tag>
    },
    { 
      title: '联系方式', 
      key: 'contact',
      render: (_: any, record: any) => (
        <div className="text-sm">
          <div>{record.phone}</div>
          <div className="text-gray-400">{record.email}</div>
        </div>
      )
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => (
        <Tag color={status === 'active' ? 'green' : 'default'}>
          {status === 'active' ? '活跃' : '非活跃'}
        </Tag>
      )
    },
    {
      title: '操作',
      key: 'action',
      render: (_: any, record: any) => (
        <Space size="middle">
          <a className="text-blue-500" onClick={() => openModal(record)}>编辑</a>
          <Popconfirm title="确定要删除此学生吗？" onConfirm={() => handleDelete(record.id)}>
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
            placeholder="搜索姓名/学号" 
            prefix={<SearchOutlined className="text-gray-400" />}
            value={queryParams.keyword}
            onChange={e => setQueryParams({ ...queryParams, keyword: e.target.value })}
            onPressEnter={() => setQueryParams({...queryParams, page: 1})}
            className="w-64"
          />
          <Select 
            placeholder="全部班级" 
            allowClear
            className="w-32"
            value={queryParams.className}
            onChange={val => setQueryParams({ ...queryParams, className: val, page: 1 })}
            options={classes.map(c => ({ label: c, value: c }))}
          />
          <Select 
            placeholder="全部状态" 
            allowClear
            className="w-32"
            value={queryParams.status}
            onChange={val => setQueryParams({ ...queryParams, status: val, page: 1 })}
            options={[
              { value: 'active', label: '活跃' },
              { value: 'inactive', label: '非活跃' }
            ]}
          />
          <Button type="primary" onClick={() => setQueryParams({...queryParams, page: 1})}>搜索</Button>
        </Space>
        
        <Button type="primary" icon={<PlusOutlined />} onClick={() => openModal()}>
          新增学生
        </Button>
      </div>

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
        onChange={(pagination) => setQueryParams({ ...queryParams, page: pagination.current || 1, pageSize: pagination.pageSize || 10 })}
      />

      <Modal 
        title={editingStudent ? "编辑学生" : "新增学生"} 
        open={isModalVisible} 
        onOk={handleModalOk} 
        onCancel={() => setIsModalVisible(false)}
        destroyOnClose
        width={600}
      >
        <Form form={form} layout="vertical" className="mt-4">
          <div className="flex gap-4">
            <Form.Item name="name" label="姓名" className="flex-1" rules={[{ required: true, message: '请输入姓名' }]}>
              <Input placeholder="请输入姓名" />
            </Form.Item>
            <Form.Item name="student_no" label="学号" className="flex-1" rules={[{ required: true, message: '请输入学号' }]}>
              <Input placeholder="请输入学号" />
            </Form.Item>
          </div>
          <div className="flex gap-4">
            <Form.Item name="class_name" label="班级" className="flex-1">
              <Input placeholder="例如：前端2401班" />
            </Form.Item>
            <Form.Item name="status" label="状态" className="flex-1">
              <Select options={[
                { value: 'active', label: '活跃' },
                { value: 'inactive', label: '非活跃' }
              ]} />
            </Form.Item>
          </div>
          <div className="flex gap-4">
            <Form.Item name="phone" label="手机号" className="flex-1">
              <Input placeholder="请输入手机号" />
            </Form.Item>
            <Form.Item name="email" label="邮箱" className="flex-1">
              <Input placeholder="请输入邮箱" />
            </Form.Item>
          </div>
          <Form.Item name="course_ids" label="选择课程">
            <Checkbox.Group options={courseOptions} className="grid grid-cols-2 gap-2" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
};

export default Student;