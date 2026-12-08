package analysis_test

import (
	"testing"

	"github.com/solarhell/ibkr-finance-analysis/analysis"
	"github.com/solarhell/ibkr-finance-analysis/flex"
)

func TestAnalyzePnLCarriesFIFOAcrossPeriodBoundary(t *testing.T) {
	t.Parallel()

	stmt := newStatement()
	stmt.Trades = []flex.Trade{
		newTrade("XYZ", "2025-12-15", "2025-12-15;09:30:00", 10, -1000, -1),
		newTrade("XYZ", "2026-01-10", "2026-01-10;09:30:00", -4, 480, -1),
		newTrade("XYZ", "2026-02-20", "2026-02-20;09:30:00", -6, 660, -1.2),
	}
	statements := []flex.FlexStatement{stmt}

	report := analysis.AnalyzePnL(statements, "20260101", "20260131")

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
	t.Parallel()

	expiry := newTrade("OPT", "2026-02-20", "2026-02-20;16:00:00", 1, 0, 0)
	expiry.TransactionType = "BookTrade"
	stmt := newStatement()
	stmt.Trades = []flex.Trade{
		newTrade("OPT", "2026-01-05", "2026-01-05;09:30:00", -1, 100, -0.5),
		expiry,
	}
	statements := []flex.FlexStatement{stmt}

	report := analysis.AnalyzePnL(statements, "20260201", "20260228")

	assertFloat(t, report.TotalPnL, 99.5)
	if report.TotalTrades != 1 {
		t.Fatalf("TotalTrades = %d, want 1", report.TotalTrades)
	}
	if len(report.ByMonth) != 1 || report.ByMonth[0].Period != "202602" {
		t.Fatalf("ByMonth = %#v, want one 202602 row", report.ByMonth)
	}
}
