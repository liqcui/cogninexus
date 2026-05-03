'use client';

import { useEffect, useState } from 'react';
import { Button, Card, Typography } from 'antd';

const { Title, Text, Paragraph } = Typography;

export default function APITestPage() {
  const [result, setResult] = useState<string>('');
  const [loading, setLoading] = useState(false);

  const testAPI = async () => {
    setLoading(true);
    setResult('Testing...');

    try {
      const apiUrl = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';
      const url = `${apiUrl}/api/v1/workflow/atomic-steps`;

      setResult(`Fetching from: ${url}\n\n`);

      const response = await fetch(url);
      const data = await response.json();

      setResult(prev => prev + `✅ Success!\n\nStatus: ${response.status}\nCount: ${data.length}\n\nFirst item:\n${JSON.stringify(data[0], null, 2)}`);
    } catch (error: any) {
      setResult(prev => prev + `❌ Error:\n${error.message}\n\nStack:\n${error.stack}`);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    testAPI();
  }, []);

  return (
    <div style={{ padding: 24 }}>
      <Title level={2}>API 测试页面</Title>
      <Paragraph>测试后端 API 连接</Paragraph>

      <Button onClick={testAPI} loading={loading} type="primary" style={{ marginBottom: 16 }}>
        重新测试
      </Button>

      <Card>
        <pre style={{ whiteSpace: 'pre-wrap', wordBreak: 'break-word' }}>
          {result || '点击按钮测试 API'}
        </pre>
      </Card>

      <Card style={{ marginTop: 16 }}>
        <Title level={4}>环境变量</Title>
        <Text>NEXT_PUBLIC_API_URL: {process.env.NEXT_PUBLIC_API_URL || '(未设置)'}</Text>
      </Card>
    </div>
  );
}
