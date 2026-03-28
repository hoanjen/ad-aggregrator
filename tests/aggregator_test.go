package tests

import (
	"math"
	"strings"
	"testing"

	"ad-aggregator/processor"
)

func TestAggregateBasic(t *testing.T) {
	input := `campaign_id,date,impressions,clicks,spend,conversions
CMP001,2025-01-01,12000,300,45.50,12
CMP002,2025-01-01,8000,120,28.00,4
CMP001,2025-01-02,14000,340,48.20,15
CMP002,2025-01-02,8500,150,31.00,5
`
	result, err := processor.Aggregate(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Stats) != 2 {
		t.Fatalf("expected 2 campaigns, got %d", len(result.Stats))
	}
	if result.TotalRows != 4 {
		t.Fatalf("expected 4 total rows, got %d", result.TotalRows)
	}
	if result.SkippedRows != 0 {
		t.Fatalf("expected 0 skipped rows, got %d", result.SkippedRows)
	}

	cmp1 := result.Stats["CMP001"]
	if cmp1 == nil {
		t.Fatal("CMP001 not found")
	}
	if cmp1.TotalImpressions != 26000 {
		t.Errorf("CMP001 impressions: expected 26000, got %d", cmp1.TotalImpressions)
	}
	if cmp1.TotalClicks != 640 {
		t.Errorf("CMP001 clicks: expected 640, got %d", cmp1.TotalClicks)
	}
	if !floatClose(cmp1.TotalSpend, 93.70, 0.01) {
		t.Errorf("CMP001 spend: expected 93.70, got %.2f", cmp1.TotalSpend)
	}
	if cmp1.TotalConversions != 27 {
		t.Errorf("CMP001 conversions: expected 27, got %d", cmp1.TotalConversions)
	}
}

func TestCTRCalculation(t *testing.T) {
	cs := &processor.CampaignStats{
		TotalImpressions: 10000,
		TotalClicks:      500,
	}
	expected := 0.05
	if !floatClose(cs.CTR(), expected, 1e-9) {
		t.Errorf("CTR: expected %f, got %f", expected, cs.CTR())
	}
}

func TestCTRZeroImpressions(t *testing.T) {
	cs := &processor.CampaignStats{
		TotalImpressions: 0,
		TotalClicks:      0,
	}
	if cs.CTR() != 0 {
		t.Errorf("CTR with 0 impressions should be 0, got %f", cs.CTR())
	}
}

func TestCPACalculation(t *testing.T) {
	cs := &processor.CampaignStats{
		TotalSpend:       100.0,
		TotalConversions: 5,
	}
	cpa := cs.CPA()
	if cpa == nil {
		t.Fatal("CPA should not be nil")
	}
	if !floatClose(*cpa, 20.0, 1e-9) {
		t.Errorf("CPA: expected 20.0, got %f", *cpa)
	}
}

func TestCPAZeroConversions(t *testing.T) {
	cs := &processor.CampaignStats{
		TotalSpend:       100.0,
		TotalConversions: 0,
	}
	if cs.CPA() != nil {
		t.Error("CPA should be nil when conversions = 0")
	}
}

func TestMalformedRowsSkipped(t *testing.T) {
	input := `campaign_id,date,impressions,clicks,spend,conversions
CMP001,2025-01-01,12000,300,45.50,12
CMP002,2025-01-01,bad_number,120,28.00,4
,2025-01-01,5000,100,20.00,5
CMP003,2025-01-01,8000,200,30.00,10
short_row,2025-01-01
CMP004,2025-01-01,8000,-200,30.00,10
`
	result, err := processor.Aggregate(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.SkippedRows != 4 {
		t.Errorf("expected 4 skipped rows, got %d", result.SkippedRows)
	}
	if len(result.Stats) != 2 {
		t.Errorf("expected 2 campaigns (CMP001, CMP003), got %d", len(result.Stats))
	}
	if _, ok := result.Stats["CMP001"]; !ok {
		t.Error("CMP001 should be present")
	}
	if _, ok := result.Stats["CMP003"]; !ok {
		t.Error("CMP003 should be present")
	}
}

func TestEmptyInput(t *testing.T) {
	input := `campaign_id,date,impressions,clicks,spend,conversions
`
	result, err := processor.Aggregate(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Stats) != 0 {
		t.Errorf("expected 0 campaigns, got %d", len(result.Stats))
	}
}

func TestInvalidHeader(t *testing.T) {
	input := `id,date,views
CMP001,2025-01-01,100
`
	_, err := processor.Aggregate(strings.NewReader(input))
	if err == nil {
		t.Fatal("expected error for invalid header")
	}
}

func TestTopCTR(t *testing.T) {
	stats := map[string]*processor.CampaignStats{
		"A": {CampaignID: "A", TotalImpressions: 1000, TotalClicks: 100},  // CTR = 0.1
		"B": {CampaignID: "B", TotalImpressions: 1000, TotalClicks: 200},  // CTR = 0.2
		"C": {CampaignID: "C", TotalImpressions: 1000, TotalClicks: 50},   // CTR = 0.05
		"D": {CampaignID: "D", TotalImpressions: 0, TotalClicks: 0},       // excluded
	}

	top := processor.TopCTR(stats, 2)
	if len(top) != 2 {
		t.Fatalf("expected 2 results, got %d", len(top))
	}
	if top[0].CampaignID != "B" {
		t.Errorf("expected B first, got %s", top[0].CampaignID)
	}
	if top[1].CampaignID != "A" {
		t.Errorf("expected A second, got %s", top[1].CampaignID)
	}
}

func TestTopCPA(t *testing.T) {
	stats := map[string]*processor.CampaignStats{
		"A": {CampaignID: "A", TotalSpend: 100, TotalConversions: 10}, // CPA = 10
		"B": {CampaignID: "B", TotalSpend: 100, TotalConversions: 5},  // CPA = 20
		"C": {CampaignID: "C", TotalSpend: 100, TotalConversions: 20}, // CPA = 5
		"D": {CampaignID: "D", TotalSpend: 100, TotalConversions: 0},  // excluded
	}

	top := processor.TopCPA(stats, 2)
	if len(top) != 2 {
		t.Fatalf("expected 2 results, got %d", len(top))
	}
	if top[0].CampaignID != "C" {
		t.Errorf("expected C first (CPA=5), got %s", top[0].CampaignID)
	}
	if top[1].CampaignID != "A" {
		t.Errorf("expected A second (CPA=10), got %s", top[1].CampaignID)
	}
}

func TestTopNLargerThanData(t *testing.T) {
	stats := map[string]*processor.CampaignStats{
		"A": {CampaignID: "A", TotalImpressions: 1000, TotalClicks: 100},
	}

	top := processor.TopCTR(stats, 10)
	if len(top) != 1 {
		t.Errorf("expected 1 result when n > data size, got %d", len(top))
	}
}

func floatClose(a, b, tolerance float64) bool {
	return math.Abs(a-b) < tolerance
}
