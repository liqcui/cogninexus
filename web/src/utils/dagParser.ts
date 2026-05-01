/**
 * DAG Parser - 将Argo Workflows格式转换为ReactFlow格式
 */

export interface ArgoNode {
  id: string;
  name: string;
  displayName?: string;
  type: string;
  templateName?: string;
  phase?: string;
  startedAt?: string;
  finishedAt?: string;
  message?: string;
  children?: string[];
}

export interface ArgoWorkflowStatus {
  nodes?: Record<string, ArgoNode>;
  phase?: string;
}

export interface DAGNode {
  id: string;
  name: string;
  type: string;
  status: string;
  duration?: string;
  startedAt?: string;
  finishedAt?: string;
  message?: string;
}

export interface DAGEdge {
  from: string;
  to: string;
}

export interface DAGData {
  nodes: DAGNode[];
  edges: DAGEdge[];
}

/**
 * 计算持续时间
 */
function calculateDuration(startedAt?: string, finishedAt?: string): string | undefined {
  if (!startedAt) return undefined;

  const start = new Date(startedAt);
  const end = finishedAt ? new Date(finishedAt) : new Date();
  const diff = end.getTime() - start.getTime();

  const seconds = Math.floor(diff / 1000);
  const minutes = Math.floor(seconds / 60);
  const hours = Math.floor(minutes / 60);

  if (hours > 0) {
    return `${hours}h ${minutes % 60}m`;
  } else if (minutes > 0) {
    return `${minutes}m ${seconds % 60}s`;
  } else {
    return `${seconds}s`;
  }
}

/**
 * 推断节点类型
 */
function inferNodeType(templateName?: string, name?: string): string {
  const nameToCheck = (templateName || name || '').toLowerCase();

  if (nameToCheck.includes('benchmark') || nameToCheck.includes('test')) {
    return 'benchmark';
  } else if (nameToCheck.includes('collect') || nameToCheck.includes('gather')) {
    return 'collect';
  } else if (nameToCheck.includes('analyze') || nameToCheck.includes('analysis')) {
    return 'analyze';
  } else if (nameToCheck.includes('report') || nameToCheck.includes('generate')) {
    return 'report';
  }

  return 'default';
}

/**
 * 解析Argo Workflows状态为DAG数据
 */
export function parseArgoWorkflowToDAG(workflowStatus: ArgoWorkflowStatus): DAGData {
  const nodes: DAGNode[] = [];
  const edges: DAGEdge[] = [];

  if (!workflowStatus.nodes) {
    return { nodes, edges };
  }

  // 转换节点
  Object.entries(workflowStatus.nodes).forEach(([id, argoNode]) => {
    // 跳过DAG节点本身，只保留实际的步骤节点
    if (argoNode.type === 'DAG' || argoNode.type === 'Steps') {
      return;
    }

    nodes.push({
      id: argoNode.id,
      name: argoNode.displayName || argoNode.name,
      type: inferNodeType(argoNode.templateName, argoNode.name),
      status: argoNode.phase || 'Pending',
      duration: calculateDuration(argoNode.startedAt, argoNode.finishedAt),
      startedAt: argoNode.startedAt,
      finishedAt: argoNode.finishedAt,
      message: argoNode.message,
    });

    // 从children生成边
    if (argoNode.children && argoNode.children.length > 0) {
      argoNode.children.forEach((childId) => {
        edges.push({
          from: argoNode.id,
          to: childId,
        });
      });
    }
  });

  return { nodes, edges };
}

/**
 * 创建示例DAG数据（用于测试）
 */
export function createSampleDAG(): DAGData {
  return {
    nodes: [
      {
        id: 'step1',
        name: 'Run Benchmark',
        type: 'benchmark',
        status: 'Succeeded',
        duration: '2m 30s',
      },
      {
        id: 'step2',
        name: 'Collect Results',
        type: 'collect',
        status: 'Succeeded',
        duration: '15s',
      },
      {
        id: 'step3',
        name: 'AI Analysis',
        type: 'analyze',
        status: 'Running',
        duration: '45s',
      },
      {
        id: 'step4',
        name: 'Generate Report',
        type: 'report',
        status: 'Pending',
      },
    ],
    edges: [
      { from: 'step1', to: 'step2' },
      { from: 'step2', to: 'step3' },
      { from: 'step3', to: 'step4' },
    ],
  };
}

/**
 * 验证DAG数据结构
 */
export function validateDAGData(data: any): data is DAGData {
  if (!data || typeof data !== 'object') {
    return false;
  }

  if (!Array.isArray(data.nodes) || !Array.isArray(data.edges)) {
    return false;
  }

  // 验证所有节点都有必需的字段
  const nodeIds = new Set(data.nodes.map((n: any) => n.id));

  for (const node of data.nodes) {
    if (!node.id || !node.name || !node.type) {
      return false;
    }
  }

  // 验证所有边的节点都存在
  for (const edge of data.edges) {
    if (!nodeIds.has(edge.from) || !nodeIds.has(edge.to)) {
      return false;
    }
  }

  return true;
}
