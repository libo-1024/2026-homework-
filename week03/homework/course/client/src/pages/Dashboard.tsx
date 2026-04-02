import { useEffect, useState } from 'react';
import { Card, Row, Col } from 'antd';
import ReactECharts from 'echarts-for-react';
import { getDashboardData } from '../api/dashboard';

const Dashboard = () => {
  const [data, setData] = useState<any>(null);

  useEffect(() => {
    // 组件挂载时拉取数据
    getDashboardData().then((res) => {
      if (res.code === 0) {
        setData(res.data);
      }
    });
  }, []);

  if (!data) return <div className="p-8 text-center text-gray-500">加载中...</div>;

  const { stats, charts } = data;

  // 1. 柱状图：课程选课人数排行
  const barOption = {
    tooltip: { trigger: 'axis' },
    xAxis: { type: 'category', data: charts.enrollment.map((item: any) => item.name), axisLabel: { interval: 0, rotate: 15 } },
    yAxis: { type: 'value' },
    series: [{ data: charts.enrollment.map((item: any) => item.value), type: 'bar', itemStyle: { color: '#93c5fd' }, barWidth: '40%' }]
  };

  // 2. 折线图：近 7 天学习活跃度
  const lineOption = {
    tooltip: { trigger: 'axis' },
    legend: { data: ['学习人数', '学习时长(小时)'] },
    xAxis: { type: 'category', data: charts.activity.map((item: any) => item.label) },
    yAxis: { type: 'value' },
    series: [
      { name: '学习人数', type: 'line', data: charts.activity.map((item: any) => item.students), smooth: true, itemStyle: { color: '#3b82f6' } },
      { name: '学习时长(小时)', type: 'line', data: charts.activity.map((item: any) => item.duration), smooth: true, itemStyle: { color: '#22c55e' } }
    ]
  };

  // 3. 饼图：学生状态分布
  const pieStatusOption = {
    tooltip: { trigger: 'item' },
    legend: { top: 'bottom' },
    series: [{ type: 'pie', radius: '60%', data: charts.statusDist, emphasis: { itemStyle: { shadowBlur: 10, shadowOffsetX: 0, shadowColor: 'rgba(0, 0, 0, 0.5)' } } }]
  };

  // 4. 饼图：课程分类分布
  const pieCategoryOption = {
    tooltip: { trigger: 'item' },
    legend: { top: 'bottom' },
    series: [{ type: 'pie', radius: ['40%', '70%'], data: charts.categoryDist, itemStyle: { borderRadius: 5, borderColor: '#fff', borderWidth: 2 } }]
  };

  // 顶部统计卡片配置
  const statCards = [
    { title: '课程总数', value: stats.totalCourses, sub: `已发布 ${stats.publishedCourses}`, color: 'border-l-blue-500' },
    { title: '学生总数', value: stats.totalStudents, sub: `活跃 ${stats.activeStudents}`, color: 'border-l-purple-500' },
    { title: '课程发布率', value: `${Math.round((stats.publishedCourses / stats.totalCourses) * 100)}%`, color: 'border-l-green-500' },
    { title: '学生活跃率', value: `${Math.round((stats.activeStudents / stats.totalStudents) * 100)}%`, color: 'border-l-orange-500' },
  ];

  return (
    <div className="space-y-6">
      {/* 顶部统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
        {statCards.map((card, idx) => (
          <div key={idx} className={`bg-white p-6 rounded-lg shadow-sm border-l-4 ${card.color} flex flex-col items-center justify-center`}>
            <div className="text-gray-500 mb-2">{card.title}</div>
            <div className="text-3xl font-bold mb-1">{card.value}</div>
            {card.sub && <div className="text-xs text-gray-400">{card.sub}</div>}
          </div>
        ))}
      </div>

      {/* 图表区域 */}
      <Row gutter={[24, 24]}>
        <Col span={12}>
          <Card title="课程选课人数 TOP 8" bordered={false} className="shadow-sm">
            <ReactECharts option={barOption} style={{ height: 300 }} />
          </Card>
        </Col>
        <Col span={12}>
          <Card title="近 7 天学习活跃度" bordered={false} className="shadow-sm">
            <ReactECharts option={lineOption} style={{ height: 300 }} />
          </Card>
        </Col>
        <Col span={12}>
          <Card title="学生状态分布" bordered={false} className="shadow-sm">
            <ReactECharts option={pieStatusOption} style={{ height: 300 }} />
          </Card>
        </Col>
        <Col span={12}>
          <Card title="课程分类分布" bordered={false} className="shadow-sm">
            <ReactECharts option={pieCategoryOption} style={{ height: 300 }} />
          </Card>
        </Col>
      </Row>
    </div>
  );
};

export default Dashboard;