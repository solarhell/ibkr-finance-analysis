package analysis

import (
	"sort"

	"github.com/solarhell/ibkr-finance-analysis/flex"
)

type SymbolCommission struct {
	Symbol     string  `json:"symbol"`
	Category   string  `json:"category"`
	Commission float64 `json:"commission"`
	Trades     int     `json:"trades"`
}

type CommissionReport struct {
	BySymbol    []SymbolCommission `json:"by_symbol"`
	ByCategory  map[string]float64 `json:"by_category"`
	TotalComm   float64            `json:"total_commission"`
	TotalTrades int                `json:"total_trades"`
}

func AnalyzeCommissions(statements []flex.FlexStatement, from, to string) *CommissionReport {
	symbolMap := make(map[string]*SymbolCommission)
	catMap := make(map[string]float64)

	var totalComm float64
	var totalTrades int

	for _, stmt := range statements {
		for _, t := range stmt.Trades {
			if !inDateRange(t.TradeDate, from, to) {
				continue
			}

			totalComm += t.Commission
			totalTrades++
			catMap[t.AssetCategory] += t.Commission

			sc, ok := symbolMap[t.Symbol]
			if !ok {
				sc = &SymbolCommission{Symbol: t.Symbol, Category: t.AssetCategory, Commission: 0, Trades: 0}
				symbolMap[t.Symbol] = sc
			}
			sc.Commission += t.Commission
			sc.Trades++
		}
	}

	report := &CommissionReport{
		BySymbol:    nil,
		ByCategory:  catMap,
		TotalComm:   totalComm,
		TotalTrades: totalTrades,
	}

	for _, sc := range symbolMap {
		report.BySymbol = append(report.BySymbol, *sc)
	}
	sort.Slice(report.BySymbol, func(i, j int) bool {
		return report.BySymbol[i].Commission < report.BySymbol[j].Commission // 佣金为负数，按绝对值排序
	})

	return report
}
