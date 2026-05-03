# DAG编辑器功能测试指南

**版本**: 2.0.0
**日期**: 2026-05-05

---

## 🧪 测试准备

### 前置条件
- ✅ workflow-service运行在8081端口
- ✅ Next.js frontend运行在3000端口
- ✅ PostgreSQL数据库可访问(cogninexus)
- ✅ 7个预设步骤已加载

### 访问地址
```
http://localhost:3000/dashboard/workflows
```
点击 **"DAG编辑器"** 标签页

---

## 📝 功能1: 创建自定义步骤

### 测试步骤

1. **打开创建对话框**
   - 在左侧步骤库中，点击右上角 **"Create Step"** 按钮
   - 应该弹出"Create Custom Step"对话框

2. **填写基本信息**
   ```
   Step Name: My Custom Training
   Icon: 🔥 Fire (Training)
   Category: training
   Docker Image: python:3.10
   ```

3. **配置资源**
   ```
   GPU: 1
   CPU: 4
   Memory: 8Gi
   ```

4. **添加参数**
   - 点击"Add Parameter"按钮
   - 添加以下参数:
     ```
     Name: epochs
     Type: int
     Description: Number of training epochs
     Default: 10
     ```

   - 再添加一个:
     ```
     Name: learning_rate
     Type: float
     Description: Learning rate
     Default: 0.001
     ```

5. **提交创建**
   - 点击"Create Step"按钮
   - 应该显示成功消息: "Custom step "My Custom Training" created successfully!"
   - 步骤库应该自动刷新

6. **验证结果**
   - 在步骤库中切换到"Custom"标签
   - 应该看到新创建的"My Custom Training"步骤
   - 步骤应该显示:
     - 🔥 图标
     - "Custom"蓝色标签
     - "GPU" 紫色标签

### 预期结果
- ✅ 对话框正常打开和关闭
- ✅ 表单验证正确(必填字段)
- ✅ 参数可动态添加/删除
- ✅ 创建成功后步骤库刷新
- ✅ 新步骤出现在Custom分类

### 测试API
```bash
# 验证步骤已创建
curl http://localhost:8081/api/v1/workflow/steps | jq '.steps[] | select(.name=="My Custom Training")'
```

---

## 📚 功能2: 加载工作流模板

### 测试步骤

1. **打开模板选择器**
   - 点击toolbar中的 **"Load ▼"** 下拉按钮
   - 选择 **"Load from Template"**
   - 应该打开模板选择对话框

2. **浏览模板**
   - 查看可用的模板列表
   - 每个模板应该显示:
     - 图标(⚡/🧪/🚀)
     - 名称
     - 描述
     - 分类标签
     - 步骤数量

3. **搜索模板**
   - 在搜索框输入"training"
   - 应该只显示包含"training"的模板

4. **选择模板**
   - 点击任意模板卡片
   - 对话框应该关闭
   - DAG画布应该:
     - 清空现有节点
     - 加载模板的节点
     - 自动执行布局
     - 节点按层级排列
   - Workflow名称应该是"模板名称 (copy)"

5. **验证DAG结构**
   - 检查节点是否正确显示
   - 检查连接线是否正确
   - 节点图标是否正确
   - 节点状态为"Pending"

### 预期结果
- ✅ 模板列表正确加载
- ✅ 搜索功能正常
- ✅ 点击模板后DAG正确展示
- ✅ 自动布局美观
- ✅ 可以编辑和保存

### 注意事项
如果后端尚未实现模板API，会显示"No templates available"，这是正常的。

---

## 🔄 功能3: 从Workflow加载DAG

### 测试步骤

1. **创建一个测试workflow**
   - 先在DAG编辑器中拖拽几个步骤
   - 连接它们
   - 输入名称"Test Workflow"
   - 点击"Save & Submit"保存

2. **打开workflow选择器**
   - 清空画布(点击"Clear")
   - 点击toolbar中的 **"Load ▼"** 下拉按钮
   - 选择 **"Load from Workflow"**
   - 应该打开workflow选择对话框

