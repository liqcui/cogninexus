#!/usr/bin/env python3
"""
GPU Benchmark Tool - 独立于平台的GPU性能测试工具

支持多种GPU基准测试：
1. FP32 GEMM - 单精度矩阵乘法
2. FP16 GEMM - 半精度矩阵乘法
3. BF16 GEMM - BFloat16矩阵乘法
4. Mixed Precision - 混合精度训练
5. Memory Bandwidth - 显存带宽

输出标准JSON格式，可直接集成到工作流引擎
"""

import argparse
import json
import os
import sys
import time
from datetime import datetime
from typing import Dict, Any, List

import torch
import numpy as np

try:
    import pynvml
    NVML_AVAILABLE = True
except ImportError:
    NVML_AVAILABLE = False
    print("⚠️  警告: pynvml未安装，无法获取详细GPU信息")


class GPUBenchmark:
    """GPU基准测试主类"""

    def __init__(self, args):
        self.args = args
        self.device = None
        self.gpu_count = 0
        self.start_time = None
        self.end_time = None
        self.results = {
            "test_id": f"gpu-benchmark-{datetime.now().strftime('%Y%m%d-%H%M%S')}",
            "test_type": "gpu_benchmark",
            "test_name": "GPU Comprehensive Benchmark",
            "start_time": None,
            "end_time": None,
            "duration_seconds": 0,
            "status": "running",
            "system_info": {},
            "metrics": {},
            "details": {},
            "baseline": {},
            "error_message": None
        }

    def check_gpu_availability(self):
        """检查GPU可用性"""
        print("🔍 检查GPU可用性...")

        if not torch.cuda.is_available():
            raise RuntimeError("CUDA不可用！请确保安装了NVIDIA驱动和CUDA")

        self.gpu_count = torch.cuda.device_count()
        print(f"✅ 检测到 {self.gpu_count} 个GPU")

        # 使用第一个GPU（可扩展为多GPU测试）
        self.device = torch.device('cuda:0')
        torch.cuda.set_device(self.device)

    def collect_gpu_info(self):
        """收集GPU信息"""
        print("\n📋 收集GPU信息...")

        gpu_info = {
            "gpu_count": self.gpu_count,
            "cuda_version": torch.version.cuda,
            "pytorch_version": torch.__version__,
            "gpus": []
        }

        if NVML_AVAILABLE:
            try:
                pynvml.nvmlInit()

                for i in range(self.gpu_count):
                    handle = pynvml.nvmlDeviceGetHandleByIndex(i)

                    name = pynvml.nvmlDeviceGetName(handle)
                    if isinstance(name, bytes):
                        name = name.decode('utf-8')

                    memory_info = pynvml.nvmlDeviceGetMemoryInfo(handle)

                    gpu_data = {
                        "index": i,
                        "name": name,
                        "memory_total_mb": memory_info.total // (1024 * 1024),
                        "memory_free_mb": memory_info.free // (1024 * 1024),
                        "driver_version": pynvml.nvmlSystemGetDriverVersion().decode('utf-8'),
                    }

                    gpu_info["gpus"].append(gpu_data)

                    if i == 0:
                        print(f"  GPU型号: {name}")
                        print(f"  显存: {memory_info.total // (1024**3)} GB")
                        print(f"  驱动版本: {gpu_data['driver_version']}")

                pynvml.nvmlShutdown()

            except Exception as e:
                print(f"  ⚠️  获取GPU信息失败: {e}")

        else:
            # 基础信息
            for i in range(self.gpu_count):
                props = torch.cuda.get_device_properties(i)
                gpu_info["gpus"].append({
                    "index": i,
                    "name": props.name,
                    "memory_total_mb": props.total_memory // (1024 * 1024),
                    "compute_capability": f"{props.major}.{props.minor}"
                })

        self.results["system_info"] = gpu_info

    def run_gemm_benchmark(self, dtype: torch.dtype, dtype_name: str) -> Dict[str, Any]:
        """运行GEMM（矩阵乘法）基准测试"""
        print(f"\n🔢 运行 {dtype_name} GEMM 基准测试...")

        matrix_sizes = [
            (1024, 1024, 1024),
            (2048, 2048, 2048),
            (4096, 4096, 4096),
            (8192, 8192, 8192)
        ] if not self.args.quick else [(1024, 1024, 1024), (2048, 2048, 2048)]

        results = []

        for m, n, k in matrix_sizes:
            print(f"  矩阵大小: ({m}, {n}) @ ({n}, {k})")

            # 生成随机矩阵
            A = torch.randn(m, n, dtype=dtype, device=self.device)
            B = torch.randn(n, k, dtype=dtype, device=self.device)

            # 预热
            for _ in range(3):
                C = torch.matmul(A, B)

            torch.cuda.synchronize()

            # 测试
            iterations = 10
            start_event = torch.cuda.Event(enable_timing=True)
            end_event = torch.cuda.Event(enable_timing=True)

            start_event.record()
            for _ in range(iterations):
                C = torch.matmul(A, B)
            end_event.record()

            torch.cuda.synchronize()

            elapsed_ms = start_event.elapsed_time(end_event)
            elapsed_s = elapsed_ms / 1000.0

            # 计算TFLOPS
            # GEMM操作数: 2 * M * N * K (每个输出元素需要N次乘加)
            flops = 2 * m * n * k * iterations
            tflops = (flops / elapsed_s) / 1e12

            results.append({
                "matrix_size": f"{m}x{n}x{k}",
                "m": m,
                "n": n,
                "k": k,
                "elapsed_seconds": round(elapsed_s, 4),
                "tflops": round(tflops, 2)
            })

            print(f"    性能: {tflops:.2f} TFLOPS")

        # 取最大矩阵的TFLOPS作为主要指标
        max_result = max(results, key=lambda x: x['m'])

        # 基准对比（NVIDIA A100: ~312 TFLOPS FP16, ~156 TFLOPS FP32）
        if dtype == torch.float16:
            baseline_tflops = 312.0
        elif dtype == torch.bfloat16:
            baseline_tflops = 312.0
        else:  # float32
            baseline_tflops = 156.0

        return {
            "dtype": dtype_name,
            "primary_metric": "tflops",
            "tflops": max_result['tflops'],
            "matrix_size": max_result['matrix_size'],
            "all_results": results,
            "baseline_tflops": baseline_tflops,
            "performance_ratio": round(max_result['tflops'] / baseline_tflops, 3)
        }

    def run_memory_bandwidth_test(self) -> Dict[str, Any]:
        """运行显存带宽测试"""
        print("\n💾 运行显存带宽测试...")

        # 不同数据块大小
        sizes_mb = [256, 512, 1024, 2048] if not self.args.quick else [256, 512]

        results = []

        for size_mb in sizes_mb:
            size_bytes = size_mb * 1024 * 1024
            size_elements = size_bytes // 4  # float32

            print(f"  数据块大小: {size_mb} MB")

            # Host to Device
            host_data = torch.randn(size_elements, dtype=torch.float32)

            torch.cuda.synchronize()
            start = time.time()

            device_data = host_data.to(self.device)

            torch.cuda.synchronize()
            elapsed_h2d = time.time() - start

            bandwidth_h2d = (size_bytes / elapsed_h2d) / 1e9  # GB/s

            # Device to Host
            torch.cuda.synchronize()
            start = time.time()

            host_data_back = device_data.cpu()

            torch.cuda.synchronize()
            elapsed_d2h = time.time() - start

            bandwidth_d2h = (size_bytes / elapsed_d2h) / 1e9  # GB/s

            # Device to Device (复制)
            device_data2 = torch.empty_like(device_data)

            torch.cuda.synchronize()
            start = time.time()

            device_data2.copy_(device_data)

            torch.cuda.synchronize()
            elapsed_d2d = time.time() - start

            bandwidth_d2d = (size_bytes / elapsed_d2d) / 1e9  # GB/s

            results.append({
                "size_mb": size_mb,
                "host_to_device_gbps": round(bandwidth_h2d, 2),
                "device_to_host_gbps": round(bandwidth_d2h, 2),
                "device_to_device_gbps": round(bandwidth_d2d, 2)
            })

            print(f"    H2D: {bandwidth_h2d:.2f} GB/s, D2H: {bandwidth_d2h:.2f} GB/s, D2D: {bandwidth_d2d:.2f} GB/s")

        # 取最大数据块的D2D带宽作为主要指标
        max_result = max(results, key=lambda x: x['size_mb'])

        # 基准对比（A100: ~1555 GB/s HBM带宽）
        baseline_bandwidth = 1555.0

        return {
            "primary_metric": "device_to_device_gbps",
            "device_to_device_gbps": max_result['device_to_device_gbps'],
            "host_to_device_gbps": max_result['host_to_device_gbps'],
            "device_to_host_gbps": max_result['device_to_host_gbps'],
            "test_size_mb": max_result['size_mb'],
            "all_results": results,
            "baseline_bandwidth_gbps": baseline_bandwidth,
            "performance_ratio": round(max_result['device_to_device_gbps'] / baseline_bandwidth, 3)
        }

    def run_all_benchmarks(self):
        """运行所有基准测试"""
        print("="*60)
        print("🚀 开始GPU基准测试")
        print("="*60)

        self.start_time = datetime.utcnow()
        self.results["start_time"] = self.start_time.isoformat() + "Z"

        try:
            # 检查GPU
            self.check_gpu_availability()

            # 收集GPU信息
            self.collect_gpu_info()

            # 运行各项测试
            print("\n" + "="*60)
            self.results["details"]["fp32_gemm"] = self.run_gemm_benchmark(
                torch.float32, "FP32"
            )

            print("\n" + "="*60)
            self.results["details"]["fp16_gemm"] = self.run_gemm_benchmark(
                torch.float16, "FP16"
            )

            # BF16需要Ampere架构以上
            if torch.cuda.get_device_capability()[0] >= 8:
                print("\n" + "="*60)
                self.results["details"]["bf16_gemm"] = self.run_gemm_benchmark(
                    torch.bfloat16, "BF16"
                )

            print("\n" + "="*60)
            self.results["details"]["memory_bandwidth"] = self.run_memory_bandwidth_test()

            # 计算综合指标
            self.calculate_overall_metrics()

            self.results["status"] = "success"

        except Exception as e:
            print(f"\n❌ 测试失败: {e}")
            self.results["status"] = "failed"
            self.results["error_message"] = str(e)
            import traceback
            traceback.print_exc()

        finally:
            self.end_time = datetime.utcnow()
            self.results["end_time"] = self.end_time.isoformat() + "Z"
            self.results["duration_seconds"] = (self.end_time - self.start_time).total_seconds()

    def calculate_overall_metrics(self):
        """计算综合性能指标"""
        print("\n" + "="*60)
        print("📊 计算综合性能指标")
        print("="*60)

        details = self.results["details"]

        # 提取主要指标
        fp32_tflops = details.get("fp32_gemm", {}).get("tflops", 0)
        fp16_tflops = details.get("fp16_gemm", {}).get("tflops", 0)
        bf16_tflops = details.get("bf16_gemm", {}).get("tflops", 0)
        memory_bandwidth = details.get("memory_bandwidth", {}).get("device_to_device_gbps", 0)

        # 计算综合评分
        fp32_ratio = details.get("fp32_gemm", {}).get("performance_ratio", 0)
        fp16_ratio = details.get("fp16_gemm", {}).get("performance_ratio", 0)
        bf16_ratio = details.get("bf16_gemm", {}).get("performance_ratio", 0) if "bf16_gemm" in details else 0
        memory_ratio = details.get("memory_bandwidth", {}).get("performance_ratio", 0)

        # 权重：FP32(30%), FP16(40%), Memory(30%)（或FP32/FP16/BF16/Memory各25%）
        if bf16_ratio > 0:
            overall_score = (
                fp32_ratio * 25 +
                fp16_ratio * 25 +
                bf16_ratio * 25 +
                memory_ratio * 25
            )
        else:
            overall_score = (
                fp32_ratio * 30 +
                fp16_ratio * 40 +
                memory_ratio * 30
            )

        overall_score = min(100, overall_score * 100)

        self.results["metrics"] = {
            "overall_score": round(overall_score, 2),
            "fp32_tflops": fp32_tflops,
            "fp16_tflops": fp16_tflops,
            "bf16_tflops": bf16_tflops if bf16_tflops > 0 else None,
            "memory_bandwidth_gbps": memory_bandwidth,
            "performance_ratios": {
                "fp32": fp32_ratio,
                "fp16": fp16_ratio,
                "bf16": bf16_ratio if bf16_ratio > 0 else None,
                "memory": memory_ratio
            }
        }

        # 性能等级
        if overall_score >= 90:
            performance_level = "excellent"
        elif overall_score >= 75:
            performance_level = "good"
        elif overall_score >= 60:
            performance_level = "average"
        else:
            performance_level = "below_average"

        self.results["metrics"]["performance_level"] = performance_level

        print(f"\n综合评分: {overall_score:.1f}/100 ({performance_level})")
        print(f"  FP32 GEMM:  {fp32_tflops:.2f} TFLOPS (基准比例: {fp32_ratio:.2f}x)")
        print(f"  FP16 GEMM:  {fp16_tflops:.2f} TFLOPS (基准比例: {fp16_ratio:.2f}x)")
        if bf16_tflops > 0:
            print(f"  BF16 GEMM:  {bf16_tflops:.2f} TFLOPS (基准比例: {bf16_ratio:.2f}x)")
        print(f"  Memory BW:  {memory_bandwidth:.2f} GB/s (基准比例: {memory_ratio:.2f}x)")

    def save_results(self):
        """保存测试结果"""
        print("\n" + "="*60)
        print("💾 保存测试结果")
        print("="*60)

        output_file = self.args.output
        os.makedirs(os.path.dirname(output_file) if os.path.dirname(output_file) else '.', exist_ok=True)

        with open(output_file, 'w') as f:
            json.dump(self.results, f, indent=2)

        print(f"✅ 结果已保存到: {output_file}")

        if not self.args.quiet:
            print("\n" + "="*60)
            print("📄 测试结果（JSON格式）")
            print("="*60)
            print(json.dumps(self.results, indent=2))


def main():
    parser = argparse.ArgumentParser(description='GPU Benchmark Tool - 独立的GPU性能测试工具')

    parser.add_argument('--output', '-o',
                        default='/results/gpu_benchmark.json',
                        help='输出文件路径 (默认: /results/gpu_benchmark.json)')

    parser.add_argument('--quick',
                        action='store_true',
                        help='快速模式（减少测试规模）')

    parser.add_argument('--quiet', '-q',
                        action='store_true',
                        help='静默模式（不输出JSON到标准输出）')

    args = parser.parse_args()

    benchmark = GPUBenchmark(args)
    benchmark.run_all_benchmarks()
    benchmark.save_results()

    sys.exit(0 if benchmark.results["status"] == "success" else 1)


if __name__ == "__main__":
    main()
