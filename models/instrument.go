package models

import (
	"encoding/json"
	"fmt"
)

// InstrumentV1 represents a financial instrument (stock) with identifiers, ticker, ISIN, and classification IDs.
type InstrumentV1 struct {
	InsID              int64  `json:"insId"`
	Name               string `json:"name"`
	URLName            string `json:"urlName"`
	Instrument         int    `json:"instrument"`
	ISIN               string `json:"isin"`
	Ticker             string `json:"ticker"`
	Yahoo              string `json:"yahoo"`
	SectorID           *int   `json:"sectorId"`
	MarketID           int    `json:"marketId"`
	BranchID           *int   `json:"branchId"`
	CountryID          *int   `json:"countryId"`
	ListingDate        string `json:"listingDate"`
	StockPriceCurrency string `json:"stockPriceCurrency"`
	ReportCurrency     string `json:"reportCurrency"`
}

// InstrumentsResponse is the top-level response from the instruments listing endpoint.
type InstrumentsResponse struct {
	Instruments []InstrumentV1 `json:"instruments"`
}

// InstrumentUpdatedV1 represents the last update timestamp for an instrument.
type InstrumentUpdatedV1 struct {
	InsID     int64  `json:"insId"`
	UpdatedAt string `json:"updatedAt"`
}

// InstrumentsUpdatedResponse is the top-level response from the instruments updated endpoint.
type InstrumentsUpdatedResponse struct {
	Instruments []InstrumentUpdatedV1 `json:"instruments"`
}

// SplitRatio is a stock split ratio. The API documents it as a string, but a
// JSON number is accepted too so that one unexpected value cannot fail the
// whole response.
type SplitRatio string

// UnmarshalJSON accepts a JSON string or number.
func (r *SplitRatio) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*r = SplitRatio(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(data, &n); err != nil {
		return fmt.Errorf("split ratio must be a string or number: %w", err)
	}
	*r = SplitRatio(n.String())
	return nil
}

// StockSplitV1 represents a stock split event with the split date, type, and ratio.
type StockSplitV1 struct {
	InsID     int64       `json:"instrumentId"`
	SplitDate string      `json:"splitDate"`
	SplitType string      `json:"splitType"`
	Ratio     *SplitRatio `json:"ratio"`
}

// StockSplitsResponse is the top-level response from the stock splits endpoint.
type StockSplitsResponse struct {
	StockSplits []StockSplitV1 `json:"stockSplitList"`
}
