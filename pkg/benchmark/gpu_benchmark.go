package benchmark

/*
#cgo LDFLAGS: -L/usr/local/cuda/lib64 -lcudart -lcublas
#include <cuda_runtime.h>
#include <cublas_v2.h>
#include <stdlib.h>

// GPU memory bandwidth test kernel
__global__ void bandwidth_kernel(float *src, float *dst, int n) {
    int idx = blockIdx.x * blockDim.x + threadIdx.x;
    if (idx < n) {
        dst[idx] = src[idx] * 2.0f;
    }
}

// GPU compute stress test kernel (GEMM-like operations)
__global__ void compute_kernel(float *a, float *b, float *c, int n) {
    int idx = blockIdx.x * blockDim.x + threadIdx.x;
    if (idx < n) {
        float sum = 0.0f;
        for (int i = 0; i < 100; i++) {
            sum += a[idx] * b[idx];
        }
        c[idx] = sum;
    }
}
*/
import "C"

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"time"
	"unsafe"
)

// GPUBenchmarkResult represents GPU benchmark results
type GPUBenchmarkResult struct {
	GPUCount         int                       `json:"gpu_count"`
	GPUs             []GPUInfo                 `json:"gpus"`
	Tests            map[string]float64        `json:"tests"`
	PerGPUTests      map[int]map[string]float64 `json:"per_gpu_tests"`
	OverallScore     float64                   `json:"overall_score"`
	Timestamp        time.Time                 `json:"timestamp"`
	DurationSeconds  float64                   `json:"duration_seconds"`
}

// GPUInfo contains GPU device information
type GPUInfo struct {
	Index             int    `json:"index"`
	Name              string `json:"name"`
	TotalMemoryMB     int64  `json:"total_memory_mb"`
	ComputeCapability string `json:"compute_capability"`
	ClockRateMHz      int    `json:"clock_rate_mhz"`
}

// GPUBenchmark performs comprehensive GPU benchmarking
type GPUBenchmark struct {
	gpuCount int
	gpuInfos []GPUInfo
}

// NewGPUBenchmark creates a new GPU benchmark instance
func NewGPUBenchmark() (*GPUBenchmark, error) {
	var count C.int
	err := cudaError(C.cudaGetDeviceCount(&count))
	if err != nil {
		return nil, fmt.Errorf("get device count: %w", err)
	}

	bench := &GPUBenchmark{
		gpuCount: int(count),
		gpuInfos: make([]GPUInfo, int(count)),
	}

	// Query GPU information
	for i := 0; i < int(count); i++ {
		info, err := bench.queryGPUInfo(i)
		if err != nil {
			return nil, fmt.Errorf("query GPU %d info: %w", i, err)
		}
		bench.gpuInfos[i] = *info
	}

	return bench, nil
}

