package analysis

import (
	"sort"

	"github.com/solarhell/ibkr-finance-analysis/flex"
)

type SymbolDividend struct {
	Symbol       string  `json:"symbol"`
	Gross        float64 `json:"gross"`
	Withholding  float64 `json:"withholding"`
	Net          float64 `json:"net"`
	Transactions int     `json:"transactions"`
}

type DividendReport struct {
	BySymbol      []SymbolDividend `json:"by_symbol"`
	TotalGross    float64          `json:"total_gross"`
	TotalWithhold float64          `json:"total_withholding"`
	TotalNet      float64          `json:"total_net"`
	TotalCount    int              `json:"total_count"`
}

func AnalyzeDividends(statements []flex.FlexStatement, from, to string) *DividendReport {
	symbolMap := make(map[string]*SymbolDividend)

	var totalGross, totalWithhold float64
	var totalCount int

	for _, stmt := range statements {
		hasDetailRows := false
		for _, ct := range stmt.CashTransactions {
			if ct.LevelOfDetail == "DETAIL" {
				hasDetailRows = true
				break
			}
		}

		for _, ct := range stmt.CashTransactions {
			if hasDetailRows && ct.LevelOfDetail == "SUMMARY" {
				continue
			}
			if !inDateRange(normalizeDate(ct.TradeDate), from, to) {
				continue
			}

			switch ct.Type {
			case "Dividends", "Payment In Lieu Of Dividends":
				totalGross += ct.Amount
				totalCount++
				sd, ok := symbolMap[ct.Symbol]
				if !ok {
					sd = &SymbolDividend{Symbol: ct.Symbol}
					symbolMap[ct.Symbol] = sd
				}
				sd.Gross += ct.Amount
				sd.Transactions++

			case "Withholding Tax":
				totalWithhold += ct.Amount // 通常为负数
				sd, ok := symbolMap[ct.Symbol]
				if !ok {
					sd = &SymbolDividend{Symbol: ct.Symbol}
					symbolMap[ct.Symbol] = sd
				}
				sd.Withholding += ct.Amount
			}
		}
	}

	report := &DividendReport{
		TotalGross:    totalGross,
		TotalWithhold: totalWithhold,
		TotalNet:      totalGross + totalWithhold, // withholding 为负数
		TotalCount:    totalCount,
	}

	for _, sd := range symbolMap {
		sd.Net = sd.Gross + sd.Withholding
		report.BySymbol = append(report.BySymbol, *sd)
	}
	sort.Slice(report.BySymbol, func(i, j int) bool {
		return report.BySymbol[i].Net > report.BySymbol[j].Net
	})

	return report
}
