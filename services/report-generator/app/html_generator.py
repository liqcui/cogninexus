"""
HTML Report Generator

生成响应式、交互式的HTML报告
"""

import json
from datetime import datetime
from pathlib import Path
from typing import Dict, Any, List
from jinja2 import Environment, FileSystemLoader, select_autoescape
import markdown
from pygments import highlight
from pygments.lexers import PythonLexer, get_lexer_by_name
from pygments.formatters import HtmlFormatter


class HTMLReportGenerator:
    """HTML报告生成器"""

    def __init__(self):
        # 设置Jinja2模板环境
        template_dir = Path(__file__).parent.parent / 'templates'
        self.env = Environment(
            loader=FileSystemLoader(str(template_dir)),
            autoescape=select_autoescape(['html', 'xml'])
        )

        # 注册自定义过滤器
        self.env.filters['markdown'] = self.markdown_filter
        self.env.filters['highlight_code'] = self.highlight_code_filter
        self.env.filters['format_number'] = self.format_number_filter
        self.env.filters['format_datetime'] = self.format_datetime_filter

    @staticmethod
    def markdown_filter(text: str) -> str:
        """Markdown转HTML过滤器"""
        return markdown.markdown(text, extensions=['extra', 'codehilite'])

    @staticmethod
    def highlight_code_filter(code: str, language: str = 'python') -> str:
        """代码高亮过滤器"""
        try:
            lexer = get_lexer_by_name(language)
            formatter = HtmlFormatter(style='monokai', noclasses=True)
            return highlight(code, lexer, formatter)
        except:
            return f'<pre><code>{code}</code></pre>'

    @staticmethod
    def format_number_filter(value: float, precision: int = 2) -> str:
        """数字格式化过滤器"""
        if value is None:
            return 'N/A'
        return f"{value:.{precision}f}"

    @staticmethod
    def format_datetime_filter(value: str) -> str:
        """时间格式化过滤器"""
        try:
            dt = datetime.fromisoformat(value.replace('Z', '+00:00'))
            return dt.strftime('%Y-%m-%d %H:%M:%S')
        except:
            return value

    def get_performance_color(self, score: float) -> str:
        """根据评分获取颜色"""
        if score >= 90:
            return '#27ae60'  # 绿色
        elif score >= 75:
            return '#3498db'  # 蓝色
        elif score >= 60:
            return '#f39c12'  # 橙色
        else:
            return '#e74c3c'  # 红色

    def get_severity_color(self, severity: str) -> str:
        """根据严重程度获取颜色"""
        severity_map = {
            'critical': '#e74c3c',
            'warning': '#f39c12',
            'info': '#3498db'
        }
        return severity_map.get(severity.lower(), '#95a5a6')

    def get_priority_color(self, priority: str) -> str:
        """根据优先级获取颜色"""
        priority_map = {
            'high': '#e74c3c',
            'medium': '#f39c12',
            'low': '#3498db'
        }
        return priority_map.get(priority.lower(), '#95a5a6')

    def prepare_chart_data(self, data: Dict[str, Any]) -> Dict[str, Any]:
        """准备图表数据"""
        chart_data = {}

        # 性能指标雷达图数据
        metrics = data.get('original_metrics', {})
        performance_ratios = metrics.get('performance_ratios', {})

        if performance_ratios:
            chart_data['performance_radar'] = {
                'labels': list(performance_ratios.keys()),
                'values': [v * 100 if v else 0 for v in performance_ratios.values()]
            }

        # 问题分布饼图
        issues = data.get('issues', [])
        severity_count = {'critical': 0, 'warning': 0, 'info': 0}
        for issue in issues:
            severity = issue.get('severity', 'info').lower()
            severity_count[severity] = severity_count.get(severity, 0) + 1

        chart_data['issue_distribution'] = severity_count

        return chart_data

    def generate(self, data: Dict[str, Any], output_path: str):
        """生成HTML报告"""
        # 准备模板数据
        template_data = {
            'report': data,
            'generated_at': datetime.now().strftime('%Y-%m-%d %H:%M:%S'),
            'performance_color': self.get_performance_color(
                data.get('performance_score', 0)
            ),
            'chart_data': self.prepare_chart_data(data),
            'has_issues': len(data.get('issues', [])) > 0,
            'has_recommendations': len(data.get('recommendations', [])) > 0,
            'severity_colors': {
                'critical': self.get_severity_color('critical'),
                'warning': self.get_severity_color('warning'),
                'info': self.get_severity_color('info')
            },
            'priority_colors': {
                'high': self.get_priority_color('high'),
                'medium': self.get_priority_color('medium'),
                'low': self.get_priority_color('low')
            }
        }

        # 渲染模板
        template = self.env.get_template('report.html')
        html_content = template.render(**template_data)

        # 写入文件
        with open(output_path, 'w', encoding='utf-8') as f:
            f.write(html_content)

        print(f"  文件大小: {len(html_content) / 1024:.1f} KB")