// Run executes all GPU benchmarks
func (b *GPUBenchmark) Run(ctx context.Context) (*GPUBenchmarkResult, error) {
	startTime := time.Now()

	result := &GPUBenchmarkResult{
		GPUCount:    b.gpuCount,
		GPUs:        b.gpuInfos,
		Tests:       make(map[string]float64),
		PerGPUTests: make(map[int]map[string]float64),
		Timestamp:   startTime,
	}

	// Initialize per-GPU test maps
	for i := 0; i < b.gpuCount; i++ {
		result.PerGPUTests[i] = make(map[string]float64)
	}

	// Test 1: Memory Bandwidth (GB/s)
	fmt.Println("Running GPU memory bandwidth test...")
	for i := 0; i < b.gpuCount; i++ {
		bw, err := b.benchmarkMemoryBandwidth(i)
		if err != nil {
			return nil, fmt.Errorf("GPU %d memory bandwidth test: %w", i, err)
		}
		result.PerGPUTests[i]["memory_bandwidth_gbs"] = bw
	}

	// Test 2: Compute Performance (TFLOPS - FP32)
	fmt.Println("Running GPU compute performance test...")
	for i := 0; i < b.gpuCount; i++ {
		tflops, err := b.benchmarkComputeFP32(i)
		if err != nil {
			return nil, fmt.Errorf("GPU %d compute test: %w", i, err)
		}
		result.PerGPUTests[i]["compute_tflops_fp32"] = tflops
	}

	// Test 3: Matrix Multiplication (cuBLAS GEMM)
	fmt.Println("Running GPU matrix multiplication test...")
	for i := 0; i < b.gpuCount; i++ {
		tflops, err := b.benchmarkGEMM(i)
		if err != nil {
			return nil, fmt.Errorf("GPU %d GEMM test: %w", i, err)
		}
		result.PerGPUTests[i]["gemm_tflops"] = tflops
	}

	// Test 4: Memory Copy Performance (Host <-> Device)
	fmt.Println("Running GPU memory copy test...")
	for i := 0; i < b.gpuCount; i++ {
		h2d, d2h, err := b.benchmarkMemoryCopy(i)
		if err != nil {
			return nil, fmt.Errorf("GPU %d memory copy test: %w", i, err)
		}
		result.PerGPUTests[i]["memory_copy_h2d_gbs"] = h2d
		result.PerGPUTests[i]["memory_copy_d2h_gbs"] = d2h
	}

	// Test 5: GPU Stress Test (thermal/stability)
	fmt.Println("Running GPU stress test...")
	for i := 0; i < b.gpuCount; i++ {
		stable, err := b.benchmarkStability(i)
		if err != nil {
			return nil, fmt.Errorf("GPU %d stability test: %w", i, err)
		}
		result.PerGPUTests[i]["stability_score"] = boolToFloat(stable)
	}

	// Aggregate tests (average across GPUs)
	b.aggregateResults(result)

	// Calculate overall score
	result.OverallScore = b.calculateOverallScore(result.Tests)
	result.DurationSeconds = time.Since(startTime).Seconds()

	return result, nil
}

// benchmarkMemoryBandwidth tests GPU memory bandwidth
func (b *GPUBenchmark) benchmarkMemoryBandwidth(gpuIndex int) (float64, error) {
	const arraySize = 256 * 1024 * 1024 // 256MB
	const iterations = 100

	C.cudaSetDevice(C.int(gpuIndex))

	// Allocate device memory
	var d_src, d_dst *C.float
	C.cudaMalloc((*unsafe.Pointer)(unsafe.Pointer(&d_src)), C.size_t(arraySize*4))
	C.cudaMalloc((*unsafe.Pointer)(unsafe.Pointer(&d_dst)), C.size_t(arraySize*4))
	defer C.cudaFree(unsafe.Pointer(d_src))
	defer C.cudaFree(unsafe.Pointer(d_dst))

	// Create CUDA events for timing
	var start, stop C.cudaEvent_t
	C.cudaEventCreate(&start)
	C.cudaEventCreate(&stop)
	defer C.cudaEventDestroy(start)
	defer C.cudaEventDestroy(stop)

	// Warm-up
	threadsPerBlock := 256
	blocksPerGrid := (arraySize + threadsPerBlock - 1) / threadsPerBlock
	C.bandwidth_kernel<<<C.dim3{x: C.uint(blocksPerGrid)}, C.dim3{x: C.uint(threadsPerBlock)}>>>(d_src, d_dst, C.int(arraySize))
	C.cudaDeviceSynchronize()

	// Benchmark
	C.cudaEventRecord(start, nil)
	for i := 0; i < iterations; i++ {
		C.bandwidth_kernel<<<C.dim3{x: C.uint(blocksPerGrid)}, C.dim3{x: C.uint(threadsPerBlock)}>>>(d_src, d_dst, C.int(arraySize))
	}
	C.cudaEventRecord(stop, nil)
	C.cudaEventSynchronize(stop)

	// Calculate elapsed time
	var elapsedMs C.float
	C.cudaEventElapsedTime(&elapsedMs, start, stop)

	bytesTransferred := float64(arraySize * 4 * iterations * 2) // read + write
	bandwidthGBs := bytesTransferred / (float64(elapsedMs) / 1000.0) / 1e9

	return bandwidthGBs, nil
}

