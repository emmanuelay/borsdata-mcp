package models

// KpiHistoryV1 represents a historical KPI data point with year, period, and value.
type KpiHistoryV1 struct {
	Y int      `json:"y"` // Year
	P int      `json:"p"` // Period
	V *float64 `json:"v"` // Value
}

// KpisHistoryResponse is the top-level response from the KPI history endpoint.
type KpisHistoryResponse struct {
	Values []KpiHistoryV1 `json:"values"`
}

// KpiScreenerValue represents a single KPI screener value for one instrument.
// API returns: {"kpiId":2,"group":"1year","calculation":"mean","value":{"i":2,"n":20.95,"s":null}}
// N holds numeric KPIs; S holds the value for string KPIs (isString=true in KPI metadata).
type KpiScreenerValue struct {
	I int64    `json:"i"`
	N *float64 `json:"n"`
	S *string  `json:"s"`
}

// KpiScreenerResponse is the top-level response from the KPI screener endpoint, containing the KPI ID, group, calculation method, and value.
type KpiScreenerResponse struct {
	KpiID       int              `json:"kpiId"`
	Group       string           `json:"group"`
	Calculation string           `json:"calculation"`
	Value       KpiScreenerValue `json:"value"`
}

// KpisSummaryValueV1 represents a single KPI summary data point.
type KpisSummaryValueV1 struct {
	Y int      `json:"y"`
	P int      `json:"p"`
	V *float64 `json:"v"`
}

// KpisSummaryGroupV1 represents a group of KPI summary values for a specific KPI ID.
type KpisSummaryGroupV1 struct {
	KpiID  int                  `json:"KpiId"`
	Values []KpisSummaryValueV1 `json:"values"`
}

// KpisSummaryResponse is the top-level response from the KPI summary endpoint for a single instrument.
type KpisSummaryResponse struct {
	Instrument int                  `json:"instrument"`
	ReportType string               `json:"reportType"`
	Kpis       []KpisSummaryGroupV1 `json:"kpis"`
}

// KpiMetadataV1 represents metadata for a KPI, including its ID, Swedish/English names, and display format.
type KpiMetadataV1 struct {
	KpiID    int    `json:"kpiId"`
	NameSv   string `json:"nameSv"`
	NameEn   string `json:"nameEn"`
	Format   string `json:"format"`
	IsString bool   `json:"isString"`
}

// KpisMetadataResponse is the top-level response from the KPI metadata endpoint.
type KpisMetadataResponse struct {
	KpiHistoryMetadatas []KpiMetadataV1 `json:"kpiHistoryMetadatas"`
}

// KpisCalcUpdatedResponse is the top-level response from the KPI calculation updated endpoint.
// It holds one timestamp covering all KPI calculations.
type KpisCalcUpdatedResponse struct {
	KpisCalcUpdated string `json:"kpisCalcUpdated"`
}

// KpiAllCompV1 represents a KPI value for a single instrument in an all-companies screener response.
// N holds numeric KPIs; S holds the value for string KPIs (isString=true in KPI metadata).
type KpiAllCompV1 struct {
	I int64    `json:"i"` // Instrument ID
	N *float64 `json:"n"` // Numeric value
	S *string  `json:"s"` // String value
}

// KpisAllCompResponse is the top-level response from the KPI all-companies screener endpoint.
type KpisAllCompResponse struct {
	Values []KpiAllCompV1 `json:"values"`
}
