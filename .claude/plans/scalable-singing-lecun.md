# Plan: Ad Performance Aggregator CLI (Go)

## Context
Challenge FV-SEC001: Xây dựng CLI tool bằng Go để xử lý file CSV ~1GB chứa ad performance data, aggregate theo `campaign_id`, xuất top 10 CTR cao nhất và top 10 CPA thấp nhất.

## Project Structure
```
ad-aggregator/
  main.go                 # Entry point, CLI flags (flag stdlib)
  processor/
    models.go             # Struct CampaignStats
    aggregator.go         # Core: đọc CSV streaming + aggregate
  output/
    writer.go             # Ghi CSV output (top10_ctr.csv, top10_cpa.csv)
  tests/
    aggregator_test.go    # Unit tests
  go.mod
```

## Step-by-step Implementation

### Step 1: `go.mod`
- Module: `ad-aggregator`
- Go 1.22+

### Step 2: `processor/models.go`
```go
type CampaignStats struct {
    CampaignID       string
    TotalImpressions int64
    TotalClicks      int64
    TotalSpend       float64
    TotalConversions int64
}
// Methods: CTR() float64, CPA() *float64 (nil nếu conversions=0)
```

### Step 3: `processor/aggregator.go` — Core logic
- Nhận `io.Reader`, trả `map[string]*CampaignStats`
- Dùng `csv.NewReader` wrap `bufio.NewReader` (buffer 1MB) → đọc từng dòng, **không load hết vào RAM**
- Skip header row
- Parse mỗi row: `campaign_id`(string), `impressions`(int64), `clicks`(int64), `spend`(float64), `conversions`(int64)
- Accumulate vào `map[string]*CampaignStats`
- Xử lý lỗi: skip malformed rows (log warning), handle strconv errors
- Trả về map + error

### Step 4: `processor/aggregator.go` — Top 10 functions
- `TopCTR(stats map[string]*CampaignStats, n int) []*CampaignStats`
  - Lọc campaigns có `TotalImpressions > 0`
  - Sort descending theo CTR
  - Trả top n
- `TopCPA(stats map[string]*CampaignStats, n int) []*CampaignStats`
  - Lọc campaigns có `TotalConversions > 0` (loại conversions=0)
  - Sort ascending theo CPA
  - Trả top n

### Step 5: `output/writer.go`
- `WriteCSV(filepath string, campaigns []*CampaignStats) error`
- Header: `campaign_id,total_impressions,total_clicks,total_spend,total_conversions,CTR,CPA`
- Format: CTR 4 decimal places, CPA 2 decimal places
- Dùng `csv.Writer`

### Step 6: `main.go`
- CLI flags: `--input` (required), `--output` (default `results/`)
- Validate input file exists
- Mở file → gọi `processor.Aggregate(reader)`
- Gọi `TopCTR`, `TopCPA`
- Gọi `output.WriteCSV` cho mỗi file
- In processing time (`time.Since`) và peak memory (`runtime.MemStats`)
- Exit code 1 nếu lỗi

### Step 7: `tests/aggregator_test.go`
- Test aggregate với CSV nhỏ in-memory
- Test CTR calculation đúng
- Test CPA calculation, edge case conversions=0 → bị loại khỏi top CPA
- Test malformed rows bị skip
- Test empty input

### Step 8: Cross-compile binaries → `dist/`
```bash
GOOS=linux   GOARCH=amd64 go build -o dist/aggregator-linux-amd64 .
GOOS=darwin  GOARCH=arm64 go build -o dist/aggregator-macos-arm64 .
GOOS=darwin  GOARCH=amd64 go build -o dist/aggregator-macos-amd64 .
GOOS=windows GOARCH=amd64 go build -o dist/aggregator-windows-amd64.exe .
```

### Step 9: Run với actual data
- Unzip `ad_data.csv.zip` → `ad_data.csv`
- Chạy: `go run main.go --input ../ad_data.csv --output ../results/`
- Verify output files