// benchmarkComputeFP32 tests FP32 compute performance
func (b *GPUBenchmark) benchmarkComputeFP32(gpuIndex int) (float64, error) {
	const arraySize = 128 * 1024 * 1024 // 128M elements
	const iterations = 100

	C.cudaSetDevice(C.int(gpuIndex))

	// Allocate device memory
	var d_a, d_b, d_c *C.float
	C.cudaMalloc((*unsafe.Pointer)(unsafe.Pointer(&d_a)), C.size_t(arraySize*4))
	C.cudaMalloc((*unsafe.Pointer)(unsafe.Pointer(&d_b)), C.size_t(arraySize*4))
	C.cudaMalloc((*unsafe.Pointer)(unsafe.Pointer(&d_c)), C.size_t(arraySize*4))
	defer C.cudaFree(unsafe.Pointer(d_a))
	defer C.cudaFree(unsafe.Pointer(d_b))
	defer C.cudaFree(unsafe.Pointer(d_c))

	// Create CUDA events
	var start, stop C.cudaEvent_t
	C.cudaEventCreate(&start)
	C.cudaEventCreate(&stop)
	defer C.cudaEventDestroy(start)
	defer C.cudaEventDestroy(stop)

	// Launch kernel
	threadsPerBlock := 256
	blocksPerGrid := (arraySize + threadsPerBlock - 1) / threadsPerBlock

	C.cudaEventRecord(start, nil)
	for i := 0; i < iterations; i++ {
		C.compute_kernel<<<C.dim3{x: C.uint(blocksPerGrid)}, C.dim3{x: C.uint(threadsPerBlock)}>>>(d_a, d_b, d_c, C.int(arraySize))
	}
	C.cudaEventRecord(stop, nil)
	C.cudaEventSynchronize(stop)

	var elapsedMs C.float
	C.cudaEventElapsedTime(&elapsedMs, start, stop)

	// Calculate TFLOPS
	// Each iteration: arraySize * 100 multiply-add operations = 2 * arraySize * 100 FLOPs
	totalFlops := float64(arraySize) * 100.0 * 2.0 * float64(iterations)
	elapsedSec := float64(elapsedMs) / 1000.0
	tflops := totalFlops / elapsedSec / 1e12

	return tflops, nil
}

// benchmarkGEMM tests matrix multiplication using cuBLAS
func (b *GPUBenchmark) benchmarkGEMM(gpuIndex int) (float64, error) {
	const matrixSize = 4096
	const iterations = 20

	C.cudaSetDevice(C.int(gpuIndex))

	// Create cuBLAS handle
	var handle C.cublasHandle_t
	if status := C.cublasCreate(&handle); status != C.CUBLAS_STATUS_SUCCESS {
		return 0, fmt.Errorf("cublasCreate failed")
	}
	defer C.cublasDestroy(handle)

	// Allocate device memory
	var d_a, d_b, d_c *C.float
	size := C.size_t(matrixSize * matrixSize * 4)
	C.cudaMalloc((*unsafe.Pointer)(unsafe.Pointer(&d_a)), size)
	C.cudaMalloc((*unsafe.Pointer)(unsafe.Pointer(&d_b)), size)
	C.cudaMalloc((*unsafe.Pointer)(unsafe.Pointer(&d_c)), size)
	defer C.cudaFree(unsafe.Pointer(d_a))
	defer C.cudaFree(unsafe.Pointer(d_b))
	defer C.cudaFree(unsafe.Pointer(d_c))

	// Create CUDA events
	var start, stop C.cudaEvent_t
	C.cudaEventCreate(&start)
	C.cudaEventCreate(&stop)
	defer C.cudaEventDestroy(start)
	defer C.cudaEventDestroy(stop)

	// GEMM: C = alpha * A * B + beta * C
	alpha := C.float(1.0)
	beta := C.float(0.0)
	m, n, k := C.int(matrixSize), C.int(matrixSize), C.int(matrixSize)

	// Benchmark
	C.cudaEventRecord(start, nil)
	for i := 0; i < iterations; i++ {
		C.cublasSgemm(handle, C.CUBLAS_OP_N, C.CUBLAS_OP_N, m, n, k, &alpha, d_a, m, d_b, k, &beta, d_c, m)
	}
	C.cudaEventRecord(stop, nil)
	C.cudaEventSynchronize(stop)

	var elapsedMs C.float
	C.cudaEventElapsedTime(&elapsedMs, start, stop)

	// Calculate TFLOPS
	// GEMM: 2 * M * N * K FLOPs
	totalFlops := 2.0 * float64(matrixSize) * float64(matrixSize) * float64(matrixSize) * float64(iterations)
	elapsedSec := float64(elapsedMs) / 1000.0
	tflops := totalFlops / elapsedSec / 1e12

	return tflops, nil
}