3. **浏览workflows**
   - 查看已创建的workflows列表
   - 每个workflow应该显示:
     - 名称
     - 状态标签(颜色编码)
     - 节点数量
     - 边数量
     - 创建时间

4. **搜索workflow**
   - 在搜索框输入"Test"
   - 应该只显示包含"Test"的workflow

5. **选择workflow**
   - 点击"Test Workflow"卡片
   - 对话框应该关闭
   - DAG画布应该:
     - 加载workflow的DAG结构
     - 自动执行布局
     - 显示所有节点和连接
   - Workflow名称应该是"Test Workflow (copy)"

6. **验证加载正确性**
   - 节点数量正确
   - 连接关系正确
   - 参数配置保留
   - 可以修改和另存

### 预期结果
- ✅ Workflow列表正确显示
- ✅ 状态标签颜色正确
- ✅ DAG结构完整加载
- ✅ 可以修改并另存为新workflow

---

## 🎨 功能4: 增强的可视化

### 测试步骤

1. **节点样式测试**
   - 拖拽一个步骤到画布
   - 检查节点外观:
     - [ ] 圆角卡片(12px)
     - [ ] 渐变背景
     - [ ] 大号圆角图标容器(42x42px)
     - [ ] 清晰的文字和标签
     - [ ] 阴影效果

2. **Hover交互测试**
   - 将鼠标悬停在节点上
   - 应该看到:
     - [ ] 节点轻微上浮(2px)
     - [ ] 阴影增强
     - [ ] 平滑动画过渡

3. **选中状态测试**
   - 点击节点选中
   - 应该看到:
     - [ ] 边框颜色加深
     - [ ] 阴影更明显
     - [ ] 节点配置面板打开

4. **状态颜色测试**
   - Pending节点: 灰色系
   - Running节点: 蓝色系 + 进度条动画
   - Succeeded节点: 绿色系
   - Failed节点: 红色系

5. **连接线测试**
   - 连接两个节点
   - 检查连接线:
     - [ ] 平滑曲线(smoothstep)
     - [ ] 箭头终点标记
     - [ ] 2px线宽
     - [ ] 流动动画

6. **背景和控制**
   - 检查画布背景:
     - [ ] 精细点阵(20px)
     - [ ] 淡灰色点
   - 检查控制按钮(右下角):
     - [ ] 缩放+/-按钮
     - [ ] 适应视图按钮
     - [ ] 位置正确
   - 检查小地图(右下角):
     - [ ] 显示DAG缩略图
     - [ ] 节点按状态着色
     - [ ] 可以导航

7. **自动布局测试**
   - 创建5-10个节点
   - 随意连接
   - 点击"Auto Layout"按钮
   - 应该看到:
     - [ ] 节点自动排列
     - [ ] 层级分明
     - [ ] 间距均匀
     - [ ] 布局美观

### 预期结果
- ✅ 节点样式现代化美观
- ✅ 交互动画流畅自然
- ✅ 状态颜色清晰易识别
- ✅ 整体视觉体验优秀

---

## 🔗 集成测试

### 完整流程测试

**场景: 创建并执行一个完整workflow**

1. **创建自定义数据处理步骤**
   - 使用Create Step创建"Data Augmentation"
   - 配置为preprocessing分类

2. **加载训练模板**
   - 从模板加载"PyTorch Training"

3. **组合workflow**
   - 将自定义数据处理步骤插入到训练前
   - 连接: Data Augmentation → PyTorch Training

4. **配置参数**
   - 点击训练节点
   - 设置epochs=20, learning_rate=0.001

5. **保存执行**
   - 输入workflow名称
   - 点击"Save & Submit"
   - 验证workflow创建成功

6. **重新加载验证**
   - 从workflow列表加载刚创建的workflow
   - 验证DAG结构和参数保留

### 预期结果
- ✅ 整个流程顺畅无阻
- ✅ 数据正确保存和加载
- ✅ UI响应流畅

