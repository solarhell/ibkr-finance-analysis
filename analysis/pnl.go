package analysis

import (
	"math"
	"sort"

	"github.com/solarhell/ibkr-finance-analysis/flex"
)

type SymbolPnL struct {
	Symbol      string  `json:"symbol"`
	RealizedPnL float64 `json:"realized_pnl"`
	Trades      int     `json:"trades"`
	Wins        int     `json:"wins"`
	Commission  float64 `json:"commission"`
}

type PeriodPnL struct {
	Period      string  `json:"period"`
	RealizedPnL float64 `json:"realized_pnl"`
	Trades      int     `json:"trades"`
	Commission  float64 `json:"commission"`
}

type PnLReport struct {
	BySymbol    []SymbolPnL `json:"by_symbol"`
	ByMonth     []PeriodPnL `json:"by_month"`
	TotalPnL    float64     `json:"total_pnl"`
	TotalTrades int         `json:"total_trades"`
	WinRate     float64     `json:"win_rate"`
	TotalComm   float64     `json:"total_commission"`
}

type realizedPnLEvent struct {
	symbol string
	date   string
	month  string
	amount float64
}

// fifoLot 表示一个持仓批次
type fifoLot struct {
	qty      float64
	unitCost float64 // 每单位成本（多头买入成本 / 空头收到的权利金），恒为正
	isShort  bool
}

// computeCostBasisFromTrades 返回每个标的当前持仓的 FIFO 总成本（仍持有的批次）
func computeCostBasisFromTrades(statements []flex.FlexStatement) map[string]float64 {
	var allTrades []flex.Trade
	for _, stmt := range statements {
		allTrades = append(allTrades, stmt.Trades...)
	}

	sorted := make([]flex.Trade, len(allTrades))
	copy(sorted, allTrades)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].DateTime < sorted[j].DateTime
	})

	openLots := make(map[string][]fifoLot)

	for _, t := range sorted {
		sym := t.Symbol
		qty := t.Quantity
		netCash := t.Proceeds + t.Commission

		if t.TransactionType == "BookTrade" {
			closeQty := math.Abs(qty)
			remaining := closeQty
			for remaining > 1e-9 && len(openLots[sym]) > 0 {
				l := &openLots[sym][0]
				match := math.Min(l.qty, remaining)
				l.qty -= match
				remaining -= match
				if l.qty < 1e-9 {
					openLots[sym] = openLots[sym][1:]
				}
			}
		} else if qty > 0 {
			remaining := qty
			for remaining > 1e-9 && len(openLots[sym]) > 0 && openLots[sym][0].isShort {
				l := &openLots[sym][0]
				match := math.Min(l.qty, remaining)
				l.qty -= match
				remaining -= match
				if l.qty < 1e-9 {
					openLots[sym] = openLots[sym][1:]
				}
			}
			if remaining > 1e-9 {
				unitCost := (-netCash) / qty
				openLots[sym] = append(openLots[sym], fifoLot{remaining, unitCost, false})
			}
		} else if qty < 0 {
			sellQty := -qty
			remaining := sellQty
			for remaining > 1e-9 && len(openLots[sym]) > 0 && !openLots[sym][0].isShort {
				l := &openLots[sym][0]
				match := math.Min(l.qty, remaining)
				l.qty -= match
				remaining -= match
				if l.qty < 1e-9 {
					openLots[sym] = openLots[sym][1:]
				}
			}
			if remaining > 1e-9 {
				unitPremium := netCash / sellQty
				openLots[sym] = append(openLots[sym], fifoLot{remaining, unitPremium, true})
			}
		}
	}

	result := make(map[string]float64)
	for sym, lots := range openLots {
		var totalCost float64
		for _, l := range lots {
			if !l.isShort {
				totalCost += l.qty * l.unitCost
			}
		}
		if totalCost > 0 {
			result[sym] = totalCost
		}
	}
	return result
}