// benchmarkMemoryCopy tests host-device memory transfer
func (b *GPUBenchmark) benchmarkMemoryCopy(gpuIndex int) (float64, float64, error) {
	const dataSize = 512 * 1024 * 1024 // 512MB
	const iterations = 20

	C.cudaSetDevice(C.int(gpuIndex))

	// Allocate host memory
	h_data := make([]byte, dataSize)

	// Allocate device memory
	var d_data unsafe.Pointer
	C.cudaMalloc(&d_data, C.size_t(dataSize))
	defer C.cudaFree(d_data)

	// Create CUDA events
	var start, stop C.cudaEvent_t
	C.cudaEventCreate(&start)
	C.cudaEventCreate(&stop)
	defer C.cudaEventDestroy(start)
	defer C.cudaEventDestroy(stop)

	// Test Host-to-Device
	C.cudaEventRecord(start, nil)
	for i := 0; i < iterations; i++ {
		C.cudaMemcpy(d_data, unsafe.Pointer(&h_data[0]), C.size_t(dataSize), C.cudaMemcpyHostToDevice)
	}
	C.cudaEventRecord(stop, nil)
	C.cudaEventSynchronize(stop)

	var elapsedH2D C.float
	C.cudaEventElapsedTime(&elapsedH2D, start, stop)
	h2dBandwidth := float64(dataSize*iterations) / (float64(elapsedH2D) / 1000.0) / 1e9

	// Test Device-to-Host
	C.cudaEventRecord(start, nil)
	for i := 0; i < iterations; i++ {
		C.cudaMemcpy(unsafe.Pointer(&h_data[0]), d_data, C.size_t(dataSize), C.cudaMemcpyDeviceToHost)
	}
	C.cudaEventRecord(stop, nil)
	C.cudaEventSynchronize(stop)

	var elapsedD2H C.float
	C.cudaEventElapsedTime(&elapsedD2H, start, stop)
	d2hBandwidth := float64(dataSize*iterations) / (float64(elapsedD2H) / 1000.0) / 1e9

	return h2dBandwidth, d2hBandwidth, nil
}

