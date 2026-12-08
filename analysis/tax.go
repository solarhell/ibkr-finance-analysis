package analysis

import (
	"fmt"
	"sort"
	"strings"

	"github.com/solarhell/ibkr-finance-analysis/flex"
)

type DividendTaxRefundEntry struct {
	Date          string  `json:"date"`
	Symbol        string  `json:"symbol"`
	Source        string  `json:"source"`
	Code          string  `json:"code"`
	Description   string  `json:"description"`
	Currency      string  `json:"currency"`
	Amount        float64 `json:"amount"`
	TransactionID string  `json:"transaction_id"`
}

type DividendTaxRefundReport struct {
	Entries                 []DividendTaxRefundEntry `json:"entries"`
	TotalRefund             float64                  `json:"total_refund"`
	TotalWithholdingTax     float64                  `json:"total_withholding_tax"`
	TotalTaxReceivables     float64                  `json:"total_tax_receivables"`
	TotalTransactionTax     float64                  `json:"total_transaction_tax"`
	TotalSalesTax           float64                  `json:"total_sales_tax"`
	StatementFundsScanned   int                      `json:"statement_funds_scanned"`
	CashTransactionsScanned int                      `json:"cash_transactions_scanned"`
}

func AnalyzeDividendTaxRefunds(statements []flex.FlexStatement, from, to string) *DividendTaxRefundReport {
	report := &DividendTaxRefundReport{
		Entries:                 []DividendTaxRefundEntry{},
		TotalRefund:             0,
		TotalWithholdingTax:     0,
		TotalTaxReceivables:     0,
		TotalTransactionTax:     0,
		TotalSalesTax:           0,
		StatementFundsScanned:   0,
		CashTransactionsScanned: 0,
	}
	seen := make(map[string]bool)

	for _, stmt := range statements {
		addCashReportTaxes(report, stmt.CashReport)
		addStatementOfFundsRefunds(report, seen, stmt.StatementOfFunds, from, to)
		addCashTransactionRefunds(report, seen, stmt.CashTransactions, from, to)
	}

	sort.Slice(report.Entries, func(i, j int) bool {
		if report.Entries[i].Date == report.Entries[j].Date {
			return report.Entries[i].TransactionID < report.Entries[j].TransactionID
		}
		return report.Entries[i].Date < report.Entries[j].Date
	})

	return report
}

// addCashReportTaxes 累计 CashReport 中 BASE_SUMMARY 行的各项税费。
func addCashReportTaxes(report *DividendTaxRefundReport, cashReport []flex.CashReportCurrency) {
	for _, cr := range cashReport {
		if cr.Currency != "BASE_SUMMARY" {
			continue
		}
		report.TotalWithholdingTax += cr.WithholdingTax
		report.TotalTaxReceivables += cr.TaxReceivables
		report.TotalTransactionTax += cr.TransactionTax
		report.TotalSalesTax += cr.SalesTax
	}
}

// addStatementOfFundsRefunds 从资金流水中挑出区间内的股息税退还。
func addStatementOfFundsRefunds(
	report *DividendTaxRefundReport,
	seen map[string]bool,
	lines []flex.StatementOfFundsLine,
	from, to string,
) {
	for _, line := range lines {
		report.StatementFundsScanned++
		date := normalizeDate(firstNonEmpty(line.SettleDate, line.Date, line.ReportDate))
		if !inDateRange(date, from, to) {
			continue
		}
		if !looksLikeDividendTaxRefund(line.ActivityCode, line.ActivityDescription, line.Description, line.Amount) {
			continue
		}
		entry := DividendTaxRefundEntry{
			Date:          date,
			Symbol:        line.Symbol,
			Source:        "StatementOfFunds",
			Code:          line.ActivityCode,
			Description:   firstNonEmpty(line.ActivityDescription, line.Description),
			Currency:      line.Currency,
			Amount:        line.Amount,
			TransactionID: line.TransactionID,
		}
		addTaxRefundEntry(report, seen, entry)
	}
}

// addCashTransactionRefunds 从现金流水中挑出区间内的股息税退还；有 DETAIL 明细行时忽略 SUMMARY 行。
func addCashTransactionRefunds(
	report *DividendTaxRefundReport,
	seen map[string]bool,
	cashTransactions []flex.CashTransaction,
	from, to string,
) {
	hasDetail := hasDetailRows(cashTransactions)
	for _, ct := range cashTransactions {
		report.CashTransactionsScanned++
		if hasDetail && ct.LevelOfDetail == "SUMMARY" {
			continue
		}
		date := normalizeDate(firstNonEmpty(ct.TradeDate, ct.ReportDate, ct.DateTime))
		if !inDateRange(date, from, to) {
			continue
		}
		if !looksLikeDividendTaxRefund(ct.Type, ct.Description, ct.Code, ct.Amount) {
			continue
		}
		entry := DividendTaxRefundEntry{
			Date:          date,
			Symbol:        ct.Symbol,
			Source:        "CashTransactions",
			Code:          firstNonEmpty(ct.Type, ct.Code),
			Description:   ct.Description,
			Currency:      ct.Currency,
			Amount:        ct.Amount,
			TransactionID: ct.TransactionID,
		}
		addTaxRefundEntry(report, seen, entry)
	}
}

func addTaxRefundEntry(report *DividendTaxRefundReport, seen map[string]bool, entry DividendTaxRefundEntry) {
	key := entry.TransactionID
	if key == "" {
		key = strings.Join([]string{entry.Date, entry.Symbol, entry.Source, entry.Code, entry.Description, fmt.Sprintf("%.8f", entry.Amount)}, "|")
	}
	if seen[key] {
		return
	}
	seen[key] = true
	report.Entries = append(report.Entries, entry)
	report.TotalRefund += entry.Amount
}

func looksLikeDividendTaxRefund(code, description, extra string, amount float64) bool {
	text := strings.ToLower(strings.Join([]string{code, description, extra}, " "))
	if !strings.Contains(text, "tax") && !strings.Contains(text, "withhold") {
		return false
	}
	if strings.Contains(text, "refund") ||
		strings.Contains(text, "reclaim") ||
		strings.Contains(text, "repaid") ||
		strings.Contains(text, "repayment") ||
		strings.Contains(text, "overwithheld") ||
		strings.Contains(text, "reversal") ||
		strings.Contains(text, "adjustment") {
		return amount > 0
	}
	return amount > 0
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
