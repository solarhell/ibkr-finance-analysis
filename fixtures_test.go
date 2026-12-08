package main

import "github.com/solarhell/ibkr-finance-analysis/flex"

// 以下辅助函数返回字段齐全的零值字面量，用例按需改写字段。

func newStatement() flex.FlexStatement {
	return flex.FlexStatement{
		AccountID:        "",
		FromDate:         "",
		ToDate:           "",
		WhenGenerated:    "",
		Trades:           nil,
		OpenPositions:    nil,
		CashTransactions: nil,
		CashReport:       nil,
		CorporateActions: nil,
		Transfers:        nil,
		StatementOfFunds: nil,
	}
}

func newTrade(symbol, tradeDate, dateTime string, quantity, proceeds float64) flex.Trade {
	return flex.Trade{
		Symbol:          symbol,
		Description:     "",
		AssetCategory:   "",
		Currency:        "",
		TradeDate:       tradeDate,
		DateTime:        dateTime,
		Quantity:        quantity,
		TradePrice:      0,
		Proceeds:        proceeds,
		Cost:            0,
		RealizedPnL:     0,
		Commission:      0,
		CommissionCurr:  "",
		BuySell:         "",
		OpenCloseInd:    "",
		TransactionType: "",
		NetCash:         0,
		FxRateToBase:    0,
		TransactionID:   "",
		OrderID:         "",
	}
}
