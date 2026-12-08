package analysis_test

import (
	"testing"

	"github.com/solarhell/ibkr-finance-analysis/analysis"
	"github.com/solarhell/ibkr-finance-analysis/flex"
)

func TestAnalyzeDividendTaxRefundsUsesPostedCashFlows(t *testing.T) {
	t.Parallel()

	baseSummary := newCashReportCurrency()
	baseSummary.Currency = "BASE_SUMMARY"
	baseSummary.WithholdingTax = -10
	baseSummary.TaxReceivables = 2.5
	baseSummary.TransactionTax = -0.4
	baseSummary.SalesTax = -0.2

	fundsLine := func(settleDate, code, description string, amount float64, transactionID string) flex.StatementOfFundsLine {
		line := newStatementOfFundsLine()
		line.Symbol = "SCHD"
		line.Currency = "USD"
		line.SettleDate = settleDate
		line.ActivityCode = code
		line.ActivityDescription = description
		line.Amount = amount
		line.TransactionID = transactionID
		return line
	}
	cashTransaction := func(amount float64, typ, tradeDate, description, level, transactionID string) flex.CashTransaction {
		ct := newCashTransaction()
		ct.Symbol = "SCHD"
		ct.Currency = "USD"
		ct.Amount = amount
		ct.Type = typ
		ct.TradeDate = tradeDate
		ct.Description = description
		ct.LevelOfDetail = level
		ct.TransactionID = transactionID
		return ct
	}

	stmt := newStatement()
	stmt.CashReport = []flex.CashReportCurrency{baseSummary}
	stmt.StatementOfFunds = []flex.StatementOfFundsLine{
		fundsLine("2026-01-20", "TAX_RECLAIM", "Dividend tax reclaim paid", 4.5, "sof-refund"),
		fundsLine("2026-01-21", "WITHHOLDING_TAX", "Dividend withholding tax", -2, "sof-withholding"),
	}
	stmt.CashTransactions = []flex.CashTransaction{
		cashTransaction(999, "Withholding Tax Refund", "2026-01-10",
			"summary row should be ignored when detail exists", "SUMMARY", "summary-refund"),
		cashTransaction(3, "Withholding Tax Refund", "2026-01-10", "posted refund", "DETAIL", "cash-refund"),
		cashTransaction(-1, "Withholding Tax", "2026-01-11",
			"ordinary withholding should not be a refund", "DETAIL", "cash-withholding"),
	}
	statements := []flex.FlexStatement{stmt}

	report := analysis.AnalyzeDividendTaxRefunds(statements, "20260101", "20260131")

	assertFloat(t, report.TotalRefund, 7.5)
	assertFloat(t, report.TotalWithholdingTax, -10)
	assertFloat(t, report.TotalTaxReceivables, 2.5)
	assertFloat(t, report.TotalTransactionTax, -0.4)
	assertFloat(t, report.TotalSalesTax, -0.2)
	if len(report.Entries) != 2 {
		t.Fatalf("len(Entries) = %d, want 2: %#v", len(report.Entries), report.Entries)
	}
	if report.Entries[0].Source != "CashTransactions" || report.Entries[1].Source != "StatementOfFunds" {
		t.Fatalf("Entries not sorted/identified as expected: %#v", report.Entries)
	}
}
