package analysis

import (
	"sort"

	"github.com/solarhell/ibkr-finance-analysis/flex"
)

type SymbolCommission struct {
	Symbol     string
	Category   string
	Commission float64
	Trades     int
}

type CommissionReport struct {
	BySymbol    []SymbolCommission
	ByCategory  map[string]float64
	TotalComm   float64
	TotalTrades int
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
				sc = &SymbolCommission{Symbol: t.Symbol, Category: t.AssetCategory}
				symbolMap[t.Symbol] = sc
			}
			sc.Commission += t.Commission
			sc.Trades++
		}
	}

	report := &CommissionReport{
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
