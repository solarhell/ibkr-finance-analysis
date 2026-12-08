package flex

import "encoding/xml"

// SendRequestResponse 是 SendRequest 的响应。
type SendRequestResponse struct {
	XMLName       xml.Name `xml:"FlexStatementResponse"`
	Status        string   `xml:"Status"`
	ReferenceCode string   `xml:"ReferenceCode"`
	URL           string   `xml:"Url"`
	ErrorCode     int      `xml:"ErrorCode"`
	ErrorMessage  string   `xml:"ErrorMessage"`
}

// FlexQueryResponse 是 GetStatement 的响应（完整的 Flex Query 数据）。
//
//nolint:revive // 类型名与 IBKR Flex XML 根元素同名，且已被 main 包等调用方使用，改名会破坏对外 API
type FlexQueryResponse struct {
	XMLName        xml.Name        `xml:"FlexQueryResponse"`
	QueryName      string          `xml:"queryName,attr"`
	Type           string          `xml:"type,attr"`
	FlexStatements []FlexStatement `xml:"FlexStatements>FlexStatement"`
}

// FlexStatement 是单个账户在一个报表区间内的 Flex 数据。
//
//nolint:revive // 类型名与 IBKR Flex XML 元素同名，且已被 analysis 包等调用方使用，改名会破坏对外 API
type FlexStatement struct {
	AccountID     string `xml:"accountId,attr"`
	FromDate      string `xml:"fromDate,attr"`
	ToDate        string `xml:"toDate,attr"`
	WhenGenerated string `xml:"whenGenerated,attr"`

	Trades           []Trade                `xml:"Trades>Trade"`
	OpenPositions    []OpenPosition         `xml:"OpenPositions>OpenPosition"`
	CashTransactions []CashTransaction      `xml:"CashTransactions>CashTransaction"`
	CashReport       []CashReportCurrency   `xml:"CashReport>CashReportCurrency"`
	CorporateActions []CorporateAction      `xml:"CorporateActions>CorporateAction"`
	Transfers        []Transfer             `xml:"Transfers>Transfer"`
	StatementOfFunds []StatementOfFundsLine `xml:"StmtFunds>StatementOfFundsLine"`
}

type Trade struct {
	Symbol          string  `xml:"symbol,attr" json:"symbol"`
	Description     string  `xml:"description,attr" json:"description"`
	AssetCategory   string  `xml:"assetCategory,attr" json:"asset_category"`
	Currency        string  `xml:"currency,attr" json:"currency"`
	TradeDate       string  `xml:"tradeDate,attr" json:"trade_date"`
	DateTime        string  `xml:"dateTime,attr" json:"date_time"`
	Quantity        float64 `xml:"quantity,attr" json:"quantity"`
	TradePrice      float64 `xml:"tradePrice,attr" json:"trade_price"`
	Proceeds        float64 `xml:"proceeds,attr" json:"proceeds"`
	Cost            float64 `xml:"cost,attr" json:"cost"`
	RealizedPnL     float64 `xml:"fifoPnlRealized,attr" json:"realized_pnl"`
	Commission      float64 `xml:"ibCommission,attr" json:"commission"`
	CommissionCurr  string  `xml:"ibCommissionCurrency,attr" json:"commission_currency"`
	BuySell         string  `xml:"buySell,attr" json:"buy_sell"`
	OpenCloseInd    string  `xml:"openCloseIndicator,attr" json:"open_close_indicator"`
	TransactionType string  `xml:"transactionType,attr" json:"transaction_type"`
	NetCash         float64 `xml:"netCash,attr" json:"net_cash"`
	FxRateToBase    float64 `xml:"fxRateToBase,attr" json:"fx_rate_to_base"`
	TransactionID   string  `xml:"transactionID,attr" json:"transaction_id"`
	OrderID         string  `xml:"ibOrderID,attr" json:"order_id"`
}

type OpenPosition struct {
	Symbol            string  `xml:"symbol,attr"`
	Description       string  `xml:"description,attr"`
	AssetCategory     string  `xml:"assetCategory,attr"`
	Currency          string  `xml:"currency,attr"`
	Position          float64 `xml:"position,attr"`
	MarkPrice         float64 `xml:"markPrice,attr"`
	CostBasis         float64 `xml:"costBasisPrice,attr"`
	CostBasisMoney    float64 `xml:"costBasisMoney,attr"`
	PositionValue     float64 `xml:"positionValue,attr"`
	FifoPnlUnrealized float64 `xml:"fifoPnlUnrealized,attr"`
	FxRateToBase      float64 `xml:"fxRateToBase,attr"`
	ReportDate        string  `xml:"reportDate,attr"`
}

