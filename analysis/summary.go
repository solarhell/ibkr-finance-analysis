package analysis

import (
	"sort"

	"github.com/solarhell/ibkr-finance-analysis/flex"
)

type PositionSummary struct {
	Symbol        string  `json:"symbol"`
	Category      string  `json:"category"`
	Currency      string  `json:"currency"`
	Position      float64 `json:"position"`
	MarkPrice     float64 `json:"mark_price"`
	CostBasis     float64 `json:"cost_basis"`
	PositionValue float64 `json:"position_value"`
	UnrealizedPnL float64 `json:"unrealized_pnl"`
}

type SummaryReport struct {
	Positions           []PositionSummary `json:"positions"`
	TotalValue          float64           `json:"total_value"`
	TotalUnrealPnL      float64           `json:"total_unrealized_pnl"`
	TotalRealPnL        float64           `json:"total_realized_pnl"`
	TotalDivNet         float64           `json:"total_dividend_net"`
	TotalDivTaxRefund   float64           `json:"total_dividend_tax_refund"`
	TotalWithholdingTax float64           `json:"total_withholding_tax"`
	TotalTaxReceivables float64           `json:"total_tax_receivables"`
	TotalCommission     float64           `json:"total_commission"`
	CashBalance         float64           `json:"cash_balance"`
	TotalDeposits       float64           `json:"total_deposits"`
	TotalWithdrawals    float64           `json:"total_withdrawals"`
	AccountValue        float64           `json:"account_value"`
}

func AnalyzeSummary(statements []flex.FlexStatement, from, to string) *SummaryReport {
	report := &SummaryReport{
		Positions:           nil,
		TotalValue:          0,
		TotalUnrealPnL:      0,
		TotalRealPnL:        0,
		TotalDivNet:         0,
		TotalDivTaxRefund:   0,
		TotalWithholdingTax: 0,
		TotalTaxReceivables: 0,
		TotalCommission:     0,
		CashBalance:         0,
		TotalDeposits:       0,
		TotalWithdrawals:    0,
		AccountValue:        0,
	}

	// 用 FIFO 推算持仓成本价（当 OpenPosition 里的 costBasisPrice 为 0 时）
	costBySymbol := computeCostBasisFromTrades(statements)
	latestToDate := latestStatementToDate(statements)

	// 持仓概览使用最新报表快照；收益类汇总再跨全部非重叠区间累计。
	for _, stmt := range statements {
		if stmt.ToDate != latestToDate {
			continue
		}
		for _, op := range stmt.OpenPositions {
			ps := summarizePosition(op, costBySymbol)
			report.Positions = append(report.Positions, ps)
			report.TotalValue += op.PositionValue
			report.TotalUnrealPnL += ps.UnrealizedPnL
		}
	}

	sort.Slice(report.Positions, func(i, j int) bool {
		return report.Positions[i].PositionValue > report.Positions[j].PositionValue
	})

	// 从 CashReport 获取期间数据（BASE_SUMMARY 行）
	for _, stmt := range statements {
		for _, cr := range stmt.CashReport {
			if cr.Currency != "BASE_SUMMARY" {
				continue
			}
			report.TotalCommission += cr.Commissions
			report.TotalDivNet += cr.Dividends + cr.WithholdingTax
			report.TotalDeposits += cr.Deposits
			report.TotalWithdrawals += cr.Withdrawals
			if stmt.ToDate == latestToDate {
				report.CashBalance = cr.EndingCash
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

// summarizePosition 生成持仓概览行；报表未给出成本价或未实现盈亏时，用 FIFO 推算的成本补齐。
func summarizePosition(op flex.OpenPosition, costBySymbol map[string]float64) PositionSummary {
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
	return PositionSummary{
		Symbol:        op.Symbol,
		Category:      op.AssetCategory,
		Currency:      op.Currency,
		Position:      op.Position,
		MarkPrice:     op.MarkPrice,
		CostBasis:     costBasis,
		PositionValue: op.PositionValue,
		UnrealizedPnL: unrealPnL,
	}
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
