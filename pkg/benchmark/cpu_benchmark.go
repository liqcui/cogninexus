package benchmark

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"runtime"
	"sync"
	"time"
)

// CPUBenchmarkResult represents CPU benchmark results
type CPUBenchmarkResult struct {
	CPUModel          string             `json:"cpu_model"`
	CPUCores          int                `json:"cpu_cores"`
	CPUThreads        int                `json:"cpu_threads"`
	Tests             map[string]float64 `json:"tests"`
	OverallScore      float64            `json:"overall_score"`
	Timestamp         time.Time          `json:"timestamp"`
	DurationSeconds   float64            `json:"duration_seconds"`
}

// CPUBenchmark performs comprehensive CPU benchmarking
type CPUBenchmark struct {
	cores   int
	threads int
	model   string
}

// NewCPUBenchmark creates a new CPU benchmark instance
func NewCPUBenchmark() *CPUBenchmark {
	return &CPUBenchmark{
		cores:   runtime.NumCPU(),
		threads: runtime.GOMAXPROCS(0),
		model:   getCPUModel(),
	}
}

// Run executes all CPU benchmarks
func (b *CPUBenchmark) Run(ctx context.Context) (*CPUBenchmarkResult, error) {
	startTime := time.Now()

	result := &CPUBenchmarkResult{
		CPUModel:   b.model,
		CPUCores:   b.cores,
		CPUThreads: b.threads,
		Tests:      make(map[string]float64),
		Timestamp:  startTime,
	}

	// Test 1: Integer arithmetic (MIPS - Million Instructions Per Second)
	fmt.Println("Running integer arithmetic test...")
	result.Tests["integer_mips"], _ = b.benchmarkIntegerArithmetic(ctx)

	// Test 2: Floating point operations (MFLOPS)
	fmt.Println("Running floating point test...")
	result.Tests["float_mflops"], _ = b.benchmarkFloatingPoint(ctx)

	// Test 3: Memory bandwidth (GB/s)
	fmt.Println("Running memory bandwidth test...")
	result.Tests["memory_bandwidth_gbs"], _ = b.benchmarkMemoryBandwidth(ctx)

	// Test 4: Cache performance (ns)
	fmt.Println("Running cache latency test...")
	result.Tests["cache_latency_ns"], _ = b.benchmarkCacheLatency(ctx)

	// Test 5: Cryptographic operations (SHA256 MB/s)
	fmt.Println("Running cryptographic test...")
	result.Tests["crypto_sha256_mbs"], _ = b.benchmarkCrypto(ctx)

	// Test 6: Matrix multiplication (GFLOPS)
	fmt.Println("Running matrix multiplication test...")
	result.Tests["matrix_gflops"], _ = b.benchmarkMatrixMultiply(ctx)

	// Test 7: Prime number calculation (primes/sec)
	fmt.Println("Running prime number test...")
	result.Tests["primes_per_sec"], _ = b.benchmarkPrimes(ctx)

	// Calculate overall score (weighted average)
	result.OverallScore = b.calculateOverallScore(result.Tests)
	result.DurationSeconds = time.Since(startTime).Seconds()

	return result, nil
}

// benchmarkIntegerArithmetic tests integer operations
func (b *CPUBenchmark) benchmarkIntegerArithmetic(ctx context.Context) (float64, error) {
	const iterations = 100_000_000
	const duration = 5 * time.Second

	var wg sync.WaitGroup
	opsPerThread := make([]int64, b.threads)

	startTime := time.Now()
	deadline := startTime.Add(duration)

	for t := 0; t < b.threads; t++ {
		wg.Add(1)
		go func(threadID int) {
			defer wg.Done()

			var result int64 = 1
			ops := int64(0)

			for time.Now().Before(deadline) {
				for i := 0; i < 1000; i++ {
					result = result * 7
					result = result + 13
					result = result % 1000000007
					ops++
				}
			}

			opsPerThread[threadID] = ops
		}(t)
	}

	wg.Wait()
	elapsed := time.Since(startTime).Seconds()

	totalOps := int64(0)
	for _, ops := range opsPerThread {
		totalOps += ops
	}

	mips := float64(totalOps) / elapsed / 1_000_000
	return mips, nil
}

