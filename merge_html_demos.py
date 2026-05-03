#!/usr/bin/env python3
"""
合并 COGNINEXUS_DEMO.html 和 COGNINEXUS_AI_DEMO.html
将AI功能页面集成到主DEMO中
"""

import re

# 读取文件
with open('/Users/liqcui/goproject/github.com/liqcui/cogninexus/COGNINEXUS_DEMO.html', 'r', encoding='utf-8') as f:
    main_demo = f.read()

with open('/Users/liqcui/goproject/github.com/liqcui/cogninexus/COGNINEXUS_AI_DEMO.html', 'r', encoding='utf-8') as f:
    ai_demo = f.read()

# 提取AI DEMO的CSS样式（AI相关部分）
# 查找从 /* AI Input Area */ 到 style 结束标签之前的所有CSS
ai_css_match = re.search(r'/\* AI Input Area \*/.*?(?=\s*</style>)', ai_demo, re.DOTALL)
ai_css = ai_css_match.group(0) if ai_css_match else ''

# 提取AI页面的HTML内容
# 提取 id="ai-creator" 到 id="template-library" 结束的所有页面
ai_pages_pattern = r'(<div id="ai-creator".*?</div>\s*</div>\s*</div>)\s*<!-- Template Library'
ai_pages_match = re.search(ai_pages_pattern, ai_demo, re.DOTALL)

if not ai_pages_match:
    # 尝试更宽松的匹配
    ai_pages_match = re.search(r'<!-- AI Creator Page -->.*?<!-- Template Library Page -->', ai_demo, re.DOTALL)

ai_pages = ai_pages_match.group(0) if ai_pages_match else ''

# 提取模板库页面
template_lib_pattern = r'<!-- Template Library Page -->.*?(?=\s*</div>\s*<!-- End Main Container -->|$)'
template_lib_match = re.search(template_lib_pattern, ai_demo, re.DOTALL)
template_lib = template_lib_match.group(0) if template_lib_match else ''

# 提取AI相关的JavaScript函数
# 查找所有AI相关函数
ai_js_functions = []

# generateWorkflow 函数
generate_wf_match = re.search(r'function generateWorkflow\(\).*?(?=\n\s*function |\n\s*</script>)', ai_demo, re.DOTALL)
if generate_wf_match:
    ai_js_functions.append(generate_wf_match.group(0))

# sendChatMessage 函数
send_chat_match = re.search(r'function sendChatMessage\(\).*?(?=\n\s*function |\n\s*</script>)', ai_demo, re.DOTALL)
if send_chat_match:
    ai_js_functions.append(send_chat_match.group(0))

# fillExample 函数
fill_ex_match = re.search(r'function fillExample\(.*?\).*?(?=\n\s*function |\n\s*</script>)', ai_demo, re.DOTALL)
if fill_ex_match:
    ai_js_functions.append(fill_ex_match.group(0))

# analyzeResults 函数
analyze_match = re.search(r'function analyzeResults\(\).*?(?=\n\s*function |\n\s*</script>)', ai_demo, re.DOTALL)
if analyze_match:
    ai_js_functions.append(analyze_match.group(0))

# 在主DEMO的</style>标签前插入AI CSS
main_demo = main_demo.replace('</style>', f'\n        {ai_css}\n    </style>')

# 在导航栏中添加AI功能选项
# 找到 ai-gateway 后面插入
nav_insertion = '''
            <div class="nav-item" onclick="showPage('ai-creator')">✨ AI创建</div>
            <div class="nav-item" onclick="showPage('ai-chat')">💬 AI交互</div>
            <div class="nav-item" onclick="showPage('ai-analyzer')">📊 AI分析</div>
            <div class="nav-item" onclick="showPage('template-library')">📚 模板库</div>'''

# 替换 architecture 前面插入AI导航
main_demo = main_demo.replace(
    '<div class="nav-item" onclick="showPage(\'architecture\')">🏗️ 架构设计</div>',
    nav_insertion + '\n            <div class="nav-item" onclick="showPage(\'architecture\')">🏗️ 架构设计</div>'
)

# 在主容器末尾、JavaScript之前插入AI页面
# 找到最后一个页面div的结束位置
last_page_pattern = r'(</div>\s*<!-- End [^>]+ Page -->)\s*(</div>\s*<!-- End Main Container -->|<script>)'
def insert_ai_pages(match):
    return match.group(1) + '\n\n' + ai_pages + '\n' + template_lib + '\n' + match.group(2)

main_demo = re.sub(last_page_pattern, insert_ai_pages, main_demo)

# 在 showPage 函数之前插入AI相关JavaScript函数
ai_js_block = '\n\n        // ===== AI功能函数 =====\n        ' + '\n\n        '.join(ai_js_functions)

# 在 function showPage 之前插入
main_demo = main_demo.replace('        function showPage(', ai_js_block + '\n\n        function showPage(')

# 保存合并后的文件
output_path = '/Users/liqcui/goproject/github.com/liqcui/cogninexus/COGNINEXUS_INTEGRATED_DEMO.html'
with open(output_path, 'w', encoding='utf-8') as f:
    f.write(main_demo)

print(f"✅ 合并完成！")
print(f"📄 输出文件: {output_path}")
print(f"📊 文件大小: {len(main_demo)} 字符")
print(f"🎨 已添加 AI CSS 样式")
print(f"📋 已添加 4 个 AI 导航选项")
print(f"📄 已添加 AI 页面内容")
print(f"⚙️ 已添加 AI JavaScript 函数")
