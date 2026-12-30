package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/emmanuelay/borsdata-mcp/client"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// newTestHandlers returns handlers backed by a mock API that answers every
// request with body, and a pointer to the URL of the last request.
func newTestHandlers(t *testing.T, body string) (*handlers, *url.URL) {
	t.Helper()
	last := &url.URL{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*last = *r.URL
		w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return &handlers{client: client.NewWithBaseURL("test-key", server.URL, "test")}, last
}

func decodeResult[T any](t *testing.T, r *mcp.CallToolResult) T {
	t.Helper()
	text := r.Content[0].(*mcp.TextContent).Text
	if r.IsError {
		t.Fatalf("tool error: %s", text)
	}
	var v T
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatalf("decoding %s: %v", text, err)
	}
	return v
}

func TestNegativeMaxCountUsesDefault(t *testing.T) {
	h, _ := newTestHandlers(t, `{"list":[{"insId":1,"values":[{},{}]}]}`)
	in := instrumentListWithMaxCountInput{InstrumentIDs: "1", MaxCount: -1}
	for name, call := range map[string]func(context.Context, *mcp.CallToolRequest, instrumentListWithMaxCountInput) (*mcp.CallToolResult, any, error){
		"buyback":           h.getBuybackHoldings,
		"report calendar":   h.getReportCalendar,
		"dividend calendar": h.getDividendCalendar,
	} {
		t.Run(name, func(t *testing.T) {
			r, _, _ := call(context.Background(), nil, in)
			got := decodeResult[[]struct{ Values []any }](t, r)
			if len(got) != 1 || len(got[0].Values) != 2 {
				t.Errorf("got %+v, want both values", got)
			}
		})
	}
}

func TestStockPricesOpenEndedRange(t *testing.T) {
	h, last := newTestHandlers(t, `{"stockPricesList":[]}`)
	for _, tt := range []struct{ from, to string }{
		{"2025-01-01", ""}, {"", "2025-01-31"}, {"2025-01-01", "2025-01-31"},
	} {
		h.getStockPrices(context.Background(), nil, stockPricesInput{InstrumentID: 3, From: tt.from, To: tt.to})
		q := last.Query()
		if q.Get("from") != tt.from || q.Get("to") != tt.to {
			t.Errorf("from=%q to=%q: sent query from=%q to=%q", tt.from, tt.to, q.Get("from"), q.Get("to"))
		}
		if q.Has("from") != (tt.from != "") || q.Has("to") != (tt.to != "") {
			t.Errorf("from=%q to=%q: empty bound was sent", tt.from, tt.to)
		}
	}
}

func TestInsiderDateRangeIsInclusive(t *testing.T) {
	h, _ := newTestHandlers(t, `{"list":[{"insId":1,"values":[
		{"transactionDate":"2024-12-31T00:00:00"},
		{"transactionDate":"2025-01-01T00:00:00"},
		{"transactionDate":"2025-01-31T14:30:00"},
		{"transactionDate":"2025-02-01T00:00:00"}]}]}`)
	r, _, _ := h.getInsiderHoldings(context.Background(), nil, insiderHoldingsInput{InstrumentIDs: "1", From: "2025-01-01", To: "2025-01-31"})
	if got := decodeResult[[]struct{ Total int }](t, r); got[0].Total != 2 {
		t.Errorf("got %d transactions, want 2", got[0].Total)
	}
}

func TestKpiListScreenerKeepsNull(t *testing.T) {
	h, last := newTestHandlers(t, `{"values":[{"i":1,"n":null,"s":null},{"i":2,"n":0,"s":null}]}`)
	r, _, _ := h.getKpiListScreener(context.Background(), nil, kpiListScreenerInput{KpiID: 2})
	got := decodeResult[[]struct{ N *float64 }](t, r)
	if got[0].N != nil {
		t.Errorf("missing KPI became %v", *got[0].N)
	}
	if got[1].N == nil || *got[1].N != 0 {
		t.Errorf("real zero was lost: %v", got[1].N)
	}
	if want := "/v1/instruments/kpis/2/last/latest"; last.Path != want {
		t.Errorf("default path = %s, want %s", last.Path, want)
	}
}

func TestKpiHistoryDefaultsToR12(t *testing.T) {
	h, last := newTestHandlers(t, `{"values":[]}`)
	h.getKpiHistory(context.Background(), nil, kpiHistoryInput{InstrumentID: 3, KpiID: 2})
	if want := "/v1/instruments/3/kpis/2/r12/mean/history"; last.Path != want {
		t.Errorf("default path = %s, want %s", last.Path, want)
	}
}

func TestScreenerCalc(t *testing.T) {
	for _, tt := range []struct{ group, typ, wantGroup, wantTyp string }{
		{"", "", "last", "latest"},
		{"", "latest", "last", "latest"},
		{"", "mean", "1year", "mean"},
		{"last", "", "last", "latest"},
		{"5year", "", "5year", "mean"},
		{"6month", "return", "6month", "return"},
	} {
		if g, c := screenerCalc(tt.group, tt.typ); g != tt.wantGroup || c != tt.wantTyp {
			t.Errorf("screenerCalc(%q, %q) = %s/%s, want %s/%s", tt.group, tt.typ, g, c, tt.wantGroup, tt.wantTyp)
		}
	}
}
