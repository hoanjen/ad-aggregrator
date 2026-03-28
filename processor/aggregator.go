package processor

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"sort"
	"strconv"
	"strings"
	"time"
)

// AggregateResult holds the aggregation output along with processing statistics.
type AggregateResult struct {
	Stats       map[string]*CampaignStats
	TotalRows   int64
	SkippedRows int64
}

// Aggregate reads CSV data from r and returns aggregated campaign statistics.
// It streams data row-by-row to minimize memory usage.
// Malformed rows are skipped with a warning logged to stderr.
func Aggregate(r io.Reader) (*AggregateResult, error) {
	br := bufio.NewReaderSize(r, 1024*1024) // 1MB buffer
	csvReader := csv.NewReader(br)
	csvReader.ReuseRecord = true
	csvReader.FieldsPerRecord = -1 // allow variable fields, we validate manually

	// Read and validate header
	header, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV header: %w", err)
	}
	if err := validateHeader(header); err != nil {
		return nil, err
	}

	stats := make(map[string]*CampaignStats, 1024)
	result := &AggregateResult{Stats: stats}
	lineNum := int64(1) // header is line 1

	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			lineNum++
			result.SkippedRows++
			log.Printf("warning: line %d: CSV parse error: %v", lineNum, err)
			continue
		}
		lineNum++
		result.TotalRows++

		if len(record) < 6 {
			result.SkippedRows++
			log.Printf("warning: line %d: expected 6 fields, got %d", lineNum, len(record))
			continue
		}

		campaignID := strings.TrimSpace(record[0])
		if campaignID == "" {
			result.SkippedRows++
			log.Printf("warning: line %d: empty campaign_id", lineNum)
			continue
		}

		dateStr := strings.TrimSpace(record[1])
		if _, err := time.Parse("2006-01-02", dateStr); err != nil {
			result.SkippedRows++
			log.Printf("warning: line %d, col 2 (date): invalid value %q: %v", lineNum, dateStr, err)
			continue
		}

		impressions, err := strconv.ParseInt(strings.TrimSpace(record[2]), 10, 64)
		if err != nil {
			result.SkippedRows++
			log.Printf("warning: line %d, col 3 (impressions): invalid value %q: %v", lineNum, record[2], err)
			continue
		}

		clicks, err := strconv.ParseInt(strings.TrimSpace(record[3]), 10, 64)
		if err != nil {
			result.SkippedRows++
			log.Printf("warning: line %d, col 4 (clicks): invalid value %q: %v", lineNum, record[3], err)
			continue
		}

		spend, err := strconv.ParseFloat(strings.TrimSpace(record[4]), 64)
		if err != nil {
			result.SkippedRows++
			log.Printf("warning: line %d, col 5 (spend): invalid value %q: %v", lineNum, record[4], err)
			continue
		}

		conversions, err := strconv.ParseInt(strings.TrimSpace(record[5]), 10, 64)
		if err != nil {
			result.SkippedRows++
			log.Printf("warning: line %d, col 6 (conversions): invalid value %q: %v", lineNum, record[5], err)
			continue
		}

		if impressions < 0 || clicks < 0 || conversions < 0 {
			result.SkippedRows++
			log.Printf("warning: line %d: negative value (impressions=%d, clicks=%d, conversions=%d)", lineNum, impressions, clicks, conversions)
			continue
		}

		cs, ok := stats[campaignID]
		if !ok {
			cs = &CampaignStats{CampaignID: campaignID}
			stats[campaignID] = cs
		}
		cs.TotalImpressions += impressions
		cs.TotalClicks += clicks
		cs.TotalSpend += spend
		cs.TotalConversions += conversions
	}

	return result, nil
}

// validateHeader checks that the CSV header contains the expected columns.
func validateHeader(header []string) error {
	expected := []string{"campaign_id", "date", "impressions", "clicks", "spend", "conversions"}
	if len(header) < len(expected) {
		return fmt.Errorf("invalid CSV header: expected at least %d columns, got %d", len(expected), len(header))
	}
	for i, col := range expected {
		if strings.TrimSpace(strings.ToLower(header[i])) != col {
			return fmt.Errorf("invalid CSV header: column %d expected %q, got %q", i, col, header[i])
		}
	}
	return nil
}

// TopCTR returns the top n campaigns sorted by CTR descending.
// Campaigns with zero impressions are excluded.
func TopCTR(stats map[string]*CampaignStats, n int) []*CampaignStats {
	campaigns := make([]*CampaignStats, 0, len(stats))
	for _, cs := range stats {
		if cs.TotalImpressions > 0 {
			campaigns = append(campaigns, cs)
		}
	}

	sort.Slice(campaigns, func(i, j int) bool {
		return campaigns[i].CTR() > campaigns[j].CTR()
	})

	if n > len(campaigns) {
		n = len(campaigns)
	}
	return campaigns[:n]
}

// TopCPA returns the top n campaigns sorted by CPA ascending (lowest first).
// Campaigns with zero conversions are excluded.
func TopCPA(stats map[string]*CampaignStats, n int) []*CampaignStats {
	campaigns := make([]*CampaignStats, 0, len(stats))
	for _, cs := range stats {
		if cs.TotalConversions > 0 {
			campaigns = append(campaigns, cs)
		}
	}

	sort.Slice(campaigns, func(i, j int) bool {
		return *campaigns[i].CPA() < *campaigns[j].CPA()
	})

	if n > len(campaigns) {
		n = len(campaigns)
	}
	return campaigns[:n]
}
