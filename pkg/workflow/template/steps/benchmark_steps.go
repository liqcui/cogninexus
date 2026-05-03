package steps

import (
	"time"

	"github.com/liqcui/cogninexus/pkg/workflow/template"
)

// RegisterBenchmarkSteps 注册基准测试相关的原子步骤
func RegisterBenchmarkSteps() error {
	steps := []*template.AtomicStep{
		createGPUComputeBenchmarkStep(),
		createGPUMemoryBenchmarkStep(),
		createGPUCommBenchmarkStep(),
		createCPUBenchmarkStep(),
		createMemoryBenchmarkStep(),
		createDiskIOBenchmarkStep(),
		createNetworkBenchmarkStep(),
	}

	for _, step := range steps {
		if err := template.RegisterAtomicStep(step); err != nil {
			return err
		}
	}
	return nil
}

// createGPUComputeBenchmarkStep GPU计算性能测试
func createGPUComputeBenchmarkStep() *template.AtomicStep {
	return &template.AtomicStep{
		ID:          "gpu-compute-benchmark",
		Name:        "gpu-compute-benchmark",
		DisplayName: "GPU计算性能测试",
		Category:    "benchmark",
		Description: "使用CUDA矩阵乘法测试GPU计算性能（GFLOPS）",
		Version:     "v1.0.0",
		Author:      "CogniNexus Platform",
		Tags:        []string{"gpu", "benchmark", "cuda", "compute"},

		Container: template.ContainerTemplate{
			Image:   "nvidia/cuda:11.8.0-devel-ubuntu22.04",
			Command: []string{"bash", "-c"},
			Args: []string{`
set -e
echo "🚀 GPU Compute Benchmark Starting..."

# 检查GPU
nvidia-smi

# 创建CUDA矩阵乘法测试程序
cat > /tmp/matmul_bench.cu << 'CUDA_EOF'
#include <cuda_runtime.h>
#include <cublas_v2.h>
#include <stdio.h>
#include <stdlib.h>
#include <time.h>

#define CHECK_CUDA(call) { \
    cudaError_t err = call; \
    if (err != cudaSuccess) { \
        fprintf(stderr, "CUDA Error: %s (line %d)\n", cudaGetErrorString(err), __LINE__); \
        exit(1); \
    } \
}

#define CHECK_CUBLAS(call) { \
    cublasStatus_t stat = call; \
    if (stat != CUBLAS_STATUS_SUCCESS) { \
        fprintf(stderr, "cuBLAS Error (line %d)\n", __LINE__); \
        exit(1); \
    } \
}

int main(int argc, char** argv) {
    int matrix_size = argc > 1 ? atoi(argv[1]) : 4096;
    int iterations = argc > 2 ? atoi(argv[2]) : 100;

    printf("Matrix size: %d x %d\n", matrix_size, matrix_size);
    printf("Iterations: %d\n", iterations);

    // 分配内存
    size_t bytes = matrix_size * matrix_size * sizeof(float);
    float *d_A, *d_B, *d_C;
    CHECK_CUDA(cudaMalloc(&d_A, bytes));
    CHECK_CUDA(cudaMalloc(&d_B, bytes));
    CHECK_CUDA(cudaMalloc(&d_C, bytes));

    // 初始化数据
    CHECK_CUDA(cudaMemset(d_A, 1, bytes));
    CHECK_CUDA(cudaMemset(d_B, 1, bytes));

    // 创建cuBLAS句柄
    cublasHandle_t handle;
    CHECK_CUBLAS(cublasCreate(&handle));

    const float alpha = 1.0f;
    const float beta = 0.0f;

    // Warmup
    CHECK_CUBLAS(cublasSgemm(handle, CUBLAS_OP_N, CUBLAS_OP_N,
                            matrix_size, matrix_size, matrix_size,
                            &alpha, d_A, matrix_size,
                            d_B, matrix_size, &beta,
                            d_C, matrix_size));
    CHECK_CUDA(cudaDeviceSynchronize());

    // Benchmark
    struct timespec start, end;
    clock_gettime(CLOCK_MONOTONIC, &start);

    for (int i = 0; i < iterations; i++) {
        CHECK_CUBLAS(cublasSgemm(handle, CUBLAS_OP_N, CUBLAS_OP_N,
                                matrix_size, matrix_size, matrix_size,
                                &alpha, d_A, matrix_size,
                                d_B, matrix_size, &beta,
                                d_C, matrix_size));
    }
    CHECK_CUDA(cudaDeviceSynchronize());

    clock_gettime(CLOCK_MONOTONIC, &end);

    double elapsed = (end.tv_sec - start.tv_sec) + (end.tv_nsec - start.tv_nsec) / 1e9;
    double gflops = (2.0 * matrix_size * matrix_size * matrix_size * iterations) / (elapsed * 1e9);

    printf("Elapsed time: %.4f seconds\n", elapsed);
    printf("Performance: %.2f GFLOPS\n", gflops);

    // 输出JSON结果
    printf("\n{\"matrix_size\": %d, \"iterations\": %d, \"elapsed_seconds\": %.4f, \"gflops\": %.2f}\n",
           matrix_size, iterations, elapsed, gflops);

    // 清理
    CHECK_CUBLAS(cublasDestroy(handle));
    CHECK_CUDA(cudaFree(d_A));
    CHECK_CUDA(cudaFree(d_B));
    CHECK_CUDA(cudaFree(d_C));

    return 0;
}
CUDA_EOF

# 编译
echo "🔨 Compiling CUDA program..."
nvcc -O3 -lcublas /tmp/matmul_bench.cu -o /tmp/matmul_bench

# 运行测试
echo "⚡ Running GPU compute benchmark..."
MATRIX_SIZE=${MATRIX_SIZE:-4096}
ITERATIONS=${ITERATIONS:-100}

/tmp/matmul_bench $MATRIX_SIZE $ITERATIONS | tee /tmp/bench_output.txt

# 提取JSON结果
grep -o '{.*}' /tmp/bench_output.txt > /results/gpu_compute_results.json

echo "✅ GPU compute benchmark completed"
cat /results/gpu_compute_results.json
			`},
			Env: []template.EnvVar{
				{Name: "MATRIX_SIZE", Value: "{{inputs.parameters.matrix_size}}"},
				{Name: "ITERATIONS", Value: "{{inputs.parameters.iterations}}"},
			},
			VolumeMounts: []template.VolumeMount{
				{Name: "results", MountPath: "/results"},
			},
		},

		Inputs: template.StepInputs{
			Parameters: []template.ParameterInput{
				{
					Name:         "matrix_size",
					DisplayName:  "矩阵大小",
					Description:  "矩阵维度（N x N）",
					Required:     false,
					DefaultValue: 4096,
					Type:         "number",
				},
				{
					Name:         "iterations",
					DisplayName:  "迭代次数",
					Description:  "测试迭代次数",
					Required:     false,
					DefaultValue: 100,
					Type:         "number",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name:        "benchmark-results",
					DisplayName: "测试结果",
					Description: "GPU计算性能测试结果（JSON格式）",
					Path:        "/results/gpu_compute_results.json",
					S3: &template.S3Artifact{
						Key: "{{workflow.name}}/gpu_compute_results.json",
					},
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				CPU:    "2",
				Memory: "4Gi",
				GPU:    "1",
			},
			Limits: template.ResourceSpec{
				CPU:    "4",
				Memory: "8Gi",
				GPU:    "1",
			},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "⚡",
			Color: "#f5222d",
		},

		GPURequired:              true,
		PrivilegedRequired:       false,
		EstimatedDurationMinutes: 15,
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}
}

// createGPUMemoryBenchmarkStep GPU内存带宽测试
func createGPUMemoryBenchmarkStep() *template.AtomicStep {
	return &template.AtomicStep{
		ID:          "gpu-memory-benchmark",
		Name:        "gpu-memory-benchmark",
		DisplayName: "GPU内存带宽测试",
		Category:    "benchmark",
		Description: "测试GPU内存带宽（Host-Device, Device-Device）",
		Version:     "v1.0.0",
		Author:      "CogniNexus Platform",
		Tags:        []string{"gpu", "benchmark", "memory", "bandwidth"},

		Container: template.ContainerTemplate{
			Image:   "nvidia/cuda:11.8.0-devel-ubuntu22.04",
			Command: []string{"bash", "-c"},
			Args: []string{`
set -e
echo "💾 GPU Memory Bandwidth Benchmark Starting..."

nvidia-smi

# 创建内存带宽测试程序
cat > /tmp/mem_bench.cu << 'CUDA_EOF'
#include <cuda_runtime.h>
#include <stdio.h>
#include <stdlib.h>

#define CHECK_CUDA(call) { \
    cudaError_t err = call; \
    if (err != cudaSuccess) { \
        fprintf(stderr, "CUDA Error: %s\n", cudaGetErrorString(err)); \
        exit(1); \
    } \
}

double benchmark_h2d(size_t bytes, int iterations) {
    float *h_data = (float*)malloc(bytes);
    float *d_data;
    CHECK_CUDA(cudaMalloc(&d_data, bytes));

    cudaEvent_t start, stop;
    CHECK_CUDA(cudaEventCreate(&start));
    CHECK_CUDA(cudaEventCreate(&stop));

    CHECK_CUDA(cudaEventRecord(start));
    for (int i = 0; i < iterations; i++) {
        CHECK_CUDA(cudaMemcpy(d_data, h_data, bytes, cudaMemcpyHostToDevice));
    }
    CHECK_CUDA(cudaEventRecord(stop));
    CHECK_CUDA(cudaEventSynchronize(stop));

    float milliseconds = 0;
    CHECK_CUDA(cudaEventElapsedTime(&milliseconds, start, stop));

    free(h_data);
    CHECK_CUDA(cudaFree(d_data));

    return (bytes * iterations) / (milliseconds / 1000.0) / 1e9; // GB/s
}

double benchmark_d2h(size_t bytes, int iterations) {
    float *h_data = (float*)malloc(bytes);
    float *d_data;
    CHECK_CUDA(cudaMalloc(&d_data, bytes));

    cudaEvent_t start, stop;
    CHECK_CUDA(cudaEventCreate(&start));
    CHECK_CUDA(cudaEventCreate(&stop));

    CHECK_CUDA(cudaEventRecord(start));
    for (int i = 0; i < iterations; i++) {
        CHECK_CUDA(cudaMemcpy(h_data, d_data, bytes, cudaMemcpyDeviceToHost));
    }
    CHECK_CUDA(cudaEventRecord(stop));
    CHECK_CUDA(cudaEventSynchronize(stop));

    float milliseconds = 0;
    CHECK_CUDA(cudaEventElapsedTime(&milliseconds, start, stop));

    free(h_data);
    CHECK_CUDA(cudaFree(d_data));

    return (bytes * iterations) / (milliseconds / 1000.0) / 1e9; // GB/s
}

double benchmark_d2d(size_t bytes, int iterations) {
    float *d_src, *d_dst;
    CHECK_CUDA(cudaMalloc(&d_src, bytes));
    CHECK_CUDA(cudaMalloc(&d_dst, bytes));

    cudaEvent_t start, stop;
    CHECK_CUDA(cudaEventCreate(&start));
    CHECK_CUDA(cudaEventCreate(&stop));

    CHECK_CUDA(cudaEventRecord(start));
    for (int i = 0; i < iterations; i++) {
        CHECK_CUDA(cudaMemcpy(d_dst, d_src, bytes, cudaMemcpyDeviceToDevice));
    }
    CHECK_CUDA(cudaEventRecord(stop));
    CHECK_CUDA(cudaEventSynchronize(stop));

    float milliseconds = 0;
    CHECK_CUDA(cudaEventElapsedTime(&milliseconds, start, stop));

    CHECK_CUDA(cudaFree(d_src));
    CHECK_CUDA(cudaFree(d_dst));

    return (bytes * iterations) / (milliseconds / 1000.0) / 1e9; // GB/s
}

int main(int argc, char** argv) {
    size_t size_mb = argc > 1 ? atoi(argv[1]) : 256;
    int iterations = argc > 2 ? atoi(argv[2]) : 100;

    size_t bytes = size_mb * 1024 * 1024;

    printf("Transfer size: %zu MB\n", size_mb);
    printf("Iterations: %d\n", iterations);

    double h2d_bw = benchmark_h2d(bytes, iterations);
    double d2h_bw = benchmark_d2h(bytes, iterations);
    double d2d_bw = benchmark_d2d(bytes, iterations);

    printf("\nResults:\n");
    printf("Host to Device: %.2f GB/s\n", h2d_bw);
    printf("Device to Host: %.2f GB/s\n", d2h_bw);
    printf("Device to Device: %.2f GB/s\n", d2d_bw);

    printf("\n{\"size_mb\": %zu, \"iterations\": %d, \"h2d_gb_s\": %.2f, \"d2h_gb_s\": %.2f, \"d2d_gb_s\": %.2f}\n",
           size_mb, iterations, h2d_bw, d2h_bw, d2d_bw);

    return 0;
}
CUDA_EOF

echo "🔨 Compiling memory benchmark..."
nvcc -O3 /tmp/mem_bench.cu -o /tmp/mem_bench

echo "⚡ Running memory bandwidth tests..."
SIZE_MB=${SIZE_MB:-256}
ITERATIONS=${ITERATIONS:-100}

/tmp/mem_bench $SIZE_MB $ITERATIONS | tee /tmp/mem_output.txt

grep -o '{.*}' /tmp/mem_output.txt > /results/gpu_memory_results.json

echo "✅ GPU memory benchmark completed"
cat /results/gpu_memory_results.json
			`},
			Env: []template.EnvVar{
				{Name: "SIZE_MB", Value: "{{inputs.parameters.transfer_size_mb}}"},
				{Name: "ITERATIONS", Value: "{{inputs.parameters.iterations}}"},
			},
			VolumeMounts: []template.VolumeMount{
				{Name: "results", MountPath: "/results"},
			},
		},

		Inputs: template.StepInputs{
			Parameters: []template.ParameterInput{
				{
					Name:         "transfer_size_mb",
					DisplayName:  "传输大小(MB)",
					Description:  "每次传输的数据大小",
					Required:     false,
					DefaultValue: 256,
					Type:         "number",
				},
				{
					Name:         "iterations",
					DisplayName:  "迭代次数",
					Description:  "测试重复次数",
					Required:     false,
					DefaultValue: 100,
					Type:         "number",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name:        "memory-benchmark-results",
					DisplayName: "内存测试结果",
					Description: "GPU内存带宽测试结果",
					Path:        "/results/gpu_memory_results.json",
					S3: &template.S3Artifact{
						Key: "{{workflow.name}}/gpu_memory_results.json",
					},
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				CPU:    "2",
				Memory: "4Gi",
				GPU:    "1",
			},
			Limits: template.ResourceSpec{
				CPU:    "4",
				Memory: "8Gi",
				GPU:    "1",
			},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "💾",
			Color: "#fa8c16",
		},

		GPURequired:              true,
		PrivilegedRequired:       false,
		EstimatedDurationMinutes: 10,
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}
}

// createGPUCommBenchmarkStep GPU通信性能测试
func createGPUCommBenchmarkStep() *template.AtomicStep {
	return &template.AtomicStep{
		ID:          "gpu-comm-benchmark",
		Name:        "gpu-comm-benchmark",
		DisplayName: "GPU通信性能测试",
		Category:    "benchmark",
		Description: "测试多GPU之间的通信带宽（P2P, NVLink）",
		Version:     "v1.0.0",
		Author:      "CogniNexus Platform",
		Tags:        []string{"gpu", "benchmark", "communication", "p2p", "nvlink"},

		Container: template.ContainerTemplate{
			Image:   "nvidia/cuda:11.8.0-devel-ubuntu22.04",
			Command: []string{"bash", "-c"},
			Args: []string{`
set -e
echo "🔗 GPU Communication Benchmark Starting..."

nvidia-smi

# 检测GPU数量
GPU_COUNT=$(nvidia-smi -L | wc -l)
echo "Detected $GPU_COUNT GPUs"

if [ $GPU_COUNT -lt 2 ]; then
    echo "⚠️  P2P test requires at least 2 GPUs, running single GPU test"
    echo '{"gpu_count": 1, "p2p_available": false, "bandwidth_gb_s": 0}' > /results/gpu_comm_results.json
    exit 0
fi

# 创建P2P通信测试程序
cat > /tmp/p2p_bench.cu << 'CUDA_EOF'
#include <cuda_runtime.h>
#include <stdio.h>

#define CHECK_CUDA(call) { \
    cudaError_t err = call; \
    if (err != cudaSuccess) { \
        fprintf(stderr, "CUDA Error: %s\n", cudaGetErrorString(err)); \
        exit(1); \
    } \
}

int main(int argc, char** argv) {
    int deviceCount;
    CHECK_CUDA(cudaGetDeviceCount(&deviceCount));
    printf("GPU count: %d\n", deviceCount);

    if (deviceCount < 2) {
        printf("P2P test requires at least 2 GPUs\n");
        return 1;
    }

    // 检查P2P访问
    int canAccessPeer;
    CHECK_CUDA(cudaDeviceCanAccessPeer(&canAccessPeer, 0, 1));
    printf("GPU 0 -> GPU 1 P2P access: %s\n", canAccessPeer ? "Yes" : "No");

    if (canAccessPeer) {
        CHECK_CUDA(cudaSetDevice(0));
        CHECK_CUDA(cudaDeviceEnablePeerAccess(1, 0));
    }

    // 分配内存
    size_t size_mb = argc > 1 ? atoi(argv[1]) : 256;
    size_t bytes = size_mb * 1024 * 1024;
    int iterations = argc > 2 ? atoi(argv[2]) : 100;

    float *d0_data, *d1_data;
    CHECK_CUDA(cudaSetDevice(0));
    CHECK_CUDA(cudaMalloc(&d0_data, bytes));

    CHECK_CUDA(cudaSetDevice(1));
    CHECK_CUDA(cudaMalloc(&d1_data, bytes));

    // P2P传输测试
    cudaEvent_t start, stop;
    CHECK_CUDA(cudaEventCreate(&start));
    CHECK_CUDA(cudaEventCreate(&stop));

    CHECK_CUDA(cudaSetDevice(0));
    CHECK_CUDA(cudaEventRecord(start));

    for (int i = 0; i < iterations; i++) {
        CHECK_CUDA(cudaMemcpyPeer(d1_data, 1, d0_data, 0, bytes));
    }

    CHECK_CUDA(cudaEventRecord(stop));
    CHECK_CUDA(cudaEventSynchronize(stop));

    float milliseconds = 0;
    CHECK_CUDA(cudaEventElapsedTime(&milliseconds, start, stop));

    double bandwidth = (bytes * iterations) / (milliseconds / 1000.0) / 1e9;

    printf("\nP2P Transfer Bandwidth: %.2f GB/s\n", bandwidth);
    printf("{\"gpu_count\": %d, \"p2p_available\": %s, \"bandwidth_gb_s\": %.2f}\n",
           deviceCount, canAccessPeer ? "true" : "false", bandwidth);

    CHECK_CUDA(cudaFree(d0_data));
    CHECK_CUDA(cudaFree(d1_data));

    return 0;
}
CUDA_EOF

echo "🔨 Compiling P2P benchmark..."
nvcc -O3 /tmp/p2p_bench.cu -o /tmp/p2p_bench

echo "⚡ Running P2P communication test..."
SIZE_MB=${SIZE_MB:-256}
ITERATIONS=${ITERATIONS:-100}

/tmp/p2p_bench $SIZE_MB $ITERATIONS | tee /tmp/p2p_output.txt

grep -o '{.*}' /tmp/p2p_output.txt > /results/gpu_comm_results.json

echo "✅ GPU communication benchmark completed"
cat /results/gpu_comm_results.json
			`},
			Env: []template.EnvVar{
				{Name: "SIZE_MB", Value: "{{inputs.parameters.transfer_size_mb}}"},
				{Name: "ITERATIONS", Value: "{{inputs.parameters.iterations}}"},
			},
			VolumeMounts: []template.VolumeMount{
				{Name: "results", MountPath: "/results"},
			},
		},

		Inputs: template.StepInputs{
			Parameters: []template.ParameterInput{
				{
					Name:         "transfer_size_mb",
					DisplayName:  "传输大小(MB)",
					Description:  "GPU间传输数据大小",
					Required:     false,
					DefaultValue: 256,
					Type:         "number",
				},
				{
					Name:         "iterations",
					DisplayName:  "迭代次数",
					Description:  "测试重复次数",
					Required:     false,
					DefaultValue: 100,
					Type:         "number",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name:        "comm-benchmark-results",
					DisplayName: "通信测试结果",
					Description: "GPU通信性能测试结果",
					Path:        "/results/gpu_comm_results.json",
					S3: &template.S3Artifact{
						Key: "{{workflow.name}}/gpu_comm_results.json",
					},
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				CPU:    "2",
				Memory: "4Gi",
				GPU:    "2",
			},
			Limits: template.ResourceSpec{
				CPU:    "4",
				Memory: "8Gi",
				GPU:    "2",
			},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "🔗",
			Color: "#722ed1",
		},

		GPURequired:              true,
		PrivilegedRequired:       false,
		EstimatedDurationMinutes: 10,
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}
}

// createCPUBenchmarkStep CPU性能测试
func createCPUBenchmarkStep() *template.AtomicStep {
	return &template.AtomicStep{
		ID:          "cpu-benchmark",
		Name:        "cpu-benchmark",
		DisplayName: "CPU性能测试",
		Category:    "benchmark",
		Description: "使用sysbench进行CPU性能测试",
		Version:     "v1.0.0",
		Author:      "CogniNexus Platform",
		Tags:        []string{"cpu", "benchmark", "sysbench"},

		Container: template.ContainerTemplate{
			Image:   "ubuntu:22.04",
			Command: []string{"bash", "-c"},
			Args: []string{`
set -e
echo "🖥️  CPU Benchmark Starting..."

# 安装sysbench
apt-get update -qq
apt-get install -y -qq sysbench jq

# CPU测试
THREADS=${THREADS:-$(nproc)}
MAX_PRIME=${MAX_PRIME:-20000}
DURATION=${DURATION:-60}

echo "Threads: $THREADS"
echo "Max prime: $MAX_PRIME"
echo "Duration: ${DURATION}s"

sysbench cpu \
    --threads=$THREADS \
    --cpu-max-prime=$MAX_PRIME \
    --time=$DURATION \
    run | tee /tmp/cpu_output.txt

# 解析结果
EVENTS_PER_SEC=$(grep "events per second" /tmp/cpu_output.txt | awk '{print $4}')
TOTAL_TIME=$(grep "total time:" /tmp/cpu_output.txt | awk '{print $3}' | sed 's/s//')

cat > /results/cpu_benchmark_results.json << EOF
{
    "threads": $THREADS,
    "max_prime": $MAX_PRIME,
    "duration_seconds": $DURATION,
    "events_per_second": $EVENTS_PER_SEC,
    "total_time": $TOTAL_TIME
}
EOF

echo "✅ CPU benchmark completed"
cat /results/cpu_benchmark_results.json
			`},
			Env: []template.EnvVar{
				{Name: "THREADS", Value: "{{inputs.parameters.threads}}"},
				{Name: "MAX_PRIME", Value: "{{inputs.parameters.max_prime}}"},
				{Name: "DURATION", Value: "{{inputs.parameters.duration_seconds}}"},
			},
			VolumeMounts: []template.VolumeMount{
				{Name: "results", MountPath: "/results"},
			},
		},

		Inputs: template.StepInputs{
			Parameters: []template.ParameterInput{
				{
					Name:         "threads",
					DisplayName:  "线程数",
					Description:  "CPU测试线程数（0=自动检测）",
					Required:     false,
					DefaultValue: 0,
					Type:         "number",
				},
				{
					Name:         "max_prime",
					DisplayName:  "最大质数",
					Description:  "计算质数上限",
					Required:     false,
					DefaultValue: 20000,
					Type:         "number",
				},
				{
					Name:         "duration_seconds",
					DisplayName:  "测试时长(秒)",
					Description:  "测试持续时间",
					Required:     false,
					DefaultValue: 60,
					Type:         "number",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name:        "cpu-benchmark-results",
					DisplayName: "CPU测试结果",
					Description: "CPU性能测试结果",
					Path:        "/results/cpu_benchmark_results.json",
					S3: &template.S3Artifact{
						Key: "{{workflow.name}}/cpu_benchmark_results.json",
					},
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				CPU:    "1",
				Memory: "1Gi",
			},
			Limits: template.ResourceSpec{
				CPU:    "16",
				Memory: "4Gi",
			},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "🖥️",
			Color: "#13c2c2",
		},

		GPURequired:              false,
		PrivilegedRequired:       false,
		EstimatedDurationMinutes: 5,
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}
}

// createMemoryBenchmarkStep 内存带宽测试
func createMemoryBenchmarkStep() *template.AtomicStep {
	return &template.AtomicStep{
		ID:          "memory-benchmark",
		Name:        "memory-benchmark",
		DisplayName: "内存带宽测试",
		Category:    "benchmark",
		Description: "使用sysbench测试内存带宽",
		Version:     "v1.0.0",
		Author:      "CogniNexus Platform",
		Tags:        []string{"memory", "benchmark", "bandwidth"},

		Container: template.ContainerTemplate{
			Image:   "ubuntu:22.04",
			Command: []string{"bash", "-c"},
			Args: []string{`
set -e
echo "💾 Memory Benchmark Starting..."

apt-get update -qq
apt-get install -y -qq sysbench

THREADS=${THREADS:-$(nproc)}
BLOCK_SIZE=${BLOCK_SIZE:-1M}
TOTAL_SIZE=${TOTAL_SIZE:-100G}

echo "Threads: $THREADS"
echo "Block size: $BLOCK_SIZE"
echo "Total size: $TOTAL_SIZE"

sysbench memory \
    --threads=$THREADS \
    --memory-block-size=$BLOCK_SIZE \
    --memory-total-size=$TOTAL_SIZE \
    --memory-oper=write \
    run | tee /tmp/mem_write.txt

sysbench memory \
    --threads=$THREADS \
    --memory-block-size=$BLOCK_SIZE \
    --memory-total-size=$TOTAL_SIZE \
    --memory-oper=read \
    run | tee /tmp/mem_read.txt

WRITE_BW=$(grep "transferred" /tmp/mem_write.txt | awk '{print $4}')
READ_BW=$(grep "transferred" /tmp/mem_read.txt | awk '{print $4}')

cat > /results/memory_benchmark_results.json << EOF
{
    "threads": $THREADS,
    "block_size": "$BLOCK_SIZE",
    "total_size": "$TOTAL_SIZE",
    "write_bandwidth_mib_s": $WRITE_BW,
    "read_bandwidth_mib_s": $READ_BW
}
EOF

echo "✅ Memory benchmark completed"
cat /results/memory_benchmark_results.json
			`},
			Env: []template.EnvVar{
				{Name: "THREADS", Value: "{{inputs.parameters.threads}}"},
				{Name: "BLOCK_SIZE", Value: "{{inputs.parameters.block_size}}"},
				{Name: "TOTAL_SIZE", Value: "{{inputs.parameters.total_size}}"},
			},
			VolumeMounts: []template.VolumeMount{
				{Name: "results", MountPath: "/results"},
			},
		},

		Inputs: template.StepInputs{
			Parameters: []template.ParameterInput{
				{
					Name:         "threads",
					DisplayName:  "线程数",
					Description:  "测试线程数",
					Required:     false,
					DefaultValue: 0,
					Type:         "number",
				},
				{
					Name:         "block_size",
					DisplayName:  "块大小",
					Description:  "内存块大小（如1K, 1M, 1G）",
					Required:     false,
					DefaultValue: "1M",
					Type:         "string",
				},
				{
					Name:         "total_size",
					DisplayName:  "总大小",
					Description:  "传输总大小（如100G）",
					Required:     false,
					DefaultValue: "100G",
					Type:         "string",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name:        "memory-benchmark-results",
					DisplayName: "内存测试结果",
					Description: "内存带宽测试结果",
					Path:        "/results/memory_benchmark_results.json",
					S3: &template.S3Artifact{
						Key: "{{workflow.name}}/memory_benchmark_results.json",
					},
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				CPU:    "2",
				Memory: "4Gi",
			},
			Limits: template.ResourceSpec{
				CPU:    "16",
				Memory: "32Gi",
			},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "💾",
			Color: "#52c41a",
		},

		GPURequired:              false,
		PrivilegedRequired:       false,
		EstimatedDurationMinutes: 10,
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}
}

// createDiskIOBenchmarkStep 磁盘IO测试
func createDiskIOBenchmarkStep() *template.AtomicStep {
	return &template.AtomicStep{
		ID:          "disk-io-benchmark",
		Name:        "disk-io-benchmark",
		DisplayName: "磁盘IO性能测试",
		Category:    "benchmark",
		Description: "使用fio进行磁盘IO性能测试",
		Version:     "v1.0.0",
		Author:      "CogniNexus Platform",
		Tags:        []string{"disk", "io", "benchmark", "fio"},

		Container: template.ContainerTemplate{
			Image:   "ubuntu:22.04",
			Command: []string{"bash", "-c"},
			Args: []string{`
set -e
echo "💿 Disk IO Benchmark Starting..."

apt-get update -qq
apt-get install -y -qq fio jq

SIZE=${SIZE:-1G}
RUNTIME=${RUNTIME:-60}

echo "Test size: $SIZE"
echo "Runtime: ${RUNTIME}s"

# 顺序读测试
fio --name=seq-read \
    --rw=read \
    --bs=1M \
    --size=$SIZE \
    --runtime=$RUNTIME \
    --time_based \
    --output-format=json \
    --output=/tmp/seq_read.json \
    --directory=/data

# 顺序写测试
fio --name=seq-write \
    --rw=write \
    --bs=1M \
    --size=$SIZE \
    --runtime=$RUNTIME \
    --time_based \
    --output-format=json \
    --output=/tmp/seq_write.json \
    --directory=/data

# 随机读测试
fio --name=rand-read \
    --rw=randread \
    --bs=4K \
    --size=$SIZE \
    --runtime=$RUNTIME \
    --time_based \
    --output-format=json \
    --output=/tmp/rand_read.json \
    --directory=/data

# 随机写测试
fio --name=rand-write \
    --rw=randwrite \
    --bs=4K \
    --size=$SIZE \
    --runtime=$RUNTIME \
    --time_based \
    --output-format=json \
    --output=/tmp/rand_write.json \
    --directory=/data

# 解析结果
SEQ_READ_BW=$(jq '.jobs[0].read.bw_bytes' /tmp/seq_read.json)
SEQ_WRITE_BW=$(jq '.jobs[0].write.bw_bytes' /tmp/seq_write.json)
RAND_READ_IOPS=$(jq '.jobs[0].read.iops' /tmp/rand_read.json)
RAND_WRITE_IOPS=$(jq '.jobs[0].write.iops' /tmp/rand_write.json)

cat > /results/disk_io_results.json << EOF
{
    "sequential_read_bytes_s": $SEQ_READ_BW,
    "sequential_write_bytes_s": $SEQ_WRITE_BW,
    "random_read_iops": $RAND_READ_IOPS,
    "random_write_iops": $RAND_WRITE_IOPS,
    "test_size": "$SIZE",
    "runtime_seconds": $RUNTIME
}
EOF

echo "✅ Disk IO benchmark completed"
cat /results/disk_io_results.json
			`},
			Env: []template.EnvVar{
				{Name: "SIZE", Value: "{{inputs.parameters.test_size}}"},
				{Name: "RUNTIME", Value: "{{inputs.parameters.runtime_seconds}}"},
			},
			VolumeMounts: []template.VolumeMount{
				{Name: "test-volume", MountPath: "/data"},
				{Name: "results", MountPath: "/results"},
			},
		},

		Inputs: template.StepInputs{
			Parameters: []template.ParameterInput{
				{
					Name:         "test_size",
					DisplayName:  "测试大小",
					Description:  "IO测试文件大小",
					Required:     false,
					DefaultValue: "1G",
					Type:         "string",
				},
				{
					Name:         "runtime_seconds",
					DisplayName:  "运行时长(秒)",
					Description:  "每个测试的运行时间",
					Required:     false,
					DefaultValue: 60,
					Type:         "number",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name:        "disk-io-results",
					DisplayName: "磁盘IO结果",
					Description: "磁盘IO性能测试结果",
					Path:        "/results/disk_io_results.json",
					S3: &template.S3Artifact{
						Key: "{{workflow.name}}/disk_io_results.json",
					},
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				CPU:     "2",
				Memory:  "2Gi",
				Storage: "10Gi",
			},
			Limits: template.ResourceSpec{
				CPU:     "8",
				Memory:  "8Gi",
				Storage: "50Gi",
			},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "💿",
			Color: "#fa8c16",
		},

		GPURequired:              false,
		PrivilegedRequired:       false,
		EstimatedDurationMinutes: 15,
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}
}

// createNetworkBenchmarkStep 网络性能测试
func createNetworkBenchmarkStep() *template.AtomicStep {
	return &template.AtomicStep{
		ID:          "network-benchmark",
		Name:        "network-benchmark",
		DisplayName: "网络性能测试",
		Category:    "benchmark",
		Description: "使用iperf3进行网络带宽和延迟测试",
		Version:     "v1.0.0",
		Author:      "CogniNexus Platform",
		Tags:        []string{"network", "benchmark", "iperf", "bandwidth"},

		Container: template.ContainerTemplate{
			Image:   "networkstatic/iperf3:latest",
			Command: []string{"sh", "-c"},
			Args: []string{`
set -e
echo "🌐 Network Benchmark Starting..."

# 如果提供了服务器地址，运行客户端模式
if [ -n "$IPERF_SERVER" ]; then
    echo "Running as client, connecting to $IPERF_SERVER"

    # 带宽测试
    iperf3 -c $IPERF_SERVER -J > /results/network_results.json

    echo "✅ Network benchmark completed"
    cat /results/network_results.json
else
    # 服务器模式
    echo "Running as server on port 5201"
    iperf3 -s -1 -J > /results/network_results.json
fi
			`},
			Env: []template.EnvVar{
				{Name: "IPERF_SERVER", Value: "{{inputs.parameters.server_address}}"},
			},
			VolumeMounts: []template.VolumeMount{
				{Name: "results", MountPath: "/results"},
			},
		},

		Inputs: template.StepInputs{
			Parameters: []template.ParameterInput{
				{
					Name:         "server_address",
					DisplayName:  "服务器地址",
					Description:  "iperf3服务器地址（留空则作为服务器运行）",
					Required:     false,
					DefaultValue: "",
					Type:         "string",
				},
			},
		},

		Outputs: template.StepOutputs{
			Artifacts: []template.ArtifactOutput{
				{
					Name:        "network-results",
					DisplayName: "网络测试结果",
					Description: "网络性能测试结果",
					Path:        "/results/network_results.json",
					S3: &template.S3Artifact{
						Key: "{{workflow.name}}/network_results.json",
					},
				},
			},
		},

		Resources: template.ResourceRequirements{
			Requests: template.ResourceSpec{
				CPU:    "1",
				Memory: "512Mi",
			},
			Limits: template.ResourceSpec{
				CPU:    "4",
				Memory: "2Gi",
			},
		},

		VisualNode: &template.VisualNodeInfo{
			Icon:  "🌐",
			Color: "#1890ff",
		},

		GPURequired:              false,
		PrivilegedRequired:       false,
		EstimatedDurationMinutes: 5,
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}
}

func init() {
	if err := RegisterBenchmarkSteps(); err != nil {
		println("Warning: Failed to register benchmark steps:", err.Error())
	}
}