// benchmarkFloatingPoint tests floating point operations
func (b *CPUBenchmark) benchmarkFloatingPoint(ctx context.Context) (float64, error) {
	const duration = 5 * time.Second

	var wg sync.WaitGroup
	opsPerThread := make([]int64, b.threads)

	startTime := time.Now()
	deadline := startTime.Add(duration)

	for t := 0; t < b.threads; t++ {
		wg.Add(1)
		go func(threadID int) {
			defer wg.Done()

			var result float64 = 1.0
			ops := int64(0)

			for time.Now().Before(deadline) {
				for i := 0; i < 1000; i++ {
					result = result * 1.000001
					result = result + 0.000001
					result = math.Sqrt(result)
					result = math.Sin(result)
					ops += 4 // 4 floating point operations
				}
			}

			opsPerThread[threadID] = ops
		}(t)
	}

	wg.Wait()
	elapsed := time.Since(startTime).Seconds()

	totalOps := int64(0)
	for _, ops := range opsPerThread {
		totalOps += ops
	}

	mflops := float64(totalOps) / elapsed / 1_000_000
	return mflops, nil
}

// benchmarkMemoryBandwidth tests memory bandwidth
func (b *CPUBenchmark) benchmarkMemoryBandwidth(ctx context.Context) (float64, error) {
	const arraySize = 128 * 1024 * 1024 // 128MB per thread
	const iterations = 10

	var wg sync.WaitGroup
	bandwidthPerThread := make([]float64, b.threads)

	for t := 0; t < b.threads; t++ {
		wg.Add(1)
		go func(threadID int) {
			defer wg.Done()

			// Allocate arrays
			src := make([]byte, arraySize)
			dst := make([]byte, arraySize)

			// Initialize source with random data
			rand.Read(src)

			startTime := time.Now()

			// Copy operations
			for i := 0; i < iterations; i++ {
				copy(dst, src)
			}

			elapsed := time.Since(startTime).Seconds()
			bytesTransferred := float64(arraySize * iterations * 2) // read + write
			bandwidthPerThread[threadID] = bytesTransferred / elapsed / 1_000_000_000 // GB/s
		}(t)
	}

	wg.Wait()

	totalBandwidth := 0.0
	for _, bw := range bandwidthPerThread {
		totalBandwidth += bw
	}

	return totalBandwidth, nil
}

// benchmarkCacheLatency tests cache access latency
func (b *CPUBenchmark) benchmarkCacheLatency(ctx context.Context) (float64, error) {
	const arraySize = 256 * 1024 // 256KB (L2 cache size)
	const accesses = 10_000_000

	array := make([]int, arraySize/8)
	for i := range array {
		array[i] = (i + 1) % len(array)
	}

	startTime := time.Now()

	index := 0
	for i := 0; i < accesses; i++ {
		index = array[index]
	}

	elapsed := time.Since(startTime).Nanoseconds()
	latencyNs := float64(elapsed) / float64(accesses)

	// Prevent compiler optimization
	runtime.KeepAlive(index)

	return latencyNs, nil
}

// benchmarkCrypto tests cryptographic performance
func (b *CPUBenchmark) benchmarkCrypto(ctx context.Context) (float64, error) {
	const dataSize = 16 * 1024 * 1024 // 16MB per thread
	const duration = 5 * time.Second

	var wg sync.WaitGroup
	throughputPerThread := make([]float64, b.threads)

	for t := 0; t < b.threads; t++ {
		wg.Add(1)
		go func(threadID int) {
			defer wg.Done()

			data := make([]byte, dataSize)
			rand.Read(data)

			startTime := time.Now()
			deadline := startTime.Add(duration)
			bytesHashed := int64(0)

			for time.Now().Before(deadline) {
				hash := sha256.Sum256(data)
				bytesHashed += int64(len(data))
				runtime.KeepAlive(hash)
			}

			elapsed := time.Since(startTime).Seconds()
			throughputPerThread[threadID] = float64(bytesHashed) / elapsed / 1_000_000 // MB/s
		}(t)
	}

	wg.Wait()

	totalThroughput := 0.0
	for _, tp := range throughputPerThread {
		totalThroughput += tp
	}

	return totalThroughput, nil
}

