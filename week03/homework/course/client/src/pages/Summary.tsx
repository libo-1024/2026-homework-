import { useEffect, useState } from 'react';
import ReactMarkdown from 'react-markdown';
import { Card, Spin } from 'antd';
import { getSummary } from '../api/summary';

const Summary = () => {
  const [content, setContent] = useState('');
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const fetchSummary = async () => {
      try {
        const res = await getSummary();
        if (res.code === 0) {
          setContent(res.data.content);
        }
      } finally {
        setLoading(false);
      }
    };

    fetchSummary();
  }, []);

  return (
    <div className="bg-white p-6 rounded-lg shadow-sm min-h-[calc(100vh-8rem)]">
      <h2 className="text-xl font-bold mb-6 border-b pb-4">学习总结</h2>
      
      {loading ? (
        <div className="flex justify-center items-center h-64">
          <Spin size="large" />
        </div>
      ) : (
        <Card bordered={false} className="bg-gray-50 shadow-inner rounded-xl">
          {/* 这里应用我们刚才在 index.css 里写的 markdown-body 样式 */}
          <div className="markdown-body">
            <ReactMarkdown>{content}</ReactMarkdown>
          </div>
        </Card>
      )}
    </div>
  );
};

export default Summary;