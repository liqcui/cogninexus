'use client';

import { Card, Empty, Spin } from 'antd';
import { LineChartOutlined } from '@ant-design/icons';
import ReactEChartsCore from 'echarts-for-react/lib/core';
import * as echarts from 'echarts/core';
import { LineChart } from 'echarts/charts';
import {
  GridComponent,
  TooltipComponent,
  LegendComponent,
  DataZoomComponent,
  MarkLineComponent,
} from 'echarts/components';
import { CanvasRenderer } from 'echarts/renderers';

// Register ECharts components
echarts.use([
  LineChart,
  GridComponent,
  TooltipComponent,
  LegendComponent,
  DataZoomComponent,
  MarkLineComponent,
  CanvasRenderer,
]);

interface IterationData {
  iteration: number;
  timestamp: string;
  metrics: Record<string, number>;
}

interface LoopIterationChartProps {
  data: IterationData[];
  metricKeys?: string[];
  title?: string;
  loading?: boolean;
}

/**
 * Loop Iteration Chart - Iteration trend visualization
 * 迭代趋势图表 - 迭代趋势可视化
 */
export default function LoopIterationChart({
  data,
  metricKeys,
  title = '迭代趋势分析',
  loading = false,
}: LoopIterationChartProps) {
  if (loading) {
    return (
      <Card title={title}>
        <div style={{ textAlign: 'center', padding: 40 }}>
          <Spin size="large" tip="加载图表数据..." />
        </div>
      </Card>
    );
  }

  if (!data || data.length === 0) {
    return (
      <Card title={title}>
        <Empty description="暂无迭代数据" />
      </Card>
    );
  }

  // Extract metric keys from data if not provided
  const keys = metricKeys || Object.keys(data[0]?.metrics || {});

  // Prepare chart data
  const xAxisData = data.map((d) => d.iteration);
  const series = keys.map((key) => ({
    name: key,
    type: 'line',
    smooth: true,
    data: data.map((d) => d.metrics[key] || 0),
    markLine: {
      silent: true,
      lineStyle: {
        color: '#999',
        type: 'dashed',
      },
      data: [
        {
          type: 'average',
          name: '平均值',
        },
      ],
    },
  }));

  const option = {
    tooltip: {
      trigger: 'axis',
      axisPointer: {
        type: 'cross',
        label: {
          backgroundColor: '#6a7985',
        },
      },
      formatter: (params: any) => {
        const iteration = params[0].axisValue;
        const dataPoint = data[params[0].dataIndex];
        let tooltip = `<div style="font-weight: bold; margin-bottom: 8px;">迭代 ${iteration}</div>`;
        tooltip += `<div style="font-size: 12px; color: #999; margin-bottom: 8px;">${new Date(
          dataPoint.timestamp
        ).toLocaleString()}</div>`;

        params.forEach((param: any) => {
          const color = param.color;
          const marker = `<span style="display:inline-block;margin-right:5px;border-radius:50%;width:10px;height:10px;background-color:${color};"></span>`;
          tooltip += `<div>${marker}${param.seriesName}: ${param.value.toFixed(2)}</div>`;
        });

        return tooltip;
      },
    },
    legend: {
      data: keys,
      top: 10,
      right: 10,
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '15%',
      top: '15%',
      containLabel: true,
    },
    dataZoom: [
      {
        type: 'inside',
        start: 0,
        end: 100,
      },
      {
        start: 0,
        end: 100,
        handleIcon:
          'path://M10.7,11.9v-1.3H9.3v1.3c-4.9,0.3-8.8,4.4-8.8,9.4c0,5,3.9,9.1,8.8,9.4v1.3h1.3v-1.3c4.9-0.3,8.8-4.4,8.8-9.4C19.5,16.3,15.6,12.2,10.7,11.9z M13.3,24.4H6.7V23h6.6V24.4z M13.3,19.6H6.7v-1.4h6.6V19.6z',
        handleSize: '80%',
        handleStyle: {
          color: '#fff',
          shadowBlur: 3,
          shadowColor: 'rgba(0, 0, 0, 0.6)',
          shadowOffsetX: 2,
          shadowOffsetY: 2,
        },
      },
    ],
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: xAxisData,
      name: '迭代次数',
      nameLocation: 'middle',
      nameGap: 30,
    },
    yAxis: {
      type: 'value',
      name: '指标值',
      nameLocation: 'middle',
      nameGap: 50,
    },
    series,
  };

  return (
    <Card
      title={
        <span>
          <LineChartOutlined style={{ marginRight: 8 }} />
          {title}
        </span>
      }
    >
      <ReactEChartsCore
        echarts={echarts}
        option={option}
        notMerge={true}
        lazyUpdate={true}
        style={{ height: 400 }}
      />
    </Card>
  );
}