// benchmarkStability runs GPU stress test
func (b *GPUBenchmark) benchmarkStability(gpuIndex int) (bool, error) {
	const duration = 30 * time.Second // 30 seconds stress test
	const arraySize = 256 * 1024 * 1024

	C.cudaSetDevice(C.int(gpuIndex))

	// Allocate device memory
	var d_a, d_b, d_c *C.float
	C.cudaMalloc((*unsafe.Pointer)(unsafe.Pointer(&d_a)), C.size_t(arraySize*4))
	C.cudaMalloc((*unsafe.Pointer)(unsafe.Pointer(&d_b)), C.size_t(arraySize*4))
	C.cudaMalloc((*unsafe.Pointer)(unsafe.Pointer(&d_c)), C.size_t(arraySize*4))
	defer C.cudaFree(unsafe.Pointer(d_a))
	defer C.cudaFree(unsafe.Pointer(d_b))
	defer C.cudaFree(unsafe.Pointer(d_c))

	threadsPerBlock := 256
	blocksPerGrid := (arraySize + threadsPerBlock - 1) / threadsPerBlock

	startTime := time.Now()
	for time.Since(startTime) < duration {
		C.compute_kernel<<<C.dim3{x: C.uint(blocksPerGrid)}, C.dim3{x: C.uint(threadsPerBlock)}>>>(d_a, d_b, d_c, C.int(arraySize))

		// Check for errors
		if err := cudaError(C.cudaGetLastError()); err != nil {
			return false, err
		}
	}

	C.cudaDeviceSynchronize()
	return true, nil
}

// queryGPUInfo retrieves GPU device information
func (b *GPUBenchmark) queryGPUInfo(gpuIndex int) (*GPUInfo, error) {
	var prop C.struct_cudaDeviceProp
	err := cudaError(C.cudaGetDeviceProperties(&prop, C.int(gpuIndex)))
	if err != nil {
		return nil, err
	}

	info := &GPUInfo{
		Index:             gpuIndex,
		Name:              C.GoString(&prop.name[0]),
		TotalMemoryMB:     int64(prop.totalGlobalMem) / 1024 / 1024,
		ComputeCapability: fmt.Sprintf("%d.%d", prop.major, prop.minor),
		ClockRateMHz:      int(prop.clockRate) / 1000,
	}

	return info, nil
}

// aggregateResults computes average metrics across all GPUs
func (b *GPUBenchmark) aggregateResults(result *GPUBenchmarkResult) {
	testNames := []string{
		"memory_bandwidth_gbs",
		"compute_tflops_fp32",
		"gemm_tflops",
		"memory_copy_h2d_gbs",
		"memory_copy_d2h_gbs",
		"stability_score",
	}

	for _, testName := range testNames {
		sum := 0.0
		for i := 0; i < b.gpuCount; i++ {
			sum += result.PerGPUTests[i][testName]
		}
		result.Tests[testName] = sum / float64(b.gpuCount)
	}
}

// calculateOverallScore computes weighted score
func (b *GPUBenchmark) calculateOverallScore(tests map[string]float64) float64 {
	weights := map[string]float64{
		"memory_bandwidth_gbs":  0.15,
		"compute_tflops_fp32":   0.30,
		"gemm_tflops":           0.30,
		"memory_copy_h2d_gbs":   0.10,
		"memory_copy_d2h_gbs":   0.10,
		"stability_score":       0.05,
	}

	baselines := map[string]float64{
		"memory_bandwidth_gbs":  900.0,  // A100
		"compute_tflops_fp32":   19.5,   // A100
		"gemm_tflops":           15.0,   // A100
		"memory_copy_h2d_gbs":   25.0,
		"memory_copy_d2h_gbs":   25.0,
		"stability_score":       1.0,
	}

	score := 0.0
	for testName, value := range tests {
		if baseline, ok := baselines[testName]; ok {
			normalized := (value / baseline) * 100.0
			score += normalized * weights[testName]
		}
	}

	return score
}

// ExportJSON exports results to JSON
func (r *GPUBenchmarkResult) ExportJSON(filepath string) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal JSON: %w", err)
	}
	return writeFile(filepath, data)
}

// cudaError converts CUDA error to Go error
func cudaError(code C.cudaError_t) error {
	if code == C.cudaSuccess {
		return nil
	}
	return fmt.Errorf("CUDA error: %s", C.GoString(C.cudaGetErrorString(code)))
}

// boolToFloat converts bool to float64
func boolToFloat(b bool) float64 {
	if b {
		return 1.0
	}
	return 0.0
}

func init() {
	// Ensure CUDA initialization
	runtime.LockOSThread()
}