// benchmarkMatrixMultiply tests matrix multiplication performance
func (b *CPUBenchmark) benchmarkMatrixMultiply(ctx context.Context) (float64, error) {
	const matrixSize = 512
	const iterations = 5

	// Allocate matrices
	a := make([][]float64, matrixSize)
	b := make([][]float64, matrixSize)
	c := make([][]float64, matrixSize)

	for i := 0; i < matrixSize; i++ {
		a[i] = make([]float64, matrixSize)
		b[i] = make([]float64, matrixSize)
		c[i] = make([]float64, matrixSize)

		for j := 0; j < matrixSize; j++ {
			a[i][j] = rand.Float64()
			b[i][j] = rand.Float64()
		}
	}

	startTime := time.Now()

	for iter := 0; iter < iterations; iter++ {
		// Parallel matrix multiplication
		var wg sync.WaitGroup
		rowsPerThread := matrixSize / b.threads

		for t := 0; t < b.threads; t++ {
			wg.Add(1)
			startRow := t * rowsPerThread
			endRow := startRow + rowsPerThread
			if t == b.threads-1 {
				endRow = matrixSize
			}

			go func(start, end int) {
				defer wg.Done()
				for i := start; i < end; i++ {
					for j := 0; j < matrixSize; j++ {
						sum := 0.0
						for k := 0; k < matrixSize; k++ {
							sum += a[i][k] * b[k][j]
						}
						c[i][j] = sum
					}
				}
			}(startRow, endRow)
		}

		wg.Wait()
	}

	elapsed := time.Since(startTime).Seconds()

	// Calculate GFLOPS
	// Matrix multiplication: 2*N^3 floating point operations
	totalOps := float64(2 * matrixSize * matrixSize * matrixSize * iterations)
	gflops := totalOps / elapsed / 1_000_000_000

	return gflops, nil
}

// benchmarkPrimes tests prime number calculation
func (b *CPUBenchmark) benchmarkPrimes(ctx context.Context) (float64, error) {
	const maxNumber = 1_000_000
	const duration = 5 * time.Second

	var wg sync.WaitGroup
	primesPerThread := make([]int, b.threads)

	startTime := time.Now()
	deadline := startTime.Add(duration)

	for t := 0; t < b.threads; t++ {
		wg.Add(1)
		go func(threadID int) {
			defer wg.Done()

			primeCount := 0

			for time.Now().Before(deadline) {
				for n := 2; n < maxNumber; n++ {
					if isPrime(n) {
						primeCount++
					}
				}
			}

			primesPerThread[threadID] = primeCount
		}(t)
	}

	wg.Wait()
	elapsed := time.Since(startTime).Seconds()

	totalPrimes := 0
	for _, count := range primesPerThread {
		totalPrimes += count
	}

	primesPerSec := float64(totalPrimes) / elapsed
	return primesPerSec, nil
}

// isPrime checks if a number is prime
func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}

	sqrt := int(math.Sqrt(float64(n)))
	for i := 3; i <= sqrt; i += 2 {
		if n%i == 0 {
			return false
		}
	}

	return true
}

// calculateOverallScore computes weighted average score
func (b *CPUBenchmark) calculateOverallScore(tests map[string]float64) float64 {
	weights := map[string]float64{
		"integer_mips":         0.15,
		"float_mflops":         0.20,
		"memory_bandwidth_gbs": 0.15,
		"cache_latency_ns":     0.10,
		"crypto_sha256_mbs":    0.10,
		"matrix_gflops":        0.20,
		"primes_per_sec":       0.10,
	}

	// Normalize scores (example baseline values)
	baselines := map[string]float64{
		"integer_mips":         10000.0,
		"float_mflops":         5000.0,
		"memory_bandwidth_gbs": 50.0,
		"cache_latency_ns":     10.0,
		"crypto_sha256_mbs":    500.0,
		"matrix_gflops":        100.0,
		"primes_per_sec":       50000.0,
	}

	score := 0.0
	for testName, value := range tests {
		if baseline, ok := baselines[testName]; ok {
			normalized := (value / baseline) * 100.0

			// Cache latency: lower is better
			if testName == "cache_latency_ns" {
				normalized = (baseline / value) * 100.0
			}

			score += normalized * weights[testName]
		}
	}

	return score
}

// ExportJSON exports results to JSON format
func (r *CPUBenchmarkResult) ExportJSON(filepath string) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal JSON: %w", err)
	}

	return writeFile(filepath, data)
}

// getCPUModel returns CPU model name
func getCPUModel() string {
	// Simplified - in production, read from /proc/cpuinfo on Linux
	return fmt.Sprintf("CPU-%dC-%dT", runtime.NumCPU(), runtime.GOMAXPROCS(0))
}

// writeFile writes data to file
func writeFile(filepath string, data []byte) error {
	// Placeholder - implement file writing
	fmt.Printf("Writing results to %s\n", filepath)
	return nil
}
