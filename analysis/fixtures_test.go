package analysis_test

import (
	"math"
	"testing"

	"github.com/solarhell/ibkr-finance-analysis/flex"
)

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

func newTrade(symbol, tradeDate, dateTime string, quantity, proceeds, commission float64) flex.Trade {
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
		Commission:      commission,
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

func newCashTransaction() flex.CashTransaction {
	return flex.CashTransaction{
		AccountID:     "",
		Symbol:        "",
		Description:   "",
		Currency:      "",
		Amount:        0,
		Type:          "",
		DateTime:      "",
		TradeDate:     "",
		FxRateToBase:  0,
		TransactionID: "",
		ActionID:      "",
		ReportDate:    "",
		Code:          "",
		LevelOfDetail: "",
	}
}

func newStatementOfFundsLine() flex.StatementOfFundsLine {
	return flex.StatementOfFundsLine{
		AccountID:           "",
		Currency:            "",
		Symbol:              "",
		Description:         "",
		ReportDate:          "",
		Date:                "",
		SettleDate:          "",
		ActivityCode:        "",
		ActivityDescription: "",
		Debit:               0,
		Credit:              0,
		Amount:              0,
		Balance:             0,
		TransactionID:       "",
		ActionID:            "",
		LevelOfDetail:       "",
	}
}

func newCashReportCurrency() flex.CashReportCurrency {
	return flex.CashReportCurrency{
		AccountID:             "",
		Currency:              "",
		LevelOfDetail:         "",
		FromDate:              "",
		ToDate:                "",
		Commissions:           0,
		CommissionsMTD:        0,
		CommissionsYTD:        0,
		Dividends:             0,
		DividendsMTD:          0,
		DividendsYTD:          0,
		TransactionTax:        0,
		TaxReceivables:        0,
		SalesTax:              0,
		WithholdingTax:        0,
		WithholdingMTD:        0,
		WithholdingYTD:        0,
		BrokerInterest:        0,
		BrokerInterestMTD:     0,
		BrokerInterestYTD:     0,
		OtherFees:             0,
		OtherFeesYTD:          0,
		StartingCash:          0,
		EndingCash:            0,
		EndingSettledCash:     0,
		DepositWithdrawals:    0,
		Deposits:              0,
		DepositsYTD:           0,
		Withdrawals:           0,
		WithdrawalsYTD:        0,
		NetTradesSalesYTD:     0,
		NetTradesPurchasesYTD: 0,
	}
}

func assertFloat(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("got %.10f, want %.10f", got, want)
	}
}