### Step 10: README.md + PROMPTS.md
- README: setup, run instructions, libraries (stdlib only), processing time, peak memory
- PROMPTS.md: raw prompts

## Error Handling (Chi tiết)

### Input validation
- **Missing/invalid `--input` flag** → in usage message, exit code 1
- **File không tồn tại** → `os.Open` error → in rõ ràng "cannot open file: <path>: <error>", exit 1
- **Output directory không tồn tại** → tự tạo bằng `os.MkdirAll` với permission 0755

### CSV parsing errors
- **Header row sai format / thiếu columns** → fatal error, exit 1 (vì không thể xác định column mapping)
- **Row thiếu fields** (len < 6) → skip row, log warning kèm line number
- **Malformed number** (impressions, clicks, spend, conversions parse fail) → skip row, log warning kèm line number và giá trị lỗi
- **Negative values** cho impressions/clicks/conversions → skip row, log warning
- **Empty campaign_id** → skip row

### Aggregation edge cases
- **CTR: impressions = 0** → CTR = 0 (tránh division by zero), campaign vẫn được tính nhưng sẽ bị lọc khi rank top CTR
- **CPA: conversions = 0** → CPA = nil/skip, campaign bị loại khỏi top CPA list
- **Ít hơn 10 campaigns** → trả bao nhiêu có bấy nhiêu (không pad)

### Output errors
- **Không thể tạo/write output file** → fatal error, exit 1

### Logging
- Dùng `log.Printf` cho warnings (malformed rows)
- Cuối chương trình in summary: total rows processed, total rows skipped, total campaigns found
- Tất cả error messages ra stderr, output data ra stdout/file

## Memory Optimization (Chi tiết)

### Streaming Architecture
- **bufio.Reader** với buffer 1MB (thay vì default 4KB) → giảm syscall I/O
- **csv.Reader** đọc từng record → memory cho CSV parsing = O(1 row) ≈ vài trăm bytes
- **Không dùng `csv.ReadAll()`** — tuyệt đối không load toàn bộ file vào RAM

### In-memory footprint
- `map[string]*CampaignStats` — chỉ lưu aggregate data, mỗi campaign ~80 bytes
- Với ~1000 unique campaigns → map ≈ 80KB (không đáng kể)
- Worst case 1M unique campaigns → ~80MB (vẫn chấp nhận được)

### Tối ưu thêm
- **Reuse csv record**: `csv.Reader.ReuseRecord = true` → tránh allocate slice mới mỗi row
- **Pre-allocate map**: nếu biết trước số campaigns, dùng `make(map[string]*CampaignStats, estimatedSize)`
- **sort.Slice in-place** trên slice → không allocate thêm

### Memory measurement
- Dùng `runtime.ReadMemStats()` trước và sau processing
- Report: `Alloc` (current heap), `TotalAlloc` (cumulative), `Sys` (OS memory)
- In ra cuối chương trình kèm processing time

### Expected performance
- File 1GB, ~20M rows → processing time ~10-20s (single thread, Go csv.Reader)
- Peak memory: ~50-100MB (phụ thuộc số unique campaigns)

## Key Design Decisions
- **Stdlib only** — không dùng external dependencies (cobra, etc.), dùng `flag` package
- **Streaming read** — `bufio.Reader` + `csv.Reader` từng dòng, memory O(unique campaigns) không phải O(file size)
- **ReuseRecord = true** — giảm GC pressure đáng kể khi đọc hàng triệu rows
- **No goroutines** — với I/O-bound CSV read trên 1 file, single-thread đủ nhanh và đơn giản hơn. Pipeline goroutine chỉ thêm complexity mà không tăng throughput (bottleneck là disk I/O)
- **sort.Slice** — cho top 10, đơn giản và đủ nhanh

## Verification
1. `cd ad-aggregator && go test ./...` — all tests pass
2. `go run main.go --input ../ad_data.csv --output ../results/` — chạy thành công, in time + memory
3. Check `results/top10_ctr.csv` và `results/top10_cpa.csv` có đúng format
4. Cross-compile binaries, test binary trên macOS
