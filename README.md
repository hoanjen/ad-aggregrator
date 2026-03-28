# Ad Performance Aggregator

CLI tool that processes a large CSV file (~1GB) of advertising performance data, aggregates metrics by `campaign_id`, and outputs the top 10 campaigns by CTR and top 10 by CPA.

## Setup

### Prerequisites
- Go 1.22+ (for building from source)
- OR use prebuilt binaries in `dist/` (no Go required)

### Build from source
```bash
cd ad-aggregator
go build -o aggregator .
```

## Usage

```bash
# Using Go
go run main.go --input ad_data.csv --output results/

# Using prebuilt binary (macOS Apple Silicon)
./dist/aggregator-macos-arm64 --input ad_data.csv --output results/

# Using prebuilt binary (Linux)
./dist/aggregator-linux-amd64 --input ad_data.csv --output results/

# Using prebuilt binary (Windows)
dist\aggregator-windows-amd64.exe --input ad_data.csv --output results/
```

### CLI Flags
| Flag       | Required | Default    | Description              |
|------------|----------|------------|--------------------------|
| `--input`  | Yes      | —          | Path to input CSV file   |
| `--output` | No       | `results/` | Path to output directory |

## Output

- `results/top10_ctr.csv` — Top 10 campaigns with highest CTR
- `results/top10_cpa.csv` — Top 10 campaigns with lowest CPA (excludes campaigns with 0 conversions)

### Formulas
- **CTR** = total_clicks / total_impressions
- **CPA** = total_spend / total_conversions (nil if conversions = 0)

## Libraries Used

**Standard library only** — no external dependencies:
- `encoding/csv` — CSV parsing and writing
- `bufio` — Buffered I/O (1MB buffer for streaming)
- `flag` — CLI argument parsing
- `sort` — Sorting for top-N selection
- `runtime` — Memory usage measurement
- `strconv`, `fmt`, `log`, `os`, `io`, `path/filepath`, `time`

## Performance & Memory

### Architecture
- **Streaming read**: `bufio.Reader` (1MB buffer) + `csv.Reader` reads one row at a time — never loads entire file into RAM
- **`csv.ReuseRecord = true`**: Reuses the underlying slice between reads, reducing GC pressure significantly on millions of rows
- **Memory complexity**: O(unique campaigns), not O(file size). Each campaign entry is ~80 bytes
- **Single-pass aggregation**: One pass through the file, accumulating into a `map[string]*CampaignStats`

### Error Handling & Validation
- Invalid header → fatal error with clear message
- Malformed rows → skipped with warning including **line number, column index, column name**, e.g.:
  ```
  warning: line 6, col 4 (clicks): invalid value "964.4": strconv.ParseInt: parsing "964.4": invalid syntax
  ```
- Validated fields per row:
  - `campaign_id` (col 1): must not be empty
  - `date` (col 2): must match `YYYY-MM-DD` format
  - `impressions` (col 3): must be a valid integer >= 0
  - `clicks` (col 4): must be a valid integer >= 0
  - `spend` (col 5): must be a valid float
  - `conversions` (col 6): must be a valid integer >= 0
- Missing input file → clear error message
- Output directory auto-created if missing

### Benchmarks
Tested with full ~1GB dataset (`ad_data.csv`, 26.8M rows, 50 unique campaigns):

| Metric           | Value          |
|------------------|----------------|
| Processing time  | 7.162s         |
| Heap alloc       | 0.23 MB        |
| Total alloc      | 955.86 MB      |
| Sys memory       | 11.27 MB       |
| Rows processed   | 26,843,544     |
| Rows skipped     | 0              |
| Unique campaigns | 50             |

## Quick Start

```bash
# 1. Clone & navigate
cd ad-aggregator

# 2. Run tests
go test ./...

# 3. Build
go build -o aggregator .

# 4. Run (with Go)
go run main.go --input ad_data.csv --output results/

# 5. Or run prebuilt binary directly (no Go needed)
./dist/aggregator-macos-arm64 --input ad_data.csv --output results/

# 6. Cross-compile all platforms
GOOS=linux   GOARCH=amd64 go build -o dist/aggregator-linux-amd64 .
GOOS=darwin  GOARCH=arm64 go build -o dist/aggregator-macos-arm64 .
GOOS=darwin  GOARCH=amd64 go build -o dist/aggregator-macos-amd64 .
GOOS=windows GOARCH=amd64 go build -o dist/aggregator-windows-amd64.exe .
```

## Running Tests

```bash
cd ad-aggregator
go test ./...
go test -v ./tests/  # verbose output
```

Tests cover:
- Basic aggregation correctness
- CTR and CPA calculations
- Edge cases: zero impressions, zero conversions
- Malformed row skipping (wrong field count, parse errors, negative values, empty campaign_id)
- Empty input handling
- Invalid header detection
- Top-N ranking (CTR desc, CPA asc)
- N larger than dataset

## Design Decisions

1. **No external dependencies** — stdlib `flag` instead of cobra; `encoding/csv` handles all CSV needs. Keeps binary small and reproducible.
2. **No goroutines** — CSV processing is I/O-bound on a single file. Adding goroutine pipelines would increase complexity without improving throughput (disk I/O is the bottleneck).
3. **`ReuseRecord = true`** — Critical optimization for processing millions of rows. Avoids allocating a new `[]string` slice per row.
4. **1MB bufio buffer** — Reduces syscall frequency vs the default 4KB buffer, improving throughput on large files.
5. **Pointer-based CPA** — `CPA() *float64` returns nil for zero conversions, making it explicit and avoiding silent zero-division.
# ad-aggregrator
