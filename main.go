package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"ad-aggregator/output"
	"ad-aggregator/processor"
)

func main() {
	inputPath := flag.String("input", "", "Path to input CSV file (required)")
	outputDir := flag.String("output", "results/", "Path to output directory")
	flag.Parse()

	if *inputPath == "" {
		fmt.Fprintln(os.Stderr, "error: --input flag is required")
		flag.Usage()
		os.Exit(1)
	}

	f, err := os.Open(*inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: cannot open file %s: %v\n", *inputPath, err)
		os.Exit(1)
	}
	defer f.Close()

	// Force GC before measuring to get a cleaner baseline
	runtime.GC()
	var memBefore runtime.MemStats
	runtime.ReadMemStats(&memBefore)

	start := time.Now()

	result, err := processor.Aggregate(f)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: aggregation failed: %v\n", err)
		os.Exit(1)
	}

	topCTR := processor.TopCTR(result.Stats, 10)
	topCPA := processor.TopCPA(result.Stats, 10)

	ctrPath := filepath.Join(*outputDir, "top10_ctr.csv")
	if err := output.WriteCSV(ctrPath, topCTR); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to write %s: %v\n", ctrPath, err)
		os.Exit(1)
	}

	cpaPath := filepath.Join(*outputDir, "top10_cpa.csv")
	if err := output.WriteCSV(cpaPath, topCPA); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to write %s: %v\n", cpaPath, err)
		os.Exit(1)
	}

	elapsed := time.Since(start)

	// Memory stats
	runtime.GC()
	var memAfter runtime.MemStats
	runtime.ReadMemStats(&memAfter)

	fmt.Println("=== Ad Performance Aggregator ===")
	fmt.Printf("Input:            %s\n", *inputPath)
	fmt.Printf("Total rows:       %d\n", result.TotalRows)
	fmt.Printf("Skipped rows:     %d\n", result.SkippedRows)
	fmt.Printf("Unique campaigns: %d\n", len(result.Stats))
	fmt.Printf("Processing time:  %s\n", elapsed.Round(time.Millisecond))
	fmt.Printf("Heap alloc:       %.2f MB\n", float64(memAfter.Alloc)/1024/1024)
	fmt.Printf("Total alloc:      %.2f MB\n", float64(memAfter.TotalAlloc)/1024/1024)
	fmt.Printf("Sys memory:       %.2f MB\n", float64(memAfter.Sys)/1024/1024)
	fmt.Printf("Output:           %s, %s\n", ctrPath, cpaPath)
}
