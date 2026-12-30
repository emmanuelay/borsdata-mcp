package server

import (
	"github.com/emmanuelay/borsdata-mcp/client"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// New creates a new MCP server with all Börsdata tools registered.
func New(apiClient *client.Client, version string) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{
		Name:    "borsdata-mcp",
		Version: version,
	}, &mcp.ServerOptions{
		Capabilities: &mcp.ServerCapabilities{
			Tools: &mcp.ToolCapabilities{ListChanged: false},
		},
	})

	h := &handlers{client: apiClient}
	registerTools(s, h)
	return s
}

func registerTools(s *mcp.Server, h *handlers) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_instruments",
		Description: "List all instruments (companies) available in Börsdata. Returns instrument ID, name, ticker, sector, market, branch, and country. Use scope 'global' for non-Nordic instruments (requires Pro+).",
	}, h.listInstruments)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "search_instruments",
		Description: "Search instruments by name or ticker. Performs a case-insensitive substring match. Use scope 'global' for non-Nordic instruments (requires Pro+).",
	}, h.searchInstruments)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_instruments_updated",
		Description: "Get update timestamps for all instruments. Shows when each instrument was last updated.",
	}, h.getInstrumentsUpdated)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_stock_splits",
		Description: "Get all stock splits. Returns instrument ID, split date, split type, and ratio.",
	}, h.getStockSplits)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_stock_prices",
		Description: "Get historical stock prices for a specific instrument. Returns date, open, high, low, close, and volume.",
	}, h.getStockPrices)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_latest_stock_prices",
		Description: "Get the latest stock prices for all instruments. Use scope 'global' for non-Nordic instruments (requires Pro+).",
	}, h.getLatestStockPrices)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_stock_prices_by_date",
		Description: "Get stock prices for all instruments on a specific date. Use scope 'global' for non-Nordic instruments (requires Pro+).",
	}, h.getStockPricesByDate)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_reports",
		Description: "Get financial reports for an instrument. Includes income statement, balance sheet, and cash flow. Supports yearly, R12 (rolling 12 months), and quarterly reports. Figures are null when not reported.",
	}, h.getReports)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_kpis_updated",
		Description: "Get the timestamp of the last KPI calculation. One timestamp covers all instruments.",
	}, h.getKpisUpdated)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_kpi_history",
		Description: "Get KPI history for an instrument. Supports configurable report type (year/r12/quarter) and price type (mean/high/low).",
	}, h.getKpiHistory)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_kpi_screener",
		Description: "Get a single KPI value for a specific instrument. Defaults to the latest value (calc_group last, calc_type latest). For historical aggregates use a year group with mean, high, low, sum, or cagr, e.g. 5year/mean. Not every KPI supports every pair, and unsupported pairs such as last/mean for P/E return an error. n is null when the instrument has no value.",
	}, h.getKpiScreener)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_kpi_list_screener",
		Description: "Get a specific KPI value for all instruments. Useful for screening/filtering instruments by a KPI. Defaults to the latest value (calc_group last, calc_type latest). For historical aggregates use a year group with mean, high, low, sum, or cagr, e.g. 5year/mean. Not every KPI supports every pair, and unsupported pairs such as last/mean for P/E return an error. n is null when the instrument has no value. Use scope 'global' for non-Nordic instruments (requires Pro+).",
	}, h.getKpiListScreener)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_kpi_summary",
		Description: "Get KPI summary for an instrument. Supports report type (year/r12/quarter).",
	}, h.getKpiSummary)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_metadata",
		Description: "Get reference/metadata. Use this to look up names for IDs returned by other tools.",
	}, h.getMetadata)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_insider_holdings",
		Description: "Get insider transactions for specified instruments. Returns owner name, position, shares, price, amount, currency, transaction type, and dates. Supports pagination (offset/limit) and filtering by transaction_type (buy/sell), min_amount, and date range (from/to). Response includes total count per instrument.",
	}, h.getInsiderHoldings)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_short_holdings",
		Description: "Get short position summaries for all instruments. Returns shorting percent, number of holders, average percent, shorted value (MSEK), last transaction date, days-to-cover, and trend data (1w/1m/3m/6m). Only Nordic instruments. Supports pagination (offset/limit) and filtering by min_shorting_percent. Response includes total count.",
	}, h.getShortHoldings)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_buyback_holdings",
		Description: "Get share buybacks for specified instruments. Returns change, price, currency, shares, and date. Use max_count to limit entries per instrument (default: 20).",
	}, h.getBuybackHoldings)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_report_calendar",
		Description: "Get report release dates for specified instruments. Returns release date and report type. Use max_count to limit entries per instrument (default: 20).",
	}, h.getReportCalendar)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_dividend_calendar",
		Description: "Get dividend dates for specified instruments. Returns amount paid, currency, distribution frequency, excluding date, and dividend type. Use max_count to limit entries per instrument (default: 20).",
	}, h.getDividendCalendar)
}