type CashTransaction struct {
	AccountID     string  `xml:"accountId,attr"`
	Symbol        string  `xml:"symbol,attr"`
	Description   string  `xml:"description,attr"`
	Currency      string  `xml:"currency,attr"`
	Amount        float64 `xml:"amount,attr"`
	Type          string  `xml:"type,attr"`
	DateTime      string  `xml:"dateTime,attr"`
	TradeDate     string  `xml:"settleDate,attr"`
	FxRateToBase  float64 `xml:"fxRateToBase,attr"`
	TransactionID string  `xml:"transactionID,attr"`
	ActionID      string  `xml:"actionID,attr"`
	ReportDate    string  `xml:"reportDate,attr"`
	Code          string  `xml:"code,attr"`
	LevelOfDetail string  `xml:"levelOfDetail,attr"`
}

type StatementOfFundsLine struct {
	AccountID           string  `xml:"accountId,attr"`
	Currency            string  `xml:"currency,attr"`
	Symbol              string  `xml:"symbol,attr"`
	Description         string  `xml:"description,attr"`
	ReportDate          string  `xml:"reportDate,attr"`
	Date                string  `xml:"date,attr"`
	SettleDate          string  `xml:"settleDate,attr"`
	ActivityCode        string  `xml:"activityCode,attr"`
	ActivityDescription string  `xml:"activityDescription,attr"`
	Debit               float64 `xml:"debit,attr"`
	Credit              float64 `xml:"credit,attr"`
	Amount              float64 `xml:"amount,attr"`
	Balance             float64 `xml:"balance,attr"`
	TransactionID       string  `xml:"transactionID,attr"`
	ActionID            string  `xml:"actionID,attr"`
	LevelOfDetail       string  `xml:"levelOfDetail,attr"`
}

type CorporateAction struct {
	Symbol        string  `xml:"symbol,attr"`
	Description   string  `xml:"description,attr"`
	DateTime      string  `xml:"dateTime,attr"`
	Type          string  `xml:"type,attr"`
	Quantity      float64 `xml:"quantity,attr"`
	Amount        float64 `xml:"amount,attr"`
	Currency      string  `xml:"currency,attr"`
	TransactionID string  `xml:"transactionID,attr"`
}

// Transfer 转账记录（入金/出金）
type Transfer struct {
	AccountID     string  `xml:"accountId,attr"`
	Currency      string  `xml:"currency,attr"`
	FxRateToBase  float64 `xml:"fxRateToBase,attr"`
	Description   string  `xml:"description,attr"`
	Type          string  `xml:"type,attr"`
	Direction     string  `xml:"direction,attr"`
	Amount        float64 `xml:"amount,attr"`
	DateTime      string  `xml:"dateTime,attr"`
	TransactionID string  `xml:"transactionID,attr"`
}

// CashReportCurrency 是 CashReport 中的货币明细行（区别于 CashTransaction）。
type CashReportCurrency struct {
	AccountID             string  `xml:"accountId,attr"`
	Currency              string  `xml:"currency,attr"`
	LevelOfDetail         string  `xml:"levelOfDetail,attr"`
	FromDate              string  `xml:"fromDate,attr"`
	ToDate                string  `xml:"toDate,attr"`
	Commissions           float64 `xml:"commissions,attr"`
	CommissionsMTD        float64 `xml:"commissionsMTD,attr"`
	CommissionsYTD        float64 `xml:"commissionsYTD,attr"`
	Dividends             float64 `xml:"dividends,attr"`
	DividendsMTD          float64 `xml:"dividendsMTD,attr"`
	DividendsYTD          float64 `xml:"dividendsYTD,attr"`
	TransactionTax        float64 `xml:"transactionTax,attr"`
	TaxReceivables        float64 `xml:"taxReceivables,attr"`
	SalesTax              float64 `xml:"salesTax,attr"`
	WithholdingTax        float64 `xml:"withholdingTax,attr"`
	WithholdingMTD        float64 `xml:"withholdingTaxMTD,attr"` // 注意：xml 中没有 MTD 后缀
	WithholdingYTD        float64 `xml:"withholdingTaxYTD,attr"` // 也没有 YTD 后缀
	BrokerInterest        float64 `xml:"brokerInterest,attr"`
	BrokerInterestMTD     float64 `xml:"brokerInterestMTD,attr"`
	BrokerInterestYTD     float64 `xml:"brokerInterestYTD,attr"`
	OtherFees             float64 `xml:"otherFees,attr"`
	OtherFeesYTD          float64 `xml:"otherFeesYTD,attr"`
	StartingCash          float64 `xml:"startingCash,attr"`
	EndingCash            float64 `xml:"endingCash,attr"`
	EndingSettledCash     float64 `xml:"endingSettledCash,attr"`
	DepositWithdrawals    float64 `xml:"depositWithdrawals,attr"`
	Deposits              float64 `xml:"deposits,attr"`
	DepositsYTD           float64 `xml:"depositsYTD,attr"`
	Withdrawals           float64 `xml:"withdrawals,attr"`
	WithdrawalsYTD        float64 `xml:"withdrawalsYTD,attr"`
	NetTradesSalesYTD     float64 `xml:"netTradesSalesYTD,attr"`
	NetTradesPurchasesYTD float64 `xml:"netTradesPurchasesYTD,attr"`
}