---

## 🐛 常见问题排查

### 问题1: 步骤库为空
**症状**: 步骤库显示"No steps available"

**排查**:
```bash
# 1. 检查workflow-service
curl http://localhost:8081/health

# 2. 检查步骤API
curl http://localhost:8081/api/v1/workflow/steps

# 3. 检查数据库
psql -h localhost -p 5432 -U postgres -d cogninexus -c "SELECT COUNT(*) FROM workflow_step_definitions;"
```

**解决**: 确保7个预设步骤已加载，运行migration SQL

---

### 问题2: 创建自定义步骤失败
**症状**: 点击Create Step后报错

**排查**:
- 检查浏览器控制台错误
- 检查必填字段是否填写
- 检查JSON字段格式是否正确

**解决**:
- 确保Docker Image格式正确(如: python:3.10)
- 确保JSON字段格式正确(如环境变量)

---

### 问题3: 模板/Workflow列表为空
**症状**: 选择器显示"No templates/workflows available"

**排查**:
```bash
# 检查API
curl http://localhost:8081/api/v1/workflow/templates
curl http://localhost:8081/api/v1/workflows
```

**解决**:
- 模板功能需要后端实现template API
- Workflow需要先创建才能加载

---

### 问题4: 节点样式不正常
**症状**: 节点显示为默认样式，没有美化效果

**排查**:
- 检查浏览器控制台是否有CSS错误
- 检查是否使用了新版StepNode组件

**解决**:
- 确保StepNode.tsx是增强版本
- 清除浏览器缓存重新加载

---

### 问题5: 拖拽不工作
**症状**: 无法从步骤库拖拽步骤到画布

**排查**:
- 检查浏览器控制台错误
- 检查reactFlowInstance是否初始化

**解决**:
- 等待ReactFlow完全加载
- 刷新页面重试

---

## 📊 性能测试

### 节点数量测试
1. 创建10个节点 - 应该流畅
2. 创建20个节点 - 应该流畅
3. 创建50个节点 - 应该可接受
4. 创建100个节点 - 可能有延迟

### 内存使用
- 打开浏览器开发者工具
- 查看Memory标签
- 创建大量节点后检查内存
- 删除节点后内存应释放

---

## ✅ 测试完成清单

### 基础功能
- [ ] 步骤库加载正常
- [ ] 拖拽步骤到画布
- [ ] 连接节点
- [ ] 删除节点和边
- [ ] 自动布局
- [ ] 保存workflow

### 新增功能
- [ ] 创建自定义步骤
- [ ] 自定义步骤出现在库中
- [ ] 加载模板(如果后端支持)
- [ ] 从workflow加载DAG
- [ ] 搜索和过滤

### 视觉效果
- [ ] 节点美观
- [ ] Hover动画
- [ ] 选中高亮
- [ ] 状态颜色
- [ ] 连接线流畅
- [ ] 小地图导航

### 交互体验
- [ ] 响应及时
- [ ] 动画流畅
- [ ] 无卡顿
- [ ] 错误提示清晰

---

## 📝 测试报告模板

```markdown
# DAG编辑器测试报告

**测试日期**: 2026-05-05
**测试人员**: [姓名]
**浏览器**: Chrome/Safari/Firefox [版本]

## 测试结果

### 功能1: 创建自定义步骤
- 状态: ✅ 通过 / ❌ 失败
- 备注: [问题描述]

### 功能2: 加载模板
- 状态: ✅ 通过 / ❌ 失败 / ⚠️  后端未实现
- 备注: [问题描述]

### 功能3: 加载Workflow
- 状态: ✅ 通过 / ❌ 失败
- 备注: [问题描述]

### 功能4: 可视化效果
- 状态: ✅ 通过 / ❌ 失败
- 备注: [问题描述]

## 发现的问题
1. [问题1描述]
2. [问题2描述]

## 建议
1. [建议1]
2. [建议2]
```

---

**测试指南版本**: 1.0
**最后更新**: 2026-05-05
