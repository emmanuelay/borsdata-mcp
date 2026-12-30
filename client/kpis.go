package client

import (
	"fmt"
	"net/url"

	"github.com/emmanuelay/borsdata-mcp/models"
)

// GetKpisUpdated returns update timestamps for KPI calculations.
func (c *Client) GetKpisUpdated() (*models.KpisCalcUpdatedResponse, error) {
	var resp models.KpisCalcUpdatedResponse
	if err := c.getJSON("/v1/instruments/kpis/updated", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetKpiHistory returns KPI history for an instrument and KPI.
// reportType: year, r12, or quarter
// priceType: mean, high, or low
func (c *Client) GetKpiHistory(insID int64, kpiID int, reportType, priceType string, maxCount int) (*models.KpisHistoryResponse, error) {
	if err := checkPathSegments(reportType, priceType); err != nil {
		return nil, err
	}
	params := url.Values{}
	if maxCount > 0 {
		params.Set("maxCount", fmt.Sprintf("%d", maxCount))
	}
	var resp models.KpisHistoryResponse
	path := fmt.Sprintf("/v1/instruments/%d/kpis/%d/%s/%s/history", insID, kpiID, reportType, priceType)
	if err := c.getJSON(path, params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetKpiScreener returns a single KPI value for an instrument.
// calcGroup and calcType must be a documented pair for the KPI, e.g. last/latest or 5year/mean:
// https://github.com/Borsdata-Sweden/API/wiki/KPI-Screener
func (c *Client) GetKpiScreener(insID int64, kpiID int, calcGroup, calcType string) (*models.KpiScreenerResponse, error) {
	if err := checkPathSegments(calcGroup, calcType); err != nil {
		return nil, err
	}
	var resp models.KpiScreenerResponse
	path := fmt.Sprintf("/v1/instruments/%d/kpis/%d/%s/%s", insID, kpiID, calcGroup, calcType)
	if err := c.getJSON(path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetKpiListScreener returns a KPI value for all instruments.
// calcGroup and calcType must be a documented pair for the KPI, e.g. last/latest or 5year/mean:
// https://github.com/Borsdata-Sweden/API/wiki/KPI-Screener
func (c *Client) GetKpiListScreener(kpiID int, calcGroup, calcType string) (*models.KpisAllCompResponse, error) {
	if err := checkPathSegments(calcGroup, calcType); err != nil {
		return nil, err
	}
	var resp models.KpisAllCompResponse
	path := fmt.Sprintf("/v1/instruments/kpis/%d/%s/%s", kpiID, calcGroup, calcType)
	if err := c.getJSON(path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetGlobalKpiListScreener returns a KPI value for all global instruments.
// Requires Pro+ API access.
func (c *Client) GetGlobalKpiListScreener(kpiID int, calcGroup, calcType string) (*models.KpisAllCompResponse, error) {
	if err := checkPathSegments(calcGroup, calcType); err != nil {
		return nil, err
	}
	var resp models.KpisAllCompResponse
	path := fmt.Sprintf("/v1/instruments/global/kpis/%d/%s/%s", kpiID, calcGroup, calcType)
	if err := c.getJSON(path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetKpiSummary returns KPI summary for an instrument.
// reportType: year, r12, or quarter
func (c *Client) GetKpiSummary(insID int64, reportType string, maxCount int) (*models.KpisSummaryResponse, error) {
	if err := checkPathSegments(reportType); err != nil {
		return nil, err
	}
	params := url.Values{}
	if maxCount > 0 {
		params.Set("maxCount", fmt.Sprintf("%d", maxCount))
	}
	var resp models.KpisSummaryResponse
	path := fmt.Sprintf("/v1/instruments/%d/kpis/%s/summary", insID, reportType)
	if err := c.getJSON(path, params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
