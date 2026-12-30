package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// These payloads are written by hand from the Swagger spec rather than
// marshaled from our own models, which would hide wrong field names.

func TestReportPayload(t *testing.T) {
	_, c := newTestServer(t, map[string]any{
		"/v1/instruments/3/reports/year": json.RawMessage(`{"instrument":3,"reports":[{
			"year":2024,"period":5,"revenues":1000.5,"number_Of_Shares":200,"total_Assets":5000,
			"total_Equity":2500,"cash_Flow_From_Operating_Activities":300,"free_Cash_Flow":0,
			"net_Debt":null,"report_End_Date":"2024-12-31T00:00:00","currency":"SEK"}]}`),
	})
	resp, err := c.GetYearlyReports(3, 1)
	if err != nil {
		t.Fatal(err)
	}
	r := resp.Reports[0]
	for name, tt := range map[string]struct {
		got  *float64
		want float64
	}{
		"revenues":       {r.Revenues, 1000.5},
		"numberOfShares": {r.NumberOfShares, 200},
		"totalAssets":    {r.TotalAssets, 5000},
		"totalEquity":    {r.TotalEquity, 2500},
		"operatingCash":  {r.CashFlowFromOperatingActivities, 300},
		"freeCashFlow":   {r.FreeCashFlow, 0},
	} {
		if tt.got == nil || *tt.got != tt.want {
			t.Errorf("%s: got %v, want %v", name, tt.got, tt.want)
		}
	}
	if r.Net_Debt != nil {
		t.Errorf("null net debt became %v", *r.Net_Debt)
	}
}

func TestStockSplitPayload(t *testing.T) {
	_, c := newTestServer(t, map[string]any{
		"/v1/instruments/stocksplits": json.RawMessage(`{"stockSplitList":[{"instrumentId":3,"splitType":"Split","ratio":"4:1","splitDate":"2024-06-01T00:00:00"}]}`),
	})
	resp, err := c.GetStockSplits()
	if err != nil {
		t.Fatal(err)
	}
	s := resp.StockSplits[0]
	if s.InsID != 3 || s.Ratio == nil || *s.Ratio != "4:1" {
		t.Errorf("unexpected split: %+v", s)
	}
}

func TestUpdatedPayloads(t *testing.T) {
	_, c := newTestServer(t, map[string]any{
		"/v1/instruments/updated":          json.RawMessage(`{"instruments":[{"insId":3,"updatedAt":"2025-01-15T18:00:00"}]}`),
		"/v1/instruments/kpis/updated":     json.RawMessage(`{"kpisCalcUpdated":"2025-01-15T20:00:00"}`),
		"/v1/instruments/reports/metadata": json.RawMessage(`{"reportMetadatas":[{"reportPropery":"net_Debt","nameSv":"Nettoskuld","nameEn":"Net debt","format":"MCY"}]}`),
	})
	ins, err := c.GetInstrumentsUpdated()
	if err != nil {
		t.Fatal(err)
	}
	if got := ins.Instruments[0].UpdatedAt; got != "2025-01-15T18:00:00" {
		t.Errorf("instrument updatedAt = %q", got)
	}
	kpis, err := c.GetKpisUpdated()
	if err != nil {
		t.Fatal(err)
	}
	if kpis.KpisCalcUpdated != "2025-01-15T20:00:00" {
		t.Errorf("kpisCalcUpdated = %q", kpis.KpisCalcUpdated)
	}
	meta, err := c.GetReportMetadata()
	if err != nil {
		t.Fatal(err)
	}
	if got := meta.ReportMetadatas[0].ReportProperty; got != "net_Debt" {
		t.Errorf("report property = %q", got)
	}
}

func TestInvalidPathSegmentsAreRejected(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Write([]byte(`{}`))
	}))
	defer server.Close()
	c := NewWithBaseURL("test-key", server.URL, "test")

	for _, bad := range []string{"", "../../markets", "year?x=1", "year#", "a%2fb"} {
		calls := map[string]func() error{
			"history report type": func() error { _, err := c.GetKpiHistory(1, 2, bad, "mean", 0); return err },
			"history price type":  func() error { _, err := c.GetKpiHistory(1, 2, "year", bad, 0); return err },
			"screener group":      func() error { _, err := c.GetKpiScreener(1, 2, bad, "mean"); return err },
			"list screener type":  func() error { _, err := c.GetKpiListScreener(2, "last", bad); return err },
			"global screener":     func() error { _, err := c.GetGlobalKpiListScreener(2, bad, "latest"); return err },
			"summary":             func() error { _, err := c.GetKpiSummary(1, bad, 0); return err },
		}
		for name, call := range calls {
			if call() == nil {
				t.Errorf("%s: expected %q to be rejected", name, bad)
			}
		}
	}
	if requests != 0 {
		t.Errorf("%d requests were sent with invalid path segments", requests)
	}
}
