package output

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"ad-aggregator/processor"
)

var csvHeader = []string{
	"campaign_id", "total_impressions", "total_clicks",
	"total_spend", "total_conversions", "CTR", "CPA",
}

// WriteCSV writes campaign statistics to a CSV file at the given path.
func WriteCSV(outputPath string, campaigns []*processor.CampaignStats) error {
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("cannot create output directory %s: %w", dir, err)
	}

	f, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("cannot create output file %s: %w", outputPath, err)
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	if err := w.Write(csvHeader); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	for _, cs := range campaigns {
		cpaStr := ""
		if cpa := cs.CPA(); cpa != nil {
			cpaStr = strconv.FormatFloat(*cpa, 'f', 2, 64)
		}

		record := []string{
			cs.CampaignID,
			strconv.FormatInt(cs.TotalImpressions, 10),
			strconv.FormatInt(cs.TotalClicks, 10),
			strconv.FormatFloat(cs.TotalSpend, 'f', 2, 64),
			strconv.FormatInt(cs.TotalConversions, 10),
			strconv.FormatFloat(cs.CTR(), 'f', 4, 64),
			cpaStr,
		}
		if err := w.Write(record); err != nil {
			return fmt.Errorf("failed to write CSV record: %w", err)
		}
	}

	w.Flush()
	return w.Error()
}
