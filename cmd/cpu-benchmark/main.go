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
	outputPath = flag.String("output", "/results/cpu_benchmark.json", "Output path for benchmark results")
	verbose    = flag.Bool("verbose", true, "Enable verbose output")
)

func main() {
	flag.Parse()

	fmt.Println("=== CogniNexus CPU Benchmark ===")
	fmt.Println()

	// Create benchmark instance
	bench := benchmark.NewCPUBenchmark()

	fmt.Printf("CPU Cores: %d\n", bench.cores)
	fmt.Printf("CPU Threads: %d\n", bench.threads)
	fmt.Printf("CPU Model: %s\n\n", bench.model)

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

func printResults(result *benchmark.CPUBenchmarkResult) {
	fmt.Println("\n=== Benchmark Results ===")
	fmt.Println()

	tests := []struct {
		name string
		unit string
		key  string
	}{
		{"Integer Operations", "MIPS", "integer_mips"},
		{"Floating Point", "MFLOPS", "float_mflops"},
		{"Memory Bandwidth", "GB/s", "memory_bandwidth_gbs"},
		{"Cache Latency", "ns", "cache_latency_ns"},
		{"Cryptographic (SHA256)", "MB/s", "crypto_sha256_mbs"},
		{"Matrix Multiplication", "GFLOPS", "matrix_gflops"},
		{"Prime Calculation", "primes/sec", "primes_per_sec"},
	}

	for _, test := range tests {
		if value, ok := result.Tests[test.key]; ok {
			fmt.Printf("%-30s: %12.2f %s\n", test.name, value, test.unit)
		}
	}

	fmt.Println()
	fmt.Printf("Duration: %.2f seconds\n", result.DurationSeconds)
}

func saveResults(result *benchmark.CPUBenchmarkResult, outputPath string) error {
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
