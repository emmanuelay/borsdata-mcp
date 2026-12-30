package models

// ReportV1 represents a financial report with income statement, balance sheet, cash flow, and share data for a given period.
// Figures are pointers so that values missing from the API stay null instead of becoming 0.
type ReportV1 struct {
	Year                            int      `json:"year"`
	Period                          int      `json:"period"`
	Revenues                        *float64 `json:"revenues"`
	Gross_Income                    *float64 `json:"gross_Income"`
	Operating_Income                *float64 `json:"operating_Income"`
	Profit_Before_Tax               *float64 `json:"profit_Before_Tax"`
	Profit_To_Equity_Holders        *float64 `json:"profit_To_Equity_Holders"`
	Earnings_Per_Share              *float64 `json:"earnings_Per_Share"`
	NumberOfShares                  *float64 `json:"number_Of_Shares"`
	Dividend                        *float64 `json:"dividend"`
	IntangibleAssets                *float64 `json:"intangible_Assets"`
	TangibleAssets                  *float64 `json:"tangible_Assets"`
	FinancialAssets                 *float64 `json:"financial_Assets"`
	NonCurrentAssets                *float64 `json:"non_Current_Assets"`
	CashAndEquivalents              *float64 `json:"cash_And_Equivalents"`
	CurrentAssets                   *float64 `json:"current_Assets"`
	TotalAssets                     *float64 `json:"total_Assets"`
	TotalEquity                     *float64 `json:"total_Equity"`
	NonCurrentLiabilities           *float64 `json:"non_Current_Liabilities"`
	CurrentLiabilities              *float64 `json:"current_Liabilities"`
	TotalLiabilitiesAndEquity       *float64 `json:"total_Liabilities_And_Equity"`
	Net_Debt                        *float64 `json:"net_Debt"`
	CashFlowFromOperatingActivities *float64 `json:"cash_Flow_From_Operating_Activities"`
	CashFlowFromInvestingActivities *float64 `json:"cash_Flow_From_Investing_Activities"`
	CashFlowFromFinancingActivities *float64 `json:"cash_Flow_From_Financing_Activities"`
	CashFlowForTheYear              *float64 `json:"cash_Flow_For_The_Year"`
	FreeCashFlow                    *float64 `json:"free_Cash_Flow"`
	StockPriceAverage               *float64 `json:"stock_Price_Average"`
	StockPriceHigh                  *float64 `json:"stock_Price_High"`
	StockPriceLow                   *float64 `json:"stock_Price_Low"`
	CurrencyRatio                   *float64 `json:"currency_Ratio"`
	NetSales                        *float64 `json:"net_Sales"`
	ReportStartDate                 string   `json:"report_Start_Date"`
	ReportEndDate                   string   `json:"report_End_Date"`
	ReportDate                      string   `json:"report_Date"`
	BrokenFiscalYear                *bool    `json:"broken_Fiscal_Year"`
	Currency                        string   `json:"currency"`
}

// ReportsResponse is the top-level response for single-type report queries (yearly, R12, or quarterly).
type ReportsResponse struct {
	Reports []ReportV1 `json:"reports"`
}

// ReportsCompoundResponse is the top-level response when requesting all report types at once (yearly, R12, and quarterly).
type ReportsCompoundResponse struct {
	ReportsYear    []ReportV1 `json:"reportsYear"`
	ReportsR12     []ReportV1 `json:"reportsR12"`
	ReportsQuarter []ReportV1 `json:"reportsQuarter"`
}
