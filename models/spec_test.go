package models

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

type specProperty struct {
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
}

type specSchema struct {
	Properties map[string]specProperty `json:"properties"`
}

func loadSpec(t *testing.T) map[string]specSchema {
	t.Helper()
	data, err := os.ReadFile("../client/assets/swagger.json")
	if err != nil {
		t.Fatalf("reading spec: %v", err)
	}
	var doc struct {
		Components struct {
			Schemas map[string]specSchema `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parsing spec: %v", err)
	}
	return doc.Components.Schemas
}

// specType returns the OpenAPI type a Go field type decodes from.
func specType(t reflect.Type) string {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.String:
		return "string"
	case reflect.Bool:
		return "boolean"
	case reflect.Int, reflect.Int64:
		return "integer"
	case reflect.Float64:
		return "number"
	case reflect.Slice:
		return "array"
	default:
		return "" // $ref properties have no type
	}
}

// TestModelsMatchSpec checks field names, types and nullability against the
// bundled Swagger file. encoding/json ignores unknown and missing fields, so a
// wrong name would otherwise surface only as a silent zero value.
func TestModelsMatchSpec(t *testing.T) {
	schemas := loadSpec(t)
	tests := []struct {
		model  any
		schema string
		// envelope models may leave out fields that only echo the request.
		envelope bool
	}{
		{ReportCalendarDateV1{}, "ReportCalenderDateResp", false},
		{ReportCalendarRespV1{}, "CompaniesCalenderV1", false},
		{ReportCalendarResponse{}, "CompaniesCalenderArrayRespV1", false},
		{DividendDateV1{}, "DividendsDateV1", false},
		{DividendCalendarRespV1{}, "CompaniesDividendsV1", false},
		{DividendCalendarResponse{}, "CompaniesDividendArrayRespV1", false},
		{InsiderRowV1{}, "InsiderRowV1", false},
		{InsiderRespV1{}, "InsiderRespV1", false},
		{InsiderHoldingsResponse{}, "HoldingsInsiderTableArrayRespV1", false},
		{ShortsRespV1{}, "ShortsRespV1", false},
		{ShortHoldingsResponse{}, "HoldingsShortsTableRespV1", false},
		{BuybackRowV1{}, "BuybackRowV1", false},
		{BuybackRespV1{}, "BuybackRespV1", false},
		{BuybackHoldingsResponse{}, "HoldingsBuybackArrayRespV1", false},
		{InstrumentV1{}, "InstrumentV1", false},
		{InstrumentsResponse{}, "InstrumentsRespV1", false},
		{InstrumentUpdatedV1{}, "InstrumentUpdatedV1", false},
		{InstrumentsUpdatedResponse{}, "InstrumentUpdatedRespV1", false},
		{StockSplitV1{}, "StockSplitV1", false},
		{StockSplitsResponse{}, "StockSplitRespV1", false},
		{KpiHistoryV1{}, "KpiHistoryV1", false},
		{KpisHistoryResponse{}, "KpisHistoryRespV1", true},
		{KpiScreenerValue{}, "KpiV1", false},
		{KpiScreenerResponse{}, "KpisRespV1", false},
		{KpisSummaryValueV1{}, "KpiSummaryValueV1", false},
		{KpisSummaryGroupV1{}, "KpiSummaryGroupV1", false},
		{KpisSummaryResponse{}, "KpisSummaryRespV1", false},
		{KpiMetadataV1{}, "KpiMetadataV1", false},
		{KpisMetadataResponse{}, "KpiMetadataRespV1", false},
		{KpisCalcUpdatedResponse{}, "KpisCalcUpdatedRespV1", false},
		{KpiAllCompV1{}, "KpiV1", false},
		{KpisAllCompResponse{}, "KpisAllCompRespV1", true},
		{CountryV1{}, "CountryV1", false},
		{CountriesResponse{}, "CountriesRespV1", false},
		{MarketV1{}, "MarketV1", false},
		{MarketsResponse{}, "MarketsRespV1", false},
		{SectorV1{}, "SectorV1", false},
		{SectorsResponse{}, "SectorsRespV1", false},
		{BranchV1{}, "BranchV1", false},
		{BranchesResponse{}, "BranchesRespV1", false},
		{ReportMetadataV1{}, "ReportMetadataV1", false},
		{ReportMetadataResponse{}, "ReportMetadataRespV1", false},
		{TranslationMetadataV1{}, "TranslationMetadataV1", false},
		{TranslationMetadataResponse{}, "TranslationMetadataRespV1", false},
		{ReportV1{}, "ReportV1", false},
		{ReportsResponse{}, "ReportsRespV1", true},
		{ReportsCompoundResponse{}, "ReportsCompoundRespV1", true},
		{StockPriceV1{}, "StockPriceV1", false},
		{StockPricesResponse{}, "StockPricesRespV1", true},
		{StockPriceLastV1{}, "StockPriceFullV1", false},
		{StockPricesLastResponse{}, "StockPricesLastRespV1", false},
		{StockPriceDateV1{}, "StockPriceDateV1", false},
		{StockPricesDateResponse{}, "StockPricesDateRespV1", false},
	}
	for _, tt := range tests {
		typ := reflect.TypeOf(tt.model)
		t.Run(typ.Name(), func(t *testing.T) {
			schema, ok := schemas[tt.schema]
			if !ok {
				t.Fatalf("schema %s not in spec", tt.schema)
			}
			seen := map[string]bool{}
			for i := range typ.NumField() {
				f := typ.Field(i)
				name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
				seen[name] = true
				prop, ok := schema.Properties[name]
				if !ok {
					t.Errorf("%s: %q is not a property of %s", f.Name, name, tt.schema)
					continue
				}
				if got := specType(f.Type); got != prop.Type {
					t.Errorf("%s: decodes %q, spec type is %q", f.Name, got, prop.Type)
				}
				// A missing string is unambiguous as "", but a missing number or bool is not.
				scalar := prop.Type == "number" || prop.Type == "integer" || prop.Type == "boolean"
				if prop.Nullable && scalar && f.Type.Kind() != reflect.Pointer {
					t.Errorf("%s: nullable in spec, so null would become a zero value", f.Name)
				}
			}
			if tt.envelope {
				return
			}
			for name := range schema.Properties {
				if !seen[name] {
					t.Errorf("spec property %q is missing from the model", name)
				}
			}
		})
	}
}

func TestSplitRatio(t *testing.T) {
	tests := []struct {
		in   string
		want *SplitRatio
	}{
		{`"4:1"`, new(SplitRatio("4:1"))},
		{`2.5`, new(SplitRatio("2.5"))},
		{`null`, nil},
	}
	for _, tt := range tests {
		var got StockSplitV1
		if err := json.Unmarshal([]byte(`{"ratio":`+tt.in+`}`), &got); err != nil {
			t.Errorf("%s: %v", tt.in, err)
			continue
		}
		if !reflect.DeepEqual(got.Ratio, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.in, got.Ratio, tt.want)
		}
	}
	var bad StockSplitV1
	if err := json.Unmarshal([]byte(`{"ratio":{}}`), &bad); err == nil {
		t.Error("expected error for object ratio")
	}
}
