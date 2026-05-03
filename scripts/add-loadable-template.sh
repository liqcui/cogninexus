#!/bin/bash

# 添加可加载的DAG模板示例
# 这个脚本会向workflow-service API添加一个包含DAG结构的模板

set -e

API_URL="${API_URL:-http://localhost:8081}"

echo "╔══════════════════════════════════════════════════════════════════╗"
echo "║         添加可加载的工作流模板                                     ║"
echo "╚══════════════════════════════════════════════════════════════════╝"
echo ""

# 首先获取可用的步骤ID
echo "📝 正在获取可用步骤..."
STEPS=$(curl -s "${API_URL}/api/v1/workflow/steps")

DATA_PREP_ID=$(echo "$STEPS" | jq -r '.steps[] | select(.name=="Data Preprocessing") | .id')
PYTORCH_ID=$(echo "$STEPS" | jq -r '.steps[] | select(.name=="PyTorch Training") | .id')
EVAL_ID=$(echo "$STEPS" | jq -r '.steps[] | select(.name=="Model Evaluation") | .id')

echo "   ✅ Data Preprocessing: $DATA_PREP_ID"
echo "   ✅ PyTorch Training: $PYTORCH_ID"
echo "   ✅ Model Evaluation: $EVAL_ID"
echo ""

if [ -z "$DATA_PREP_ID" ] || [ -z "$PYTORCH_ID" ] || [ -z "$EVAL_ID" ]; then
    echo "❌ 错误: 找不到所需的步骤定义"
    echo "   请确保以下步骤存在："
    echo "   - Data Preprocessing"
    echo "   - PyTorch Training"
    echo "   - Model Evaluation"
    exit 1
fi

# 创建模板JSON（注意：这是一个示例，实际需要通过API创建）
cat > /tmp/loadable-template.json << EOF
{
  "id": "simple-training-pipeline",
  "name": "简单训练流水线",
  "description": "数据准备 → PyTorch训练 → 模型评估",
  "category": "training",
  "dag": {
    "nodes": [
      {
        "id": "node-1",
        "step_def_id": "$DATA_PREP_ID",
        "name": "数据准备",
        "display_name": "准备训练数据",
        "parameters": {
          "dataset": "mnist",
          "batch_size": 32
        },
        "dependencies": []
      },
      {
        "id": "node-2",
        "step_def_id": "$PYTORCH_ID",
        "name": "模型训练",
        "display_name": "PyTorch训练",
        "parameters": {
          "epochs": 10,
          "learning_rate": 0.001
        },
        "dependencies": ["node-1"]
      },
      {
        "id": "node-3",
        "step_def_id": "$EVAL_ID",
        "name": "模型评估",
        "display_name": "评估模型性能",
        "parameters": {
          "metrics": ["accuracy"]
        },
        "dependencies": ["node-2"]
      }
    ],
    "edges": [
      {
        "source": "node-1",
        "target": "node-2"
      },
      {
        "source": "node-2",
        "target": "node-3"
      }
    ]
  }
}
EOF

echo "📄 已生成模板定义: /tmp/loadable-template.json"
echo ""
cat /tmp/loadable-template.json | jq '.'
echo ""

echo "⚠️  注意："
echo "   当前workflow-service的模板来自内存Registry，不支持动态添加。"
echo "   要使这个模板可用，需要："
echo ""
echo "   方法1: 修改后端代码"
echo "   - 编辑 pkg/workflow/template/registry.go"
echo "   - 添加上述模板定义"
echo "   - 重新编译和部署"
echo ""
echo "   方法2: 使用数据库（如果支持）"
echo "   - 在数据库中创建workflow_templates表"
echo "   - 插入上述JSON作为记录"
echo ""
echo "   方法3: 临时测试（最快）"
echo "   - 修改 internal/workflow/api/catalog_handler.go"
echo "   - 在ListAllTemplates()中临时注入测试模板"
echo ""

# 提供SQL版本（如果数据库支持）
cat > /tmp/loadable-template.sql << EOF
-- 在PostgreSQL中创建可加载模板
-- 注意：需要先创建workflow_templates表

INSERT INTO workflow_templates (
  id,
  name,
  description,
  category,
  dag,
  created_at,
  updated_at
) VALUES (
  'simple-training-pipeline',
  '简单训练流水线',
  '数据准备 → PyTorch训练 → 模型评估',
  'training',
  '{
    "nodes": [
      {
        "id": "node-1",
        "step_def_id": "$DATA_PREP_ID",
        "name": "数据准备",
        "display_name": "准备训练数据",
        "parameters": {
          "dataset": "mnist",
          "batch_size": 32
        },
        "dependencies": []
      },
      {
        "id": "node-2",
        "step_def_id": "$PYTORCH_ID",
        "name": "模型训练",
        "display_name": "PyTorch训练",
        "parameters": {
          "epochs": 10,
          "learning_rate": 0.001
        },
        "dependencies": ["node-1"]
      },
      {
        "id": "node-3",
        "step_def_id": "$EVAL_ID",
        "name": "模型评估",
        "display_name": "评估模型性能",
        "parameters": {
          "metrics": ["accuracy"]
        },
        "dependencies": ["node-2"]
      }
    ],
    "edges": [
      {
        "source": "node-1",
        "target": "node-2"
      },
      {
        "source": "node-2",
        "target": "node-3"
      }
    ]
  }'::jsonb,
  NOW(),
  NOW()
)
ON CONFLICT (id) DO UPDATE SET
  dag = EXCLUDED.dag,
  updated_at = NOW();
EOF

echo "📄 已生成SQL版本: /tmp/loadable-template.sql"
echo ""
echo "✅ 完成！"
echo ""
echo "下一步："
echo "1. 选择上述方法之一"
echo "2. 重启workflow-service（如果修改了代码）"
echo "3. 在DAG编辑器中测试'从模板加载'功能"
