#!/usr/bin/env python3
"""
Report Generator Service - Main Entry Point

生成专业的PDF和HTML格式报告
支持训练结果分析、性能测试、基准测试等多种报告类型
"""

import argparse
import json
import sys
from pathlib import Path
from datetime import datetime

from .pdf_generator import PDFReportGenerator
from .html_generator import HTMLReportGenerator


def load_analysis_data(input_file: str) -> dict:
    """加载分析数据"""
    with open(input_file, 'r', encoding='utf-8') as f:
        return json.load(f)


def generate_reports(args):
    """生成报告"""
    print("="*60)
    print("📊 CogniNexus 报告生成服务")
    print("="*60)
    print()

    # 加载数据
    print(f"📖 读取分析数据: {args.input}")
    data = load_analysis_data(args.input)

    report_type = data.get('analysis_type', 'unknown')
    print(f"📋 报告类型: {report_type}")
    print()

    # 生成HTML报告
    if args.format in ['html', 'both']:
        print("🌐 生成HTML报告...")
        html_gen = HTMLReportGenerator()
        html_output = args.html_output or f"{args.output_dir}/report.html"

        html_gen.generate(data, html_output)
        print(f"✅ HTML报告已生成: {html_output}")
        print()

    # 生成PDF报告
    if args.format in ['pdf', 'both']:
        print("📄 生成PDF报告...")
        pdf_gen = PDFReportGenerator()
        pdf_output = args.pdf_output or f"{args.output_dir}/report.pdf"

        pdf_gen.generate(data, pdf_output)
        print(f"✅ PDF报告已生成: {pdf_output}")
        print()

    print("="*60)
    print("🎉 报告生成完成！")
    print("="*60)


def main():
    parser = argparse.ArgumentParser(
        description='CogniNexus Report Generator - 专业的PDF和HTML报告生成工具'
    )

    parser.add_argument('--input', '-i',
                        required=True,
                        help='输入的分析数据JSON文件')

    parser.add_argument('--output-dir', '-o',
                        default='/output',
                        help='输出目录 (默认: /output)')

    parser.add_argument('--format', '-f',
                        choices=['pdf', 'html', 'both'],
                        default='both',
                        help='报告格式 (默认: both)')

    parser.add_argument('--pdf-output',
                        help='PDF报告输出路径（覆盖默认路径）')

    parser.add_argument('--html-output',
                        help='HTML报告输出路径（覆盖默认路径）')

    parser.add_argument('--template',
                        default='default',
                        choices=['default', 'minimal', 'detailed'],
                        help='报告模板 (默认: default)')

    args = parser.parse_args()

    # 创建输出目录
    Path(args.output_dir).mkdir(parents=True, exist_ok=True)

    try:
        generate_reports(args)
        sys.exit(0)
    except Exception as e:
        print(f"❌ 报告生成失败: {e}", file=sys.stderr)
        import traceback
        traceback.print_exc()
        sys.exit(1)


if __name__ == "__main__":
    main()
