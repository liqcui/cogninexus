package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/liqcui/cogninexus/pkg/benchmark"
)

var (
	outputPath = flag.String("output", "/results/gpu_benchmark.json", "Output path for benchmark results")
	verbose    = flag.Bool("verbose", true, "Enable verbose output")
)

func main() {
	flag.Parse()

	fmt.Println("=== CogniNexus GPU Benchmark ===")
	fmt.Println()

	// Create benchmark instance
	bench, err := benchmark.NewGPUBenchmark()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize GPU benchmark: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Detected %d GPU(s)\n\n", len(bench.gpuInfos))

	// Print GPU information
	for i, gpu := range bench.gpuInfos {
		fmt.Printf("GPU %d:\n", i)
		fmt.Printf("  Name: %s\n", gpu.Name)
		fmt.Printf("  Memory: %d MB\n", gpu.TotalMemoryMB)
		fmt.Printf("  Compute Capability: %s\n", gpu.ComputeCapability)
		fmt.Printf("  Clock Rate: %d MHz\n\n", gpu.ClockRateMHz)
	}

	// Run benchmarks
	ctx := context.Background()
	result, err := bench.Run(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Benchmark failed: %v\n", err)
		os.Exit(1)
	}

	// Print results
	printResults(result)

	// Save to file
	if err := saveResults(result, *outputPath); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to save results: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n✅ Results saved to: %s\n", *outputPath)
	fmt.Printf("📊 Overall Score: %.2f\n", result.OverallScore)
}

func printResults(result *benchmark.GPUBenchmarkResult) {
	fmt.Println("\n=== Benchmark Results (Averaged Across GPUs) ===")
	fmt.Println()

	tests := []struct {
		name string
		unit string
		key  string
	}{
		{"Memory Bandwidth", "GB/s", "memory_bandwidth_gbs"},
		{"Compute (FP32)", "TFLOPS", "compute_tflops_fp32"},
		{"Matrix Multiply (GEMM)", "TFLOPS", "gemm_tflops"},
		{"Memory Copy (H2D)", "GB/s", "memory_copy_h2d_gbs"},
		{"Memory Copy (D2H)", "GB/s", "memory_copy_d2h_gbs"},
		{"Stability Score", "", "stability_score"},
	}

	for _, test := range tests {
		if value, ok := result.Tests[test.key]; ok {
			if test.unit != "" {
				fmt.Printf("%-30s: %12.2f %s\n", test.name, value, test.unit)
			} else {
				fmt.Printf("%-30s: %12.2f\n", test.name, value)
			}
		}
	}

	// Print per-GPU results if verbose
	if *verbose && result.GPUCount > 1 {
		fmt.Println("\n=== Per-GPU Results ===")
		for gpuIdx := 0; gpuIdx < result.GPUCount; gpuIdx++ {
			fmt.Printf("\nGPU %d (%s):\n", gpuIdx, result.GPUs[gpuIdx].Name)
			for _, test := range tests {
				if value, ok := result.PerGPUTests[gpuIdx][test.key]; ok {
					if test.unit != "" {
						fmt.Printf("  %-28s: %12.2f %s\n", test.name, value, test.unit)
					} else {
						fmt.Printf("  %-28s: %12.2f\n", test.name, value)
					}
				}
			}
		}
	}

	fmt.Println()
	fmt.Printf("Duration: %.2f seconds\n", result.DurationSeconds)
}

func saveResults(result *benchmark.GPUBenchmarkResult, outputPath string) error {
	// Ensure output directory exists
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	// Marshal to JSON
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal JSON: %w", err)
	}

	// Write to file
	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	return nil
}
