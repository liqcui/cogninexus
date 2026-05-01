"""
PDF Report Generator

使用ReportLab生成专业的PDF报告
"""

import io
from datetime import datetime
from typing import Dict, Any, List
from reportlab.lib import colors
from reportlab.lib.pagesizes import A4, letter
from reportlab.lib.styles import getSampleStyleSheet, ParagraphStyle
from reportlab.lib.units import inch, cm
from reportlab.platypus import (
    SimpleDocTemplate, Paragraph, Spacer, Table, TableStyle,
    PageBreak, Image, KeepTogether
)
from reportlab.platypus.flowables import HRFlowable
from reportlab.pdfbase import pdfmetrics
from reportlab.pdfbase.ttfonts import TTFont
from reportlab.lib.enums import TA_CENTER, TA_LEFT, TA_RIGHT
from reportlab.graphics.shapes import Drawing
from reportlab.graphics.charts.piecharts import Pie
from reportlab.graphics.charts.barcharts import VerticalBarChart
import matplotlib.pyplot as plt
import matplotlib
matplotlib.use('Agg')  # 非GUI后端


class PDFReportGenerator:
    """PDF报告生成器"""

    def __init__(self):
        self.pagesize = A4
        self.styles = getSampleStyleSheet()
        self._create_custom_styles()

    def _create_custom_styles(self):
        """创建自定义样式"""
        # 标题样式
        self.styles.add(ParagraphStyle(
            name='CustomTitle',
            parent=self.styles['Heading1'],
            fontSize=24,
            textColor=colors.HexColor('#2c3e50'),
            spaceAfter=30,
            alignment=TA_CENTER,
            fontName='Helvetica-Bold'
        ))

        # 章节标题
        self.styles.add(ParagraphStyle(
            name='SectionTitle',
            parent=self.styles['Heading2'],
            fontSize=16,
            textColor=colors.HexColor('#34495e'),
            spaceBefore=20,
            spaceAfter=12,
            fontName='Helvetica-Bold'
        ))

        # 正文
        self.styles.add(ParagraphStyle(
            name='CustomBody',
            parent=self.styles['Normal'],
            fontSize=11,
            leading=14,
            textColor=colors.HexColor('#2c3e50')
        ))

        # 代码块
        self.styles.add(ParagraphStyle(
            name='Code',
            parent=self.styles['Code'],
            fontSize=9,
            leading=11,
            textColor=colors.HexColor('#ecf0f1'),
            backColor=colors.HexColor('#2c3e50'),
            leftIndent=10,
            rightIndent=10,
            spaceBefore=10,
            spaceAfter=10
        ))

    def _create_header(self, data: Dict[str, Any]) -> List:
        """创建报告头部"""
        elements = []

        # 标题
        title = Paragraph("性能分析报告", self.styles['CustomTitle'])
        elements.append(title)

        # 副标题
        subtitle_text = f"CogniNexus Benchmark Analysis Report"
        subtitle = Paragraph(
            f'<font size="12" color="#7f8c8d">{subtitle_text}</font>',
            self.styles['Normal']
        )
        subtitle.alignment = TA_CENTER
        elements.append(subtitle)
        elements.append(Spacer(1, 0.3*inch))

        # 分隔线
        elements.append(HRFlowable(
            width="100%",
            thickness=2,
            color=colors.HexColor('#3498db'),
            spaceBefore=10,
            spaceAfter=10
        ))

        return elements

    def _create_summary_section(self, data: Dict[str, Any]) -> List:
        """创建摘要部分"""
        elements = []

        # 章节标题
        elements.append(Paragraph("执行摘要", self.styles['SectionTitle']))

        # 创建摘要表格
        score = data.get('performance_score', 0)
        level = data.get('performance_level', 'unknown')
        test_type = data.get('test_type', 'unknown')

        # 获取性能等级颜色
        if score >= 90:
            level_color = colors.HexColor('#27ae60')
        elif score >= 75:
            level_color = colors.HexColor('#3498db')
        elif score >= 60:
            level_color = colors.HexColor('#f39c12')
        else:
            level_color = colors.HexColor('#e74c3c')

        summary_data = [
            ['测试ID', data.get('test_id', 'N/A')],
            ['测试类型', test_type],
            ['分析时间', data.get('analyzed_at', 'N/A')],
            ['综合评分', f"{score:.1f}/100"],
            ['性能等级', level.upper()],
            ['发现问题', f"{data.get('issue_count', 0)}个"],
            ['优化建议', f"{len(data.get('recommendations', []))}条"]
        ]

        table = Table(summary_data, colWidths=[2*inch, 4*inch])
        table.setStyle(TableStyle([
            ('BACKGROUND', (0, 0), (0, -1), colors.HexColor('#ecf0f1')),
            ('TEXTCOLOR', (0, 0), (-1, -1), colors.HexColor('#2c3e50')),
            ('ALIGN', (0, 0), (-1, -1), 'LEFT'),
            ('FONTNAME', (0, 0), (0, -1), 'Helvetica-Bold'),
            ('FONTSIZE', (0, 0), (-1, -1), 10),
            ('BOTTOMPADDING', (0, 0), (-1, -1), 12),
            ('GRID', (0, 0), (-1, -1), 0.5, colors.grey),
        ]))

        elements.append(table)
        elements.append(Spacer(1, 0.3*inch))

        return elements

    def _create_metrics_section(self, data: Dict[str, Any]) -> List:
        """创建性能指标部分"""
        elements = []

        elements.append(Paragraph("性能指标", self.styles['SectionTitle']))

        metrics = data.get('original_metrics', {})
        test_type = data.get('test_type', '')

        metrics_data = [['指标', '数值', '基准比例']]

        if test_type == 'cpu_benchmark':
            metrics_data.extend([
                ['LINPACK性能', f"{metrics.get('linpack_gflops', 0):.2f} GFLOPS",
                 f"{metrics.get('performance_ratios', {}).get('linpack', 0):.2f}x"],
                ['CoreMark得分', f"{metrics.get('coremark_score', 0):.0f}",
                 f"{metrics.get('performance_ratios', {}).get('coremark', 0):.2f}x"],
                ['STREAM带宽', f"{metrics.get('stream_bandwidth_gbps', 0):.2f} GB/s",
                 f"{metrics.get('performance_ratios', {}).get('stream', 0):.2f}x"],
            ])
        elif test_type == 'gpu_benchmark':
            metrics_data.extend([
                ['FP32 GEMM', f"{metrics.get('fp32_tflops', 0):.2f} TFLOPS",
                 f"{metrics.get('performance_ratios', {}).get('fp32', 0):.2f}x"],
                ['FP16 GEMM', f"{metrics.get('fp16_tflops', 0):.2f} TFLOPS",
                 f"{metrics.get('performance_ratios', {}).get('fp16', 0):.2f}x"],
                ['显存带宽', f"{metrics.get('memory_bandwidth_gbps', 0):.2f} GB/s",
                 f"{metrics.get('performance_ratios', {}).get('memory', 0):.2f}x"],
            ])

        table = Table(metrics_data, colWidths=[2.5*inch, 2*inch, 1.5*inch])
        table.setStyle(TableStyle([
            ('BACKGROUND', (0, 0), (-1, 0), colors.HexColor('#3498db')),
            ('TEXTCOLOR', (0, 0), (-1, 0), colors.whitesmoke),
            ('ALIGN', (0, 0), (-1, -1), 'LEFT'),
            ('FONTNAME', (0, 0), (-1, 0), 'Helvetica-Bold'),
            ('FONTSIZE', (0, 0), (-1, 0), 11),
            ('FONTSIZE', (0, 1), (-1, -1), 10),
            ('BOTTOMPADDING', (0, 0), (-1, -1), 8),
            ('GRID', (0, 0), (-1, -1), 0.5, colors.grey),
            ('ROWBACKGROUNDS', (0, 1), (-1, -1), [colors.white, colors.HexColor('#f8f9fa')])
        ]))

        elements.append(table)
        elements.append(Spacer(1, 0.3*inch))

        return elements

    def _create_issues_section(self, data: Dict[str, Any]) -> List:
        """创建问题诊断部分"""
        elements = []

        issues = data.get('issues', [])
        if not issues:
            return elements

        elements.append(Paragraph(
            f"发现的问题 ({len(issues)}个)",
            self.styles['SectionTitle']
        ))

        for i, issue in enumerate(issues, 1):
            severity = issue.get('severity', 'info')
            category = issue.get('category', 'N/A')
            description = issue.get('description', 'N/A')
            impact = issue.get('impact', 'N/A')

            # 严重程度颜色
            severity_colors_map = {
                'critical': colors.HexColor('#e74c3c'),
                'warning': colors.HexColor('#f39c12'),
                'info': colors.HexColor('#3498db')
            }
            severity_color = severity_colors_map.get(severity.lower(), colors.grey)

            # 问题卡片
            issue_data = [
                [f"问题 {i}", severity.upper()],
                ['描述', description],
                ['分类', category],
                ['影响', impact]
            ]

            table = Table(issue_data, colWidths=[1.5*inch, 4.5*inch])
            table.setStyle(TableStyle([
                ('BACKGROUND', (0, 0), (0, 0), colors.HexColor('#ecf0f1')),
                ('BACKGROUND', (1, 0), (1, 0), severity_color),
                ('TEXTCOLOR', (1, 0), (1, 0), colors.whitesmoke),
                ('FONTNAME', (0, 0), (-1, 0), 'Helvetica-Bold'),
                ('FONTNAME', (0, 1), (0, -1), 'Helvetica-Bold'),
                ('ALIGN', (0, 0), (-1, -1), 'LEFT'),
                ('FONTSIZE', (0, 0), (-1, -1), 9),
                ('BOTTOMPADDING', (0, 0), (-1, -1), 8),
                ('GRID', (0, 0), (-1, -1), 0.5, colors.grey),
            ]))

            elements.append(KeepTogether(table))
            elements.append(Spacer(1, 0.15*inch))

        return elements

    def _create_recommendations_section(self, data: Dict[str, Any]) -> List:
        """创建优化建议部分"""
        elements = []

        recommendations = data.get('recommendations', [])
        if not recommendations:
            return elements

        elements.append(PageBreak())
        elements.append(Paragraph(
            f"优化建议 ({len(recommendations)}条)",
            self.styles['SectionTitle']
        ))

        for i, rec in enumerate(recommendations, 1):
            priority = rec.get('priority', 'medium')
            title = rec.get('title', 'N/A')
            description = rec.get('description', 'N/A')
            code_example = rec.get('code_example', '')

            # 优先级颜色
            priority_colors_map = {
                'high': colors.HexColor('#e74c3c'),
                'medium': colors.HexColor('#f39c12'),
                'low': colors.HexColor('#3498db')
            }
            priority_color = priority_colors_map.get(priority.lower(), colors.grey)

            # 建议标题
            rec_title = Paragraph(
                f'<b>{i}. {title}</b> '
                f'<font color="{priority_color.hexval()}">({priority.upper()})</font>',
                self.styles['CustomBody']
            )
            elements.append(rec_title)
            elements.append(Spacer(1, 0.1*inch))

            # 建议描述
            rec_desc = Paragraph(description, self.styles['CustomBody'])
            elements.append(rec_desc)

            # 代码示例
            if code_example:
                elements.append(Spacer(1, 0.1*inch))
                code_para = Paragraph(
                    f'<font face="Courier">{code_example.replace("<", "&lt;").replace(">", "&gt;")}</font>',
                    self.styles['Code']
                )
                elements.append(code_para)

            elements.append(Spacer(1, 0.2*inch))

        return elements

    def _create_ai_analysis_section(self, data: Dict[str, Any]) -> List:
        """创建AI分析部分"""
        elements = []

        llm_analysis = data.get('llm_deep_analysis', '')
        if not llm_analysis:
            return elements

        elements.append(PageBreak())
        elements.append(Paragraph("AI深度分析", self.styles['SectionTitle']))

        # 将Markdown文本转换为段落
        lines = llm_analysis.split('\n')
        for line in lines:
            if line.strip():
                if line.startswith('# '):
                    para = Paragraph(
                        f'<b>{line[2:]}</b>',
                        self.styles['Heading3']
                    )
                elif line.startswith('## '):
                    para = Paragraph(
                        f'<b>{line[3:]}</b>',
                        self.styles['Heading4']
                    )
                else:
                    para = Paragraph(line, self.styles['CustomBody'])
                elements.append(para)
                elements.append(Spacer(1, 0.05*inch))

        return elements

    def _create_footer(self) -> List:
        """创建页脚"""
        elements = []

        elements.append(Spacer(1, 0.5*inch))
        elements.append(HRFlowable(
            width="100%",
            thickness=1,
            color=colors.HexColor('#bdc3c7')
        ))

        footer_text = (
            f'<font size="9" color="#7f8c8d">'
            f'Powered by CogniNexus AI Analysis System | '
            f'Generated at {datetime.now().strftime("%Y-%m-%d %H:%M:%S")}'
            f'</font>'
        )
        footer = Paragraph(footer_text, self.styles['Normal'])
        footer.alignment = TA_CENTER
        elements.append(footer)

        return elements

    def generate(self, data: Dict[str, Any], output_path: str):
        """生成PDF报告"""
        # 创建PDF文档
        doc = SimpleDocTemplate(
            output_path,
            pagesize=self.pagesize,
            rightMargin=72,
            leftMargin=72,
            topMargin=72,
            bottomMargin=72
        )

        # 构建报告内容
        elements = []

        # 1. 头部
        elements.extend(self._create_header(data))

        # 2. 摘要
        elements.extend(self._create_summary_section(data))

        # 3. 性能指标
        elements.extend(self._create_metrics_section(data))

        # 4. 问题诊断
        elements.extend(self._create_issues_section(data))

        # 5. 优化建议
        elements.extend(self._create_recommendations_section(data))

        # 6. AI分析
        elements.extend(self._create_ai_analysis_section(data))

        # 7. 页脚
        elements.extend(self._create_footer())

        # 生成PDF
        doc.build(elements)

        print(f"  页数: {doc.page}")
