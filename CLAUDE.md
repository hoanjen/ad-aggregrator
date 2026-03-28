# Ad Performance Aggregator — FV-SEC001

## Goal
CLI tool xử lý file CSV ~1GB chứa ad performance data, aggregate theo campaign_id, xuất top10 CTR và top10 CPA.

## Stack
- Language: Go 1.22+
- Libraries: encoding/csv (stdlib), sync (stdlib)
- CLI: flag (stdlib) hoặc cobra
- Test: testing (stdlib)

## Structure
ad-aggregator/
  main.go             # Entry point, CLI flags
  processor/
    aggregator.go     # Core aggregation logic
    models.go         # Struct: CampaignStats
  output/
    writer.go         # Ghi CSV output
  tests/
    aggregator_test.go
  dist/                        # Prebuilt binaries (commit vào repo)
    aggregator-linux-amd64     # Linux x86_64
    aggregator-macos-arm64     # macOS Apple Silicon
    aggregator-macos-amd64     # macOS Intel
    aggregator-windows-amd64.exe  # Windows
  results/
    top10_ctr.csv
    top10_cpa.csv
  README.md
  PROMPTS.md
  go.mod

## Input Schema
CSV: campaign_id, date, impressions, clicks, spend, conversions

## Output
- results/top10_ctr.csv  — top 10 campaign theo CTR cao nhất
- results/top10_cpa.csv  — top 10 campaign theo CPA thấp nhất (loại conversions=0)

## Key Formulas
- CTR = total_clicks / total_impressions
- CPA = total_spend / total_conversions (nil/skip nếu conversions = 0)

## Constraints
- File ~1GB → dùng bufio.Reader + csv.Reader, đọc từng dòng, KHÔNG đọc hết vào RAM
- Goroutine nếu cần pipeline (đọc / xử lý song song)
- Xử lý gracefully: missing file, malformed rows, strconv errors, zero division

## Run
# Nếu có Go
go run main.go --input ad_data.csv --output results/

# Dùng prebuilt binary (không cần cài Go)
./dist/aggregator-linux-amd64 --input ad_data.csv --output results/
./dist/aggregator-macos-arm64 --input ad_data.csv --output results/
dist\aggregator-windows-amd64.exe --input ad_data.csv --output results/

## Build (tạo lại dist/)
GOOS=linux   GOARCH=amd64 go build -o dist/aggregator-linux-amd64 .
GOOS=darwin  GOARCH=arm64 go build -o dist/aggregator-macos-arm64 .
GOOS=darwin  GOARCH=amd64 go build -o dist/aggregator-macos-amd64 .
GOOS=windows GOARCH=amd64 go build -o dist/aggregator-windows-amd64.exe .

## Notes
- Struct CampaignStats dùng map[string]*CampaignStats để aggregate in-memory
- Sort bằng sort.Slice trước khi lấy top 10
- Đo thời gian bằng time.Since, peak memory bằng runtime.MemStats
- Mọi quyết định non-obvious → ghi vào README.md
- Phải có unit test cho aggregation logic (ít nhất test CTR, CPA, edge case conversions=0)
- dist/ được commit vào repo để reviewer chạy ngay không cần cài Go