func AnalyzePnL(statements []flex.FlexStatement, from, to string) *PnLReport {
	// FIFO 状态需要完整历史来承接跨周期持仓，但盈亏只归属到筛选范围内的平仓交易日期。
	var allTrades []flex.Trade
	for _, stmt := range statements {
		allTrades = append(allTrades, stmt.Trades...)
	}

	symbolMap := make(map[string]*SymbolPnL)
	monthMap := make(map[string]*PeriodPnL)

	var totalComm float64
	for _, t := range allTrades {
		if !inDateRange(t.TradeDate, from, to) {
			continue
		}
		totalComm += t.Commission

		sp, ok := symbolMap[t.Symbol]
		if !ok {
			sp = &SymbolPnL{Symbol: t.Symbol}
			symbolMap[t.Symbol] = sp
		}
		sp.Commission += t.Commission

		nd := normalizeDate(t.TradeDate)
		month := ""
		if len(nd) >= 6 {
			month = nd[:6]
		}
		mp, ok := monthMap[month]
		if !ok {
			mp = &PeriodPnL{Period: month}
			monthMap[month] = mp
		}
		mp.Commission += t.Commission

	}

	var totalPnL float64
	var totalTrades, totalWins int

	for _, event := range computeRealizedPnLEvents(allTrades) {
		if !inDateRange(event.date, from, to) || math.Abs(event.amount) < 1e-6 {
			continue
		}

		sp, ok := symbolMap[event.symbol]
		if !ok {
			sp = &SymbolPnL{Symbol: event.symbol}
			symbolMap[event.symbol] = sp
		}
		sp.RealizedPnL += event.amount
		sp.Trades++
		if event.amount > 0 {
			sp.Wins++
			totalWins++
		}
		totalTrades++
		totalPnL += event.amount

		mp, ok := monthMap[event.month]
		if !ok {
			mp = &PeriodPnL{Period: event.month}
			monthMap[event.month] = mp
		}
		mp.RealizedPnL += event.amount
		mp.Trades++
	}

	report := &PnLReport{
		TotalPnL:    totalPnL,
		TotalTrades: totalTrades,
		TotalComm:   totalComm,
	}
	if totalTrades > 0 {
		report.WinRate = float64(totalWins) / float64(totalTrades) * 100
	}

	for _, sp := range symbolMap {
		report.BySymbol = append(report.BySymbol, *sp)
	}
	sort.Slice(report.BySymbol, func(i, j int) bool {
		return report.BySymbol[i].RealizedPnL > report.BySymbol[j].RealizedPnL
	})

	for _, mp := range monthMap {
		report.ByMonth = append(report.ByMonth, *mp)
	}
	sort.Slice(report.ByMonth, func(i, j int) bool {
		return report.ByMonth[i].Period < report.ByMonth[j].Period
	})

	return report
}

func computeRealizedPnLEvents(trades []flex.Trade) []realizedPnLEvent {
	sorted := make([]flex.Trade, len(trades))
	copy(sorted, trades)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].DateTime < sorted[j].DateTime
	})

	openLots := make(map[string][]fifoLot)
	var events []realizedPnLEvent

	addEvent := func(t flex.Trade, amount float64) {
		date := normalizeDate(t.TradeDate)
		month := ""
		if len(date) >= 6 {
			month = date[:6]
		}
		events = append(events, realizedPnLEvent{
			symbol: t.Symbol,
			date:   date,
			month:  month,
			amount: amount,
		})
	}

	for _, t := range sorted {
		sym := t.Symbol
		qty := t.Quantity
		netCash := t.Proceeds + t.Commission

		if t.TransactionType == "BookTrade" {
			closeQty := math.Abs(qty)
			remaining := closeQty
			var realized float64
			for remaining > 1e-9 && len(openLots[sym]) > 0 {
				l := &openLots[sym][0]
				match := math.Min(l.qty, remaining)
				if l.isShort {
					realized += match * l.unitCost
				} else {
					realized -= match * l.unitCost
				}
				l.qty -= match
				remaining -= match
				if l.qty < 1e-9 {
					openLots[sym] = openLots[sym][1:]
				}
			}
			if math.Abs(realized) > 1e-9 {
				addEvent(t, realized)
			}
			continue
		}

		if qty > 0 {
			remaining := qty
			var realized float64
			for remaining > 1e-9 && len(openLots[sym]) > 0 && openLots[sym][0].isShort {
				l := &openLots[sym][0]
				match := math.Min(l.qty, remaining)
				costToClosePerUnit := (-netCash) / qty
				realized += match*l.unitCost - match*costToClosePerUnit
				l.qty -= match
				remaining -= match
				if l.qty < 1e-9 {
					openLots[sym] = openLots[sym][1:]
				}
			}
			if math.Abs(realized) > 1e-9 {
				addEvent(t, realized)
			}
			if remaining > 1e-9 {
				unitCost := (-netCash) / qty
				openLots[sym] = append(openLots[sym], fifoLot{remaining, unitCost, false})
			}
			continue
		}

		if qty < 0 {
			sellQty := -qty
			remaining := sellQty
			var realized float64
			for remaining > 1e-9 && len(openLots[sym]) > 0 && !openLots[sym][0].isShort {
				l := &openLots[sym][0]
				match := math.Min(l.qty, remaining)
				proceedsPerUnit := netCash / sellQty
				realized += match*proceedsPerUnit - match*l.unitCost
				l.qty -= match
				remaining -= match
				if l.qty < 1e-9 {
					openLots[sym] = openLots[sym][1:]
				}
			}
			if math.Abs(realized) > 1e-9 {
				addEvent(t, realized)
			}
			if remaining > 1e-9 {
				unitPremium := netCash / sellQty
				openLots[sym] = append(openLots[sym], fifoLot{remaining, unitPremium, true})
			}
		}
	}

	return events
}
