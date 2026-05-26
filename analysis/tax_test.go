package analysis

import (
	"testing"

	"github.com/solarhell/ibkr-finance-analysis/flex"
)

func TestAnalyzeDividendTaxRefundsUsesPostedCashFlows(t *testing.T) {
	statements := []flex.FlexStatement{{
		CashReport: []flex.CashReportCurrency{{
			Currency:       "BASE_SUMMARY",
			WithholdingTax: -10,
			TaxReceivables: 2.5,
			TransactionTax: -0.4,
			SalesTax:       -0.2,
		}},
		StatementOfFunds: []flex.StatementOfFundsLine{
			{
				Symbol:              "SCHD",
				Currency:            "USD",
				SettleDate:          "2026-01-20",
				ActivityCode:        "TAX_RECLAIM",
				ActivityDescription: "Dividend tax reclaim paid",
				Amount:              4.5,
				TransactionID:       "sof-refund",
			},
			{
				Symbol:              "SCHD",
				Currency:            "USD",
				SettleDate:          "2026-01-21",
				ActivityCode:        "WITHHOLDING_TAX",
				ActivityDescription: "Dividend withholding tax",
				Amount:              -2,
				TransactionID:       "sof-withholding",
			},
		},
		CashTransactions: []flex.CashTransaction{
			{
				Symbol:        "SCHD",
				Currency:      "USD",
				Amount:        999,
				Type:          "Withholding Tax Refund",
				TradeDate:     "2026-01-10",
				Description:   "summary row should be ignored when detail exists",
				LevelOfDetail: "SUMMARY",
				TransactionID: "summary-refund",
			},
			{
				Symbol:        "SCHD",
				Currency:      "USD",
				Amount:        3,
				Type:          "Withholding Tax Refund",
				TradeDate:     "2026-01-10",
				Description:   "posted refund",
				LevelOfDetail: "DETAIL",
				TransactionID: "cash-refund",
			},
			{
				Symbol:        "SCHD",
				Currency:      "USD",
				Amount:        -1,
				Type:          "Withholding Tax",
				TradeDate:     "2026-01-11",
				Description:   "ordinary withholding should not be a refund",
				LevelOfDetail: "DETAIL",
				TransactionID: "cash-withholding",
			},
		},
	}}

	report := AnalyzeDividendTaxRefunds(statements, "20260101", "20260131")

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
