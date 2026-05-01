#!/usr/bin/env python3
"""
CPU Benchmark Tool - 独立于平台的CPU性能测试工具

支持多种CPU基准测试：
1. LINPACK - 浮点运算性能
2. CoreMark - 整数运算性能
3. STREAM - 内存带宽
4. Sysbench - CPU压力测试

输出标准JSON格式，可直接集成到工作流引擎
"""

import argparse
import json
import os
import platform
import subprocess
import sys
import time
from datetime import datetime
from typing import Dict, Any, List

import numpy as np
import psutil
import cpuinfo


class CPUBenchmark:
    """CPU基准测试主类"""

    def __init__(self, args):
        self.args = args
        self.start_time = None
        self.end_time = None
        self.results = {
            "test_id": f"cpu-benchmark-{datetime.now().strftime('%Y%m%d-%H%M%S')}",
            "test_type": "cpu_benchmark",
            "test_name": "CPU Comprehensive Benchmark",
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

    def collect_system_info(self):
        """收集系统信息"""
        print("📋 收集系统信息...")

        cpu_info = cpuinfo.get_cpu_info()

        self.results["system_info"] = {
            "hostname": platform.node(),
            "platform": platform.platform(),
            "cpu_model": cpu_info.get('brand_raw', 'Unknown'),
            "cpu_arch": platform.machine(),
            "cpu_cores_physical": psutil.cpu_count(logical=False),
            "cpu_cores_logical": psutil.cpu_count(logical=True),
            "cpu_freq_mhz": psutil.cpu_freq().current if psutil.cpu_freq() else 0,
            "memory_total_gb": round(psutil.virtual_memory().total / (1024**3), 2),
            "memory_available_gb": round(psutil.virtual_memory().available / (1024**3), 2),
        }

        print(f"  CPU型号: {self.results['system_info']['cpu_model']}")
        print(f"  CPU核心: {self.results['system_info']['cpu_cores_physical']}物理 / {self.results['system_info']['cpu_cores_logical']}逻辑")
        print(f"  内存: {self.results['system_info']['memory_total_gb']} GB")

    def run_linpack_benchmark(self) -> Dict[str, Any]:
        """运行LINPACK基准测试（模拟高性能LINPACK）"""
        print("\n🔢 运行LINPACK基准测试（浮点运算）...")

        # 使用NumPy进行大规模矩阵运算模拟LINPACK
        matrix_sizes = [1000, 2000, 5000] if not self.args.quick else [1000]
        results = []

        for size in matrix_sizes:
            print(f"  矩阵大小: {size}x{size}")

            # 生成随机矩阵
            start = time.time()
            A = np.random.rand(size, size)
            b = np.random.rand(size)

            # 求解线性方程组 Ax = b
            x = np.linalg.solve(A, b)

            # 验证结果
            residual = np.linalg.norm(A @ x - b)
            elapsed = time.time() - start

            # 计算GFLOPS
            # LINPACK操作数约为 (2/3) * n^3
            flops = (2.0 / 3.0) * (size ** 3)
            gflops = (flops / elapsed) / 1e9

            results.append({
                "matrix_size": size,
                "elapsed_seconds": round(elapsed, 3),
                "gflops": round(gflops, 2),
                "residual": float(residual)
            })

            print(f"    性能: {gflops:.2f} GFLOPS, 耗时: {elapsed:.2f}s")

        # 取最大矩阵的GFLOPS作为主要指标
        max_result = max(results, key=lambda x: x['matrix_size'])

        return {
            "primary_metric": "gflops",
            "gflops": max_result['gflops'],
            "matrix_size": max_result['matrix_size'],
            "all_results": results,
            # 基准对比（Intel Xeon Platinum 8358: ~1000 GFLOPS）
            "baseline_gflops": 1000.0,
            "performance_ratio": round(max_result['gflops'] / 1000.0, 3)
        }

    def run_coremark_benchmark(self) -> Dict[str, Any]:
        """运行CoreMark基准测试（整数运算）"""
        print("\n⚙️  运行CoreMark基准测试（整数运算）...")

        # 使用纯Python模拟CoreMark整数运算
        iterations = 100000 if not self.args.quick else 10000

        start = time.time()

        # 模拟CoreMark的核心运算：链表操作、矩阵运算、状态机、CRC
        total_score = 0

        # 1. 链表操作
        linked_list = list(range(iterations))
        linked_list.reverse()
        linked_list.sort()

        # 2. 整数矩阵运算
        matrix_a = [[i * j for j in range(100)] for i in range(100)]
        matrix_b = [[j * i for j in range(100)] for i in range(100)]

        # 矩阵乘法
        for _ in range(100):
            result = [[sum(a * b for a, b in zip(row, col)) for col in zip(*matrix_b)] for row in matrix_a]

        # 3. CRC计算
        crc_sum = 0
        for i in range(iterations):
            crc_sum = (crc_sum + i) % 65536

        total_score = crc_sum

        elapsed = time.time() - start

        # CoreMark分数 = iterations / elapsed
        coremark_score = iterations / elapsed

        print(f"  CoreMark分数: {coremark_score:.0f}")
        print(f"  耗时: {elapsed:.2f}s")

        return {
            "primary_metric": "coremark_score",
            "coremark_score": round(coremark_score, 0),
            "iterations": iterations,
            "elapsed_seconds": round(elapsed, 3),
            # 基准对比（Intel Xeon Platinum 8358单核: ~50000）
            "baseline_coremark": 50000.0,
            "performance_ratio": round(coremark_score / 50000.0, 3)
        }

    def run_stream_benchmark(self) -> Dict[str, Any]:
        """运行STREAM基准测试（内存带宽）"""
        print("\n💾 运行STREAM基准测试（内存带宽）...")

        # STREAM测试：Copy, Scale, Add, Triad
        array_size = 10000000 if not self.args.quick else 1000000  # 10M或1M元素
        iterations = 10

        print(f"  数组大小: {array_size} 元素 ({array_size * 8 / 1024 / 1024:.1f} MB)")

        a = np.random.rand(array_size)
        b = np.random.rand(array_size)
        c = np.random.rand(array_size)

        results = {}

        # Copy: c = a
        start = time.time()
        for _ in range(iterations):
            c = a.copy()
        elapsed = time.time() - start
        # 带宽 = (数据量 * 迭代次数) / 时间
        bandwidth_copy = (array_size * 8 * 2 * iterations) / elapsed / 1e9  # GB/s

        results['copy'] = {
            "bandwidth_gbps": round(bandwidth_copy, 2),
            "elapsed_seconds": round(elapsed, 3)
        }

        # Scale: b = scalar * c
        scalar = 3.0
        start = time.time()
        for _ in range(iterations):
            b = scalar * c
        elapsed = time.time() - start
        bandwidth_scale = (array_size * 8 * 2 * iterations) / elapsed / 1e9

        results['scale'] = {
            "bandwidth_gbps": round(bandwidth_scale, 2),
            "elapsed_seconds": round(elapsed, 3)
        }

        # Add: c = a + b
        start = time.time()
        for _ in range(iterations):
            c = a + b
        elapsed = time.time() - start
        bandwidth_add = (array_size * 8 * 3 * iterations) / elapsed / 1e9

        results['add'] = {
            "bandwidth_gbps": round(bandwidth_add, 2),
            "elapsed_seconds": round(elapsed, 3)
        }

        # Triad: a = b + scalar * c
        start = time.time()
        for _ in range(iterations):
            a = b + scalar * c
        elapsed = time.time() - start
        bandwidth_triad = (array_size * 8 * 3 * iterations) / elapsed / 1e9

        results['triad'] = {
            "bandwidth_gbps": round(bandwidth_triad, 2),
            "elapsed_seconds": round(elapsed, 3)
        }

        # 平均带宽
        avg_bandwidth = np.mean([results[k]['bandwidth_gbps'] for k in results])

        print(f"  Copy:  {results['copy']['bandwidth_gbps']:.2f} GB/s")
        print(f"  Scale: {results['scale']['bandwidth_gbps']:.2f} GB/s")
        print(f"  Add:   {results['add']['bandwidth_gbps']:.2f} GB/s")
        print(f"  Triad: {results['triad']['bandwidth_gbps']:.2f} GB/s")
        print(f"  平均:  {avg_bandwidth:.2f} GB/s")

        return {
            "primary_metric": "avg_bandwidth_gbps",
            "avg_bandwidth_gbps": round(avg_bandwidth, 2),
            "operations": results,
            # 基准对比（DDR4-3200: ~50 GB/s per channel）
            "baseline_bandwidth_gbps": 50.0,
            "performance_ratio": round(avg_bandwidth / 50.0, 3)
        }

    def run_sysbench_cpu(self) -> Dict[str, Any]:
        """运行Sysbench CPU压力测试"""
        print("\n⚡ 运行Sysbench CPU压力测试...")

        try:
            # 使用sysbench进行CPU素数计算测试
            duration = self.args.duration if self.args.duration else 30
            threads = psutil.cpu_count(logical=True)

            print(f"  线程数: {threads}")
            print(f"  测试时长: {duration}秒")

            cmd = [
                "sysbench",
                "cpu",
                f"--cpu-max-prime=20000",
                f"--threads={threads}",
                f"--time={duration}",
                "run"
            ]

            result = subprocess.run(cmd, capture_output=True, text=True, timeout=duration + 10)

            # 解析输出
            output = result.stdout

            events_per_second = 0.0
            total_time = 0.0

            for line in output.split('\n'):
                if 'events per second:' in line:
                    events_per_second = float(line.split(':')[1].strip())
                elif 'total time:' in line:
                    total_time = float(line.split(':')[1].strip().rstrip('s'))

            print(f"  事件/秒: {events_per_second:.2f}")
            print(f"  总耗时: {total_time:.2f}s")

            return {
                "primary_metric": "events_per_second",
                "events_per_second": round(events_per_second, 2),
                "total_time_seconds": round(total_time, 2),
                "threads": threads,
                # 基准对比（32核Xeon: ~10000 events/s）
                "baseline_events_per_second": 10000.0,
                "performance_ratio": round(events_per_second / 10000.0, 3)
            }

        except subprocess.TimeoutExpired:
            print("  ⚠️  Sysbench超时")
            return {"error": "timeout"}
        except FileNotFoundError:
            print("  ⚠️  Sysbench未安装，跳过此测试")
            return {"error": "sysbench not found"}
        except Exception as e:
            print(f"  ⚠️  Sysbench测试失败: {e}")
            return {"error": str(e)}

    def run_all_benchmarks(self):
        """运行所有基准测试"""
        print("="*60)
        print("🚀 开始CPU基准测试")
        print("="*60)

        self.start_time = datetime.utcnow()
        self.results["start_time"] = self.start_time.isoformat() + "Z"

        try:
            # 收集系统信息
            self.collect_system_info()

            # 运行各项测试
            print("\n" + "="*60)
            self.results["details"]["linpack"] = self.run_linpack_benchmark()

            print("\n" + "="*60)
            self.results["details"]["coremark"] = self.run_coremark_benchmark()

            print("\n" + "="*60)
            self.results["details"]["stream"] = self.run_stream_benchmark()

            print("\n" + "="*60)
            sysbench_result = self.run_sysbench_cpu()
            if "error" not in sysbench_result:
                self.results["details"]["sysbench"] = sysbench_result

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
        linpack_gflops = details.get("linpack", {}).get("gflops", 0)
        coremark_score = details.get("coremark", {}).get("coremark_score", 0)
        stream_bandwidth = details.get("stream", {}).get("avg_bandwidth_gbps", 0)
        sysbench_eps = details.get("sysbench", {}).get("events_per_second", 0)

        # 计算综合评分（0-100）
        # 基于各项测试的性能比例
        linpack_ratio = details.get("linpack", {}).get("performance_ratio", 0)
        coremark_ratio = details.get("coremark", {}).get("performance_ratio", 0)
        stream_ratio = details.get("stream", {}).get("performance_ratio", 0)
        sysbench_ratio = details.get("sysbench", {}).get("performance_ratio", 0) if "sysbench" in details else 0

        # 权重：LINPACK(40%), CoreMark(30%), STREAM(20%), Sysbench(10%)
        if sysbench_ratio > 0:
            overall_score = (
                linpack_ratio * 40 +
                coremark_ratio * 30 +
                stream_ratio * 20 +
                sysbench_ratio * 10
            )
        else:
            # 如果没有sysbench，重新分配权重
            overall_score = (
                linpack_ratio * 45 +
                coremark_ratio * 35 +
                stream_ratio * 20
            )

        overall_score = min(100, overall_score * 100)  # 转换为0-100分

        self.results["metrics"] = {
            "overall_score": round(overall_score, 2),
            "linpack_gflops": linpack_gflops,
            "coremark_score": coremark_score,
            "stream_bandwidth_gbps": stream_bandwidth,
            "sysbench_events_per_second": sysbench_eps if sysbench_eps > 0 else None,
            "performance_ratios": {
                "linpack": linpack_ratio,
                "coremark": coremark_ratio,
                "stream": stream_ratio,
                "sysbench": sysbench_ratio if sysbench_ratio > 0 else None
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
        print(f"  LINPACK:  {linpack_gflops:.2f} GFLOPS (基准比例: {linpack_ratio:.2f}x)")
        print(f"  CoreMark: {coremark_score:.0f} (基准比例: {coremark_ratio:.2f}x)")
        print(f"  STREAM:   {stream_bandwidth:.2f} GB/s (基准比例: {stream_ratio:.2f}x)")
        if sysbench_eps > 0:
            print(f"  Sysbench: {sysbench_eps:.2f} events/s (基准比例: {sysbench_ratio:.2f}x)")

    def save_results(self):
        """保存测试结果"""
        print("\n" + "="*60)
        print("💾 保存测试结果")
        print("="*60)

        # 输出到文件
        output_file = self.args.output
        os.makedirs(os.path.dirname(output_file) if os.path.dirname(output_file) else '.', exist_ok=True)

        with open(output_file, 'w') as f:
            json.dump(self.results, f, indent=2)

        print(f"✅ 结果已保存到: {output_file}")

        # 同时输出到标准输出（JSON Lines格式，便于日志收集）
        if not self.args.quiet:
            print("\n" + "="*60)
            print("📄 测试结果（JSON格式）")
            print("="*60)
            print(json.dumps(self.results, indent=2))


def main():
    parser = argparse.ArgumentParser(description='CPU Benchmark Tool - 独立的CPU性能测试工具')

    parser.add_argument('--output', '-o',
                        default='/results/cpu_benchmark.json',
                        help='输出文件路径 (默认: /results/cpu_benchmark.json)')

    parser.add_argument('--duration', '-d',
                        type=int,
                        default=30,
                        help='Sysbench测试时长（秒）(默认: 30)')

    parser.add_argument('--quick',
                        action='store_true',
                        help='快速模式（减少测试规模，适合快速验证）')

    parser.add_argument('--quiet', '-q',
                        action='store_true',
                        help='静默模式（不输出JSON到标准输出）')

    args = parser.parse_args()

    # 创建并运行基准测试
    benchmark = CPUBenchmark(args)
    benchmark.run_all_benchmarks()
    benchmark.save_results()

    # 返回状态码
    sys.exit(0 if benchmark.results["status"] == "success" else 1)


if __name__ == "__main__":
    main()
