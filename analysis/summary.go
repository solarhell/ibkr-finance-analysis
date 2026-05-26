package analysis

import (
	"sort"

	"github.com/solarhell/ibkr-finance-analysis/flex"
)

type PositionSummary struct {
	Symbol        string
	Category      string
	Currency      string
	Position      float64
	MarkPrice     float64
	CostBasis     float64
	PositionValue float64
	UnrealizedPnL float64
}

type SummaryReport struct {
	Positions           []PositionSummary
	TotalValue          float64
	TotalUnrealPnL      float64
	TotalRealPnL        float64
	TotalDivNet         float64
	TotalDivTaxRefund   float64
	TotalWithholdingTax float64
	TotalTaxReceivables float64
	TotalCommission     float64
	CashBalance         float64
	TotalDeposits       float64
	TotalWithdrawals    float64
	AccountValue        float64 // 持仓 + 现金
}

func AnalyzeSummary(statements []flex.FlexStatement, from, to string) *SummaryReport {
	report := &SummaryReport{}

	// 用 FIFO 推算持仓成本价（当 OpenPosition 里的 costBasisPrice 为 0 时）
	costBySymbol := computeCostBasisFromTrades(statements)
	latestToDate := latestStatementToDate(statements)

	// 持仓概览使用最新报表快照；收益类汇总再跨全部非重叠区间累计。
	for _, stmt := range statements {
		if stmt.ToDate != latestToDate {
			continue
		}
		for _, op := range stmt.OpenPositions {
			costBasis := op.CostBasis
			if costBasis == 0 {
				if totalCost, ok := costBySymbol[op.Symbol]; ok && op.Position > 0 {
					costBasis = totalCost / op.Position
				}
			}
			unrealPnL := op.FifoPnlUnrealized
			if unrealPnL == 0 && costBasis > 0 {
				unrealPnL = op.PositionValue - costBasis*op.Position
			}
			ps := PositionSummary{
				Symbol:        op.Symbol,
				Category:      op.AssetCategory,
				Currency:      op.Currency,
				Position:      op.Position,
				MarkPrice:     op.MarkPrice,
				CostBasis:     costBasis,
				PositionValue: op.PositionValue,
				UnrealizedPnL: unrealPnL,
			}
			report.Positions = append(report.Positions, ps)
			report.TotalValue += op.PositionValue
			report.TotalUnrealPnL += unrealPnL
		}
	}

	sort.Slice(report.Positions, func(i, j int) bool {
		return report.Positions[i].PositionValue > report.Positions[j].PositionValue
	})

	// 从 CashReport 获取期间数据（BASE_SUMMARY 行）
	for _, stmt := range statements {
		for _, cr := range stmt.CashReport {
			if cr.Currency == "BASE_SUMMARY" {
				report.TotalCommission += cr.Commissions
				report.TotalDivNet += cr.Dividends + cr.WithholdingTax
				report.TotalDeposits += cr.Deposits
				report.TotalWithdrawals += cr.Withdrawals
				if stmt.ToDate == latestToDate {
					report.CashBalance = cr.EndingCash
				}
			}
		}
	}

	// 已实现盈亏（从 Trades）
	pnl := AnalyzePnL(statements, from, to)
	report.TotalRealPnL = pnl.TotalPnL
	taxRefunds := AnalyzeDividendTaxRefunds(statements, from, to)
	report.TotalDivTaxRefund = taxRefunds.TotalRefund
	report.TotalWithholdingTax = taxRefunds.TotalWithholdingTax
	report.TotalTaxReceivables = taxRefunds.TotalTaxReceivables

	report.AccountValue = report.TotalValue + report.CashBalance

	return report
}

func latestStatementToDate(statements []flex.FlexStatement) string {
	var latest string
	for _, stmt := range statements {
		if stmt.ToDate > latest {
			latest = stmt.ToDate
		}
	}
	return latest
}
