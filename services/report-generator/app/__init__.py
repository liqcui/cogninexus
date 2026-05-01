"""
Report Generator Service

专业的PDF和HTML格式报告生成服务
支持训练结果分析、性能测试、基准测试等多种报告类型
"""

__version__ = "1.0.0"

from .pdf_generator import PDFReportGenerator
from .html_generator import HTMLReportGenerator

__all__ = ['PDFReportGenerator', 'HTMLReportGenerator']
