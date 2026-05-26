package analysis

import (
	"math"
	"testing"

	"github.com/solarhell/ibkr-finance-analysis/flex"
)

func TestAnalyzePnLCarriesFIFOAcrossPeriodBoundary(t *testing.T) {
	statements := []flex.FlexStatement{{
		Trades: []flex.Trade{
			{
				Symbol:     "XYZ",
				TradeDate:  "2025-12-15",
				DateTime:   "2025-12-15;09:30:00",
				Quantity:   10,
				Proceeds:   -1000,
				Commission: -1,
			},
			{
				Symbol:     "XYZ",
				TradeDate:  "2026-01-10",
				DateTime:   "2026-01-10;09:30:00",
				Quantity:   -4,
				Proceeds:   480,
				Commission: -1,
			},
			{
				Symbol:     "XYZ",
				TradeDate:  "2026-02-20",
				DateTime:   "2026-02-20;09:30:00",
				Quantity:   -6,
				Proceeds:   660,
				Commission: -1.2,
			},
		},
	}}

	report := AnalyzePnL(statements, "20260101", "20260131")

	assertFloat(t, report.TotalPnL, 78.6)
	if report.TotalTrades != 1 {
		t.Fatalf("TotalTrades = %d, want 1", report.TotalTrades)
	}
	assertFloat(t, report.TotalComm, -1)
	if len(report.ByMonth) != 1 || report.ByMonth[0].Period != "202601" {
		t.Fatalf("ByMonth = %#v, want one 202601 row", report.ByMonth)
	}
	assertFloat(t, report.ByMonth[0].RealizedPnL, 78.6)
	if len(report.BySymbol) != 1 || report.BySymbol[0].Symbol != "XYZ" {
		t.Fatalf("BySymbol = %#v, want one XYZ row", report.BySymbol)
	}
	assertFloat(t, report.BySymbol[0].RealizedPnL, 78.6)
}

func TestAnalyzePnLRecordsShortBookTradeExpiryOnExpiryDate(t *testing.T) {
	statements := []flex.FlexStatement{{
		Trades: []flex.Trade{
			{
				Symbol:     "OPT",
				TradeDate:  "2026-01-05",
				DateTime:   "2026-01-05;09:30:00",
				Quantity:   -1,
				Proceeds:   100,
				Commission: -0.5,
			},
			{
				Symbol:          "OPT",
				TradeDate:       "2026-02-20",
				DateTime:        "2026-02-20;16:00:00",
				Quantity:        1,
				TransactionType: "BookTrade",
			},
		},
	}}

	report := AnalyzePnL(statements, "20260201", "20260228")

	assertFloat(t, report.TotalPnL, 99.5)
	if report.TotalTrades != 1 {
		t.Fatalf("TotalTrades = %d, want 1", report.TotalTrades)
	}
	if len(report.ByMonth) != 1 || report.ByMonth[0].Period != "202602" {
		t.Fatalf("ByMonth = %#v, want one 202602 row", report.ByMonth)
	}
}

func assertFloat(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("got %.10f, want %.10f", got, want)
	}
}
