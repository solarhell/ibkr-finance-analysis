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
	symbolEntry := func(sym string) *SymbolDividend {
		sd, ok := symbolMap[sym]
		if !ok {
			sd = &SymbolDividend{Symbol: sym, Gross: 0, Withholding: 0, Net: 0, Transactions: 0}
			symbolMap[sym] = sd
		}
		return sd
	}

	var totalGross, totalWithhold float64
	var totalCount int

	for _, stmt := range statements {
		hasDetail := hasDetailRows(stmt.CashTransactions)

		for _, ct := range stmt.CashTransactions {
			if hasDetail && ct.LevelOfDetail == "SUMMARY" {
				continue
			}
			if !inDateRange(normalizeDate(ct.TradeDate), from, to) {
				continue
			}

			switch ct.Type {
			case "Dividends", "Payment In Lieu Of Dividends":
				totalGross += ct.Amount
				totalCount++
				sd := symbolEntry(ct.Symbol)
				sd.Gross += ct.Amount
				sd.Transactions++

			case "Withholding Tax":
				totalWithhold += ct.Amount // 通常为负数
				symbolEntry(ct.Symbol).Withholding += ct.Amount
			}
		}
	}

	report := &DividendReport{
		BySymbol:      nil,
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

// hasDetailRows 判断现金流水是否包含 DETAIL 明细行；有明细时应忽略 SUMMARY 汇总行，避免重复计算。
func hasDetailRows(cashTransactions []flex.CashTransaction) bool {
	for _, ct := range cashTransactions {
		if ct.LevelOfDetail == "DETAIL" {
			return true
		}
	}
	return false
}
