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

// sortTradesByTime 返回按成交时间升序排列的交易副本。
func sortTradesByTime(trades []flex.Trade) []flex.Trade {
	sorted := make([]flex.Trade, len(trades))
	copy(sorted, trades)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].DateTime < sorted[j].DateTime
	})
	return sorted
}

// fifoBook 按标的记录仍持有的 FIFO 批次。
type fifoBook map[string][]fifoLot

// apply 把一笔交易计入持仓批次，返回这笔交易平仓产生的已实现盈亏。
//
// BookTrade（到期、行权等）按数量绝对值平掉任意方向的批次；
// 买入先平空头批次，卖出先平多头批次，剩余数量开新批次。
func (b fifoBook) apply(t flex.Trade) float64 {
	sym := t.Symbol
	qty := t.Quantity
	netCash := t.Proceeds + t.Commission

	switch {
	case t.TransactionType == "BookTrade":
		_, realized := b.close(sym, math.Abs(qty), anyLot, func(realized float64, l fifoLot, match float64) float64 {
			if l.isShort {
				return realized + match*l.unitCost
			}
			return realized - match*l.unitCost
		})
		return realized
	case qty > 0:
		costToClosePerUnit := (-netCash) / qty
		remaining, realized := b.close(sym, qty, isShortLot, func(realized float64, l fifoLot, match float64) float64 {
			return realized + (match*l.unitCost - match*costToClosePerUnit)
		})
		if remaining > 1e-9 {
			unitCost := (-netCash) / qty
			b[sym] = append(b[sym], fifoLot{qty: remaining, unitCost: unitCost, isShort: false})
		}
		return realized
	case qty < 0:
		sellQty := -qty
		proceedsPerUnit := netCash / sellQty
		remaining, realized := b.close(sym, sellQty, isLongLot, func(realized float64, l fifoLot, match float64) float64 {
			return realized + (match*proceedsPerUnit - match*l.unitCost)
		})
		if remaining > 1e-9 {
			unitPremium := netCash / sellQty
			b[sym] = append(b[sym], fifoLot{qty: remaining, unitCost: unitPremium, isShort: true})
		}
		return realized
	default:
		return 0
	}
}

// close 按 FIFO 用 qty 数量依次平掉 sym 头部满足 canMatch 的批次，
// 每次匹配用 realize 把该次已实现盈亏累加到 realized。返回未匹配的剩余数量与累计已实现盈亏。
func (b fifoBook) close(
	sym string,
	qty float64,
	canMatch func(fifoLot) bool,
	realize func(realized float64, l fifoLot, match float64) float64,
) (float64, float64) {
	remaining := qty
	var realized float64
	for remaining > 1e-9 && len(b[sym]) > 0 && canMatch(b[sym][0]) {
		l := &b[sym][0]
		match := math.Min(l.qty, remaining)
		realized = realize(realized, *l, match)
		l.qty -= match
		remaining -= match
		if l.qty < 1e-9 {
			b[sym] = b[sym][1:]
		}
	}
	return remaining, realized
}

func anyLot(fifoLot) bool { return true }

func isShortLot(l fifoLot) bool { return l.isShort }

func isLongLot(l fifoLot) bool { return !l.isShort }

// computeCostBasisFromTrades 返回每个标的当前持仓的 FIFO 总成本（仍持有的批次）
func computeCostBasisFromTrades(statements []flex.FlexStatement) map[string]float64 {
	var allTrades []flex.Trade
	for _, stmt := range statements {
		allTrades = append(allTrades, stmt.Trades...)
	}

	openLots := make(fifoBook)
	for _, t := range sortTradesByTime(allTrades) {
		openLots.apply(t)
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

// pnlAccumulator 按标的、按月份累计盈亏。
type pnlAccumulator struct {
	bySymbol map[string]*SymbolPnL
	byMonth  map[string]*PeriodPnL
}

func (a pnlAccumulator) symbol(sym string) *SymbolPnL {
	sp, ok := a.bySymbol[sym]
	if !ok {
		sp = &SymbolPnL{Symbol: sym, RealizedPnL: 0, Trades: 0, Wins: 0, Commission: 0}
		a.bySymbol[sym] = sp
	}
	return sp
}

func (a pnlAccumulator) month(month string) *PeriodPnL {
	mp, ok := a.byMonth[month]
	if !ok {
		mp = &PeriodPnL{Period: month, RealizedPnL: 0, Trades: 0, Commission: 0}
		a.byMonth[month] = mp
	}
	return mp
}

// monthOf 返回日期（YYYYMMDD 或 YYYY-MM-DD）所在月份 YYYYMM，日期过短时返回空串。
func monthOf(date string) string {
	nd := normalizeDate(date)
	if len(nd) >= 6 {
		return nd[:6]
	}
	return ""
}

func AnalyzePnL(statements []flex.FlexStatement, from, to string) *PnLReport {
	// FIFO 状态需要完整历史来承接跨周期持仓，但盈亏只归属到筛选范围内的平仓交易日期。
	var allTrades []flex.Trade
	for _, stmt := range statements {
		allTrades = append(allTrades, stmt.Trades...)
	}

	acc := pnlAccumulator{
		bySymbol: make(map[string]*SymbolPnL),
		byMonth:  make(map[string]*PeriodPnL),
	}

	var totalComm float64
	for _, t := range allTrades {
		if !inDateRange(t.TradeDate, from, to) {
			continue
		}
		totalComm += t.Commission
		acc.symbol(t.Symbol).Commission += t.Commission
		acc.month(monthOf(t.TradeDate)).Commission += t.Commission
	}

	var totalPnL float64
	var totalTrades, totalWins int

	for _, event := range computeRealizedPnLEvents(allTrades) {
		if !inDateRange(event.date, from, to) || math.Abs(event.amount) < 1e-6 {
			continue
		}

		sp := acc.symbol(event.symbol)
		sp.RealizedPnL += event.amount
		sp.Trades++
		if event.amount > 0 {
			sp.Wins++
			totalWins++
		}
		totalTrades++
		totalPnL += event.amount

		mp := acc.month(event.month)
		mp.RealizedPnL += event.amount
		mp.Trades++
	}

	report := &PnLReport{
		BySymbol:    nil,
		ByMonth:     nil,
		TotalPnL:    totalPnL,
		TotalTrades: totalTrades,
		WinRate:     0,
		TotalComm:   totalComm,
	}
	if totalTrades > 0 {
		report.WinRate = float64(totalWins) / float64(totalTrades) * 100
	}

	for _, sp := range acc.bySymbol {
		report.BySymbol = append(report.BySymbol, *sp)
	}
	sort.Slice(report.BySymbol, func(i, j int) bool {
		return report.BySymbol[i].RealizedPnL > report.BySymbol[j].RealizedPnL
	})

	for _, mp := range acc.byMonth {
		report.ByMonth = append(report.ByMonth, *mp)
	}
	sort.Slice(report.ByMonth, func(i, j int) bool {
		return report.ByMonth[i].Period < report.ByMonth[j].Period
	})

	return report
}

func computeRealizedPnLEvents(trades []flex.Trade) []realizedPnLEvent {
	openLots := make(fifoBook)
	var events []realizedPnLEvent

	for _, t := range sortTradesByTime(trades) {
		realized := openLots.apply(t)
		if math.Abs(realized) > 1e-9 {
			date := normalizeDate(t.TradeDate)
			events = append(events, realizedPnLEvent{
				symbol: t.Symbol,
				date:   date,
				month:  monthOf(date),
				amount: realized,
			})
		}
	}

	return events
}
