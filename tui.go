package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/solarhell/ibkr-finance-analysis/analysis"
	"github.com/solarhell/ibkr-finance-analysis/flex"
)

type tuiScreen int

const (
	screenDashboard tuiScreen = iota
	screenPerformance
	screenPositions
	screenTrades
	screenDividends
	screenTax
	screenCommissions
	screenSync
)

const tuiPageSize = 12

type tuiModel struct {
	cfg        *Config
	statements []flex.FlexStatement
	loadErr    error

	summary     *analysis.SummaryReport
	pnl         *analysis.PnLReport
	dividends   *analysis.DividendReport
	tax         *analysis.DividendTaxRefundReport
	commissions *analysis.CommissionReport

	trades []flex.Trade

	screen   tuiScreen
	cursor   int
	page     int
	message  string
	syncLogs []string
	syncing  bool

	width  int
	height int
}

type tuiLoadedMsg struct {
	cfg        *Config
	statements []flex.FlexStatement
	err        error
}

type tuiSyncedMsg struct {
	statements []flex.FlexStatement
	logs       []string
	err        error
}

var (
	tuiTitleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	tuiHelpStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	tuiMenuStyle     = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2)
	tuiPanelStyle    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2)
	tuiCursorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("120")).Bold(true)
	tuiDimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	tuiErrorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("203")).Bold(true)
	tuiPositiveStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("120"))
	tuiNegativeStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
)

func startTUI() error {
	_, err := tea.NewProgram(newTUIModel(), tea.WithAltScreen()).Run()
	return err
}

func newTUIModel() tuiModel {
	return tuiModel{
		screen:  screenDashboard,
		message: "正在加载最新快照...",
	}
}

func (m tuiModel) Init() tea.Cmd {
	return loadTUIDataCmd()
}

func (m tuiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tuiLoadedMsg:
		m.cfg = msg.cfg
		m.statements = msg.statements
		m.loadErr = msg.err
		m.recomputeReports()
		if msg.err != nil {
			m.message = "加载失败: " + msg.err.Error()
		} else {
			m.message = fmt.Sprintf("已加载 %d 个报表窗口", len(msg.statements))
		}
		return m, nil
	case tuiSyncedMsg:
		m.syncing = false
		m.statements = msg.statements
		m.syncLogs = msg.logs
		m.loadErr = msg.err
		m.recomputeReports()
		if msg.err != nil {
			m.message = "同步失败: " + msg.err.Error()
		} else {
			m.message = fmt.Sprintf("同步完成，已加载 %d 个报表窗口", len(msg.statements))
			m.cursor = 0
			m.page = 0
		}
		return m, nil
	case tea.KeyMsg:
		key := msg.String()
		switch key {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "1":
			m.switchScreen(screenDashboard)
		case "2":
			m.switchScreen(screenPerformance)
		case "3":
			m.switchScreen(screenPositions)
		case "4":
			m.switchScreen(screenTrades)
		case "5":
			m.switchScreen(screenDividends)
		case "6":
			m.switchScreen(screenTax)
		case "7":
			m.switchScreen(screenCommissions)
		case "r":
			if m.syncing {
				return m, nil
			}
			m.switchScreen(screenSync)
			m.syncing = true
			m.message = "正在同步全量数据..."
			return m, syncTUIDataCmd(m.cfg)
		case "up", "k":
			m.moveCursor(-1)
		case "down", "j":
			m.moveCursor(1)
		case "left", "h", "p", "pgup":
			m.movePage(-1)
		case "right", "l", "n", "pgdown":
			m.movePage(1)
		}
	}
	return m, nil
}

func (m *tuiModel) switchScreen(screen tuiScreen) {
	m.screen = screen
	m.cursor = 0
	m.page = 0
}

func (m *tuiModel) moveCursor(delta int) {
	count := m.currentListCount()
	if count == 0 {
		return
	}
	start := m.page * tuiPageSize
	end := min(start+tuiPageSize, count)
	next := m.cursor + delta
	if next < start {
		if m.page > 0 {
			m.page--
			m.cursor = min(m.page*tuiPageSize+tuiPageSize-1, count-1)
		}
		return
	}
	if next >= end {
		if end < count {
			m.page++
			m.cursor = m.page * tuiPageSize
		}
		return
	}
	m.cursor = next
}

func (m *tuiModel) movePage(delta int) {
	count := m.currentListCount()
	if count == 0 {
		return
	}
	maxPage := (count - 1) / tuiPageSize
	next := max(m.page+delta, 0)
	if next > maxPage {
		next = maxPage
	}
	m.page = next
	m.cursor = min(m.page*tuiPageSize, count-1)
}

func (m tuiModel) currentListCount() int {
	switch m.screen {
	case screenPerformance:
		return len(tuiPerformancePeriods(m.statements))
	case screenPositions:
		if m.summary == nil {
			return 0
		}
		return len(m.summary.Positions)
	case screenTrades:
		return len(m.trades)
	case screenDividends:
		if m.dividends == nil {
			return 0
		}
		return len(m.dividends.BySymbol)
	case screenTax:
		if m.tax == nil {
			return 0
		}
		return len(m.tax.Entries)
	case screenCommissions:
		if m.commissions == nil {
			return 0
		}
		return len(m.commissions.BySymbol)
	default:
		return 0
	}
}

func (m *tuiModel) recomputeReports() {
	if m.loadErr != nil || len(m.statements) == 0 {
		return
	}
	m.summary = analysis.AnalyzeSummary(m.statements, "", "")
	m.pnl = analysis.AnalyzePnL(m.statements, "", "")
	m.dividends = analysis.AnalyzeDividends(m.statements, "", "")
	m.tax = analysis.AnalyzeDividendTaxRefunds(m.statements, "", "")
	m.commissions = analysis.AnalyzeCommissions(m.statements, "", "")
	m.trades = collectTrades(m.statements)
}

func (m tuiModel) View() string {
	width := m.width
	if width <= 0 {
		width = 118
	}
	height := m.height
	if height <= 0 {
		height = 34
	}
	menuWidth := 26
	if width < 110 {
		menuWidth = 20
	}
	panelHeight := max(height-6, 18)
	hideMenu := width < 82
	bodyWidth := width - menuWidth - 6
	if hideMenu {
		bodyWidth = width - 4
	}
	bodyWidth = max(bodyWidth, 30)

	headerParts := []string{tuiTitleStyle.Render("IBKR Finance Analysis")}
	if accountID := m.accountID(); accountID != "" {
		headerParts = append(headerParts, tuiDimStyle.Render("账户 "+accountID))
	}
	headerParts = append(headerParts, tuiDimStyle.Render(m.message))
	header := tuiClip(strings.Join(headerParts, "  "), width)
	body := tuiPanelStyle.Width(bodyWidth).Height(panelHeight).Render(m.renderBody(bodyWidth-4, panelHeight-2))
	help := tuiHelpStyle.Render(tuiClip("1 总览  2 盈亏  3 持仓  4 交易  5 股息  6 退税  7 佣金  r 同步  ↑/↓ 选择  ←/→ 翻页  q 退出", width))
	mainView := body
	if !hideMenu {
		menu := m.renderNav(menuWidth, panelHeight)
		mainView = lipgloss.JoinHorizontal(lipgloss.Top, menu, "  ", body)
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		mainView,
		help,
	)
}

func (m tuiModel) renderNav(width, height int) string {
	items := []struct {
		screen tuiScreen
		title  string
	}{
		{screenDashboard, "1 账户总览"},
		{screenPerformance, "2 盈亏分析"},
		{screenPositions, "3 持仓"},
		{screenTrades, "4 交易明细"},
		{screenDividends, "5 股息"},
		{screenTax, "6 股息退税"},
		{screenCommissions, "7 佣金"},
		{screenSync, "r 同步"},
	}

	var b strings.Builder
	for _, item := range items {
		line := "  " + item.title
		if m.screen == item.screen {
			line = tuiCursorStyle.Render("› " + item.title)
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	b.WriteString("\n")
	if m.loadErr != nil {
		b.WriteString(tuiErrorStyle.Render("无可用数据"))
	} else if len(m.statements) > 0 {
		b.WriteString(tuiDimStyle.Render(fmt.Sprintf("%d 个窗口", len(m.statements))))
	}
	return tuiMenuStyle.Width(width).Height(height).Render(b.String())
}

func (m tuiModel) renderBody(width, height int) string {
	if m.loadErr != nil && m.screen != screenSync {
		return tuiErrorStyle.Render(m.loadErr.Error()) + "\n\n按 r 同步全量数据。"
	}
	if len(m.statements) == 0 && m.screen != screenSync {
		return "没有已加载的数据。\n\n按 r 同步全量数据。"
	}

	switch m.screen {
	case screenDashboard:
		return m.renderDashboard()
	case screenPerformance:
		return m.renderPerformance(width)
	case screenPositions:
		return m.renderPositions(width)
	case screenTrades:
		return m.renderTrades(width)
	case screenDividends:
		return m.renderDividends(width)
	case screenTax:
		return m.renderTax(width)
	case screenCommissions:
		return m.renderCommissions(width)
	case screenSync:
		if m.syncing {
			return "正在同步全量数据...\n\n这会从最近一个完整可用日开始，按 365 天窗口向前拉取。"
		}
		if len(m.syncLogs) > 0 {
			return m.message + "\n\n" + tuiWrapText(strings.Join(m.syncLogs, "\n"), width) + "\n\n按 r 重新同步，或按 1 回到账户总览。"
		}
		return m.message + "\n\n按 r 重新同步，或按 1 回到账户总览。"
	default:
		return ""
	}
}

func (m tuiModel) renderDashboard() string {
	s := m.summary
	if s == nil {
		return "暂无账户汇总。"
	}
	return strings.Join([]string{
		tuiTitleStyle.Render("账户总览"),
		"",
		tuiKVRows([]tuiKVRow{
			{"账户", m.accountID()},
		}),
		"",
		tuiKVRows([]tuiKVRow{
			{"账户总值", money(s.AccountValue)},
			{"持仓市值", money(s.TotalValue)},
			{"现金余额", money(s.CashBalance)},
		}),
		"",
		tuiKVRows([]tuiKVRow{
			{"未实现盈亏", pnlText(s.TotalUnrealPnL)},
			{"已实现盈亏", pnlText(s.TotalRealPnL)},
			{"净股息收入", pnlText(s.TotalDivNet)},
			{"股息退税", pnlText(s.TotalDivTaxRefund)},
			{"股息预扣税", pnlText(s.TotalWithholdingTax)},
			{"待收税款（Tax Receivables）", money(s.TotalTaxReceivables)},
			{"总佣金", pnlText(s.TotalCommission)},
		}),
		"",
		tuiKVRows([]tuiKVRow{
			{"总入金", money(s.TotalDeposits)},
			{"总出金", money(s.TotalWithdrawals)},
		}),
	}, "\n")
}

func (m tuiModel) renderPerformance(width int) string {
	if m.summary == nil {
		return "暂无盈亏数据。"
	}

	periods := tuiPerformancePeriods(m.statements)
	rows := make([]tuiRow, 0, len(periods))
	for _, period := range periods {
		pnl := analysis.AnalyzePnL(m.statements, period.from, period.to)
		dividends := analysis.AnalyzeDividends(m.statements, period.from, period.to)
		tax := analysis.AnalyzeDividendTaxRefunds(m.statements, period.from, period.to)
		commissions := analysis.AnalyzeCommissions(m.statements, period.from, period.to)
		realizedIncome := pnl.TotalPnL + dividends.TotalNet + tax.TotalRefund

		detailLines := []string{
			tuiTitleStyle.Render(period.name),
			tuiKVRows([]tuiKVRow{
				{"范围", period.rangeText},
				{"已入账收益", pnlText(realizedIncome)},
				{"已实现盈亏", pnlText(pnl.TotalPnL)},
				{"净股息收入", pnlText(dividends.TotalNet)},
				{"股息退税", pnlText(tax.TotalRefund)},
				{"交易佣金", pnlText(commissions.TotalComm)},
				{"平仓次数", fmt.Sprintf("%d", pnl.TotalTrades)},
				{"成交笔数", fmt.Sprintf("%d", commissions.TotalTrades)},
				{"胜率", fmt.Sprintf("%.1f%%", pnl.WinRate)},
			}),
		}
		if len(pnl.BySymbol) > 0 {
			detailLines = append(detailLines, "", tuiDimStyle.Render("按标的"))
			detailLines = append(detailLines, tuiPnLSymbolTable(pnl.BySymbol, width))
		}

		rows = append(rows, tuiRow{
			cells: []string{
				period.name,
				pnlText(realizedIncome),
				pnlText(pnl.TotalPnL),
				pnlText(dividends.TotalNet),
			},
			detail: strings.Join(detailLines, "\n"),
		})
	}

	return m.renderList("盈亏分析", []string{"周期", "入账", "已实现", "净股息"}, rows, width)
}

func (m tuiModel) renderPositions(width int) string {
	if m.summary == nil {
		return "暂无持仓数据。"
	}
	rows := make([]tuiRow, 0, len(m.summary.Positions))
	for _, p := range m.summary.Positions {
		rows = append(rows, tuiRow{
			cells: []string{p.Symbol, fmt.Sprintf("%.4g", p.Position), money(p.MarkPrice), money(p.PositionValue), money(p.UnrealizedPnL)},
			detail: strings.Join([]string{
				tuiTitleStyle.Render("持仓详情"),
				tuiKV("标的", p.Symbol),
				tuiKV("类别", p.Category),
				tuiKV("数量", fmt.Sprintf("%.4g", p.Position)),
				tuiKV("现价", money(p.MarkPrice)),
				tuiKV("成本价", money(p.CostBasis)),
				tuiKV("市值", money(p.PositionValue)),
				tuiKV("未实现P&L", pnlText(p.UnrealizedPnL)),
			}, "\n"),
		})
	}
	return m.renderList("持仓", []string{"标的", "数量", "现价", "市值", "未实现"}, rows, width)
}

func (m tuiModel) renderTrades(width int) string {
	rows := make([]tuiRow, 0, len(m.trades))
	for _, t := range m.trades {
		rows = append(rows, tuiRow{
			cells: []string{tuiFormatDate(tuiNormalizeDate(t.TradeDate)), t.Symbol, t.BuySell, fmt.Sprintf("%.4g", t.Quantity), money(t.TradePrice), pnlText(t.RealizedPnL)},
			detail: strings.Join([]string{
				tuiTitleStyle.Render("交易详情"),
				tuiKV("日期", tuiFormatDate(tuiNormalizeDate(t.TradeDate))),
				tuiKV("时间", t.DateTime),
				tuiKV("标的", t.Symbol),
				tuiKV("描述", t.Description),
				tuiKV("方向", t.BuySell),
				tuiKV("数量", fmt.Sprintf("%.4g", t.Quantity)),
				tuiKV("成交价", money(t.TradePrice)),
				tuiKV("净现金", pnlText(t.NetCash)),
				tuiKV("佣金", pnlText(t.Commission)),
				tuiKV("已实现P&L", pnlText(t.RealizedPnL)),
				tuiKV("交易ID", t.TransactionID),
			}, "\n"),
		})
	}
	return m.renderList("交易明细", []string{"日期", "标的", "方向", "数量", "价格", "P&L"}, rows, width)
}

func (m tuiModel) renderDividends(width int) string {
	if m.dividends == nil {
		return "暂无股息数据。"
	}
	rows := make([]tuiRow, 0, len(m.dividends.BySymbol))
	for _, d := range m.dividends.BySymbol {
		rows = append(rows, tuiRow{
			cells: []string{d.Symbol, money(d.Gross), pnlText(d.Withholding), money(d.Net), fmt.Sprintf("%d", d.Transactions)},
			detail: strings.Join([]string{
				tuiTitleStyle.Render("股息详情"),
				tuiKV("标的", d.Symbol),
				tuiKV("税前股息", money(d.Gross)),
				tuiKV("预扣税", pnlText(d.Withholding)),
				tuiKV("净收入", money(d.Net)),
				tuiKV("派息次数", fmt.Sprintf("%d", d.Transactions)),
			}, "\n"),
		})
	}
	header := fmt.Sprintf("总股息 %s  预扣税 %s  净收入 %s\n\n", money(m.dividends.TotalGross), pnlText(m.dividends.TotalWithhold), money(m.dividends.TotalNet))
	return header + m.renderList("股息", []string{"标的", "税前", "预扣税", "净收入", "次数"}, rows, width)
}

func (m tuiModel) renderTax(width int) string {
	if m.tax == nil {
		return "暂无股息退税数据。"
	}
	if len(m.tax.Entries) == 0 {
		return strings.Join([]string{
			tuiTitleStyle.Render("股息退税"),
			"",
			tuiKVRows([]tuiKVRow{
				{"退税/返还合计", money(m.tax.TotalRefund)},
				{"股息预扣税合计", pnlText(m.tax.TotalWithholdingTax)},
				{"待收税款（Tax Receivables）", money(m.tax.TotalTaxReceivables)},
				{"Transaction Tax", money(m.tax.TotalTransactionTax)},
				{"Sales Tax", money(m.tax.TotalSalesTax)},
			}),
			"",
			"未发现已入账的股息退税/税款返还记录。",
		}, "\n")
	}
	rows := make([]tuiRow, 0, len(m.tax.Entries))
	for _, e := range m.tax.Entries {
		rows = append(rows, tuiRow{
			cells: []string{tuiFormatDate(e.Date), e.Symbol, e.Code, pnlText(e.Amount), e.Source},
			detail: strings.Join([]string{
				tuiTitleStyle.Render("退税详情"),
				tuiKV("日期", tuiFormatDate(e.Date)),
				tuiKV("标的", e.Symbol),
				tuiKV("来源", e.Source),
				tuiKV("代码", e.Code),
				tuiKV("金额", pnlText(e.Amount)+" "+e.Currency),
				tuiKV("描述", e.Description),
				tuiKV("交易ID", e.TransactionID),
			}, "\n"),
		})
	}
	return m.renderList("股息退税", []string{"日期", "标的", "代码", "金额", "来源"}, rows, width)
}

func (m tuiModel) renderCommissions(width int) string {
	if m.commissions == nil {
		return "暂无佣金数据。"
	}
	rows := make([]tuiRow, 0, len(m.commissions.BySymbol))
	for _, c := range m.commissions.BySymbol {
		rows = append(rows, tuiRow{
			cells: []string{c.Symbol, c.Category, pnlText(c.Commission), fmt.Sprintf("%d", c.Trades)},
			detail: strings.Join([]string{
				tuiTitleStyle.Render("佣金详情"),
				tuiKV("标的", c.Symbol),
				tuiKV("类别", c.Category),
				tuiKV("佣金", pnlText(c.Commission)),
				tuiKV("交易数", fmt.Sprintf("%d", c.Trades)),
			}, "\n"),
		})
	}
	header := fmt.Sprintf("总佣金 %s  总交易数 %d\n\n", pnlText(m.commissions.TotalComm), m.commissions.TotalTrades)
	return header + m.renderList("佣金", []string{"标的", "类别", "佣金", "交易数"}, rows, width)
}

type tuiRow struct {
	cells  []string
	detail string
}

type tuiPerformancePeriod struct {
	name      string
	from      string
	to        string
	rangeText string
}

func (m tuiModel) renderList(title string, headers []string, rows []tuiRow, width int) string {
	if len(rows) == 0 {
		return title + "\n\n暂无数据。"
	}
	start := m.page * tuiPageSize
	if start >= len(rows) {
		start = 0
	}
	end := min(start+tuiPageSize, len(rows))
	tableRows := make([][]string, 0, end-start)
	for i := start; i < end; i++ {
		prefix := " "
		if i == m.cursor {
			prefix = "›"
		}
		cells := append([]string{prefix}, rows[i].cells...)
		tableRows = append(tableRows, cells)
	}

	pageInfo := fmt.Sprintf("%s  第 %d/%d 页  共 %d 条", tuiTitleStyle.Render(title), m.page+1, (len(rows)-1)/tuiPageSize+1, len(rows))
	table := renderTUITable(append([]string{""}, headers...), tableRows, width)
	detail := rows[min(m.cursor, len(rows)-1)].detail
	return pageInfo + "\n\n" + table + "\n" + tuiDimStyle.Render(strings.Repeat("─", min(width, 72))) + "\n" + detail
}

func renderTUITable(headers []string, rows [][]string, maxWidth int) string {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = lipgloss.Width(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) && lipgloss.Width(cell) > widths[i] {
				widths[i] = lipgloss.Width(cell)
			}
		}
	}
	shrinkTableWidths(widths, maxWidth)

	var b strings.Builder
	writeRow := func(cells []string) {
		b.WriteString("|")
		for i, w := range widths {
			cell := ""
			if i < len(cells) {
				cell = cells[i]
			}
			b.WriteString(" ")
			b.WriteString(tuiPadRight(tuiClip(cell, w), w))
			b.WriteString(" |")
		}
		b.WriteString("\n")
	}
	writeRow(headers)
	b.WriteString("|")
	for _, w := range widths {
		b.WriteString(" ")
		b.WriteString(strings.Repeat("-", w))
		b.WriteString(" |")
	}
	b.WriteString("\n")
	for _, row := range rows {
		writeRow(row)
	}
	return b.String()
}

func shrinkTableWidths(widths []int, maxWidth int) {
	if maxWidth <= 0 {
		return
	}
	for tableWidth(widths) > maxWidth {
		shrinkIndex := -1
		for i, w := range widths {
			minWidth := 4
			if i == 0 {
				minWidth = 1
			}
			if w <= minWidth {
				continue
			}
			if shrinkIndex == -1 || w > widths[shrinkIndex] {
				shrinkIndex = i
			}
		}
		if shrinkIndex == -1 {
			return
		}
		widths[shrinkIndex]--
	}
}

func tableWidth(widths []int) int {
	total := 1
	for _, w := range widths {
		total += w + 3
	}
	return total
}

func loadTUIDataCmd() tea.Cmd {
	return func() tea.Msg {
		cfg, err := LoadConfig()
		if err != nil {
			return tuiLoadedMsg{err: err}
		}
		statements, err := loadLatestData(cfg)
		return tuiLoadedMsg{cfg: cfg, statements: statements, err: err}
	}
}

func syncTUIDataCmd(cfg *Config) tea.Cmd {
	return func() tea.Msg {
		if cfg == nil {
			var err error
			cfg, err = LoadConfig()
			if err != nil {
				return tuiSyncedMsg{err: err}
			}
		}
		statements, logs, err := fetchAllHistory(cfg, flex.NewClient(cfg.Token), cfg.Queries)
		return tuiSyncedMsg{statements: statements, logs: logs, err: err}
	}
}

func tuiPerformancePeriods(statements []flex.FlexStatement) []tuiPerformancePeriod {
	anchor, ok := tuiLatestStatementDate(statements)
	if !ok {
		return nil
	}
	to := tuiDateString(anchor)
	periods := []struct {
		name string
		from time.Time
	}{
		{"本月", time.Date(anchor.Year(), anchor.Month(), 1, 0, 0, 0, 0, anchor.Location())},
		{"近1月", anchor.AddDate(0, -1, 1)},
		{"近6月", anchor.AddDate(0, -6, 1)},
		{"本年", time.Date(anchor.Year(), 1, 1, 0, 0, 0, 0, anchor.Location())},
		{"近1年", anchor.AddDate(-1, 0, 1)},
	}

	result := make([]tuiPerformancePeriod, 0, len(periods)+1)
	for _, p := range periods {
		from := tuiDateString(p.from)
		result = append(result, tuiPerformancePeriod{
			name:      p.name,
			from:      from,
			to:        to,
			rangeText: tuiFormatDate(from) + " 至 " + tuiFormatDate(to),
		})
	}

	fromText := "全部"
	if earliest, ok := tuiEarliestStatementDate(statements); ok {
		fromText = tuiFormatDate(tuiDateString(earliest)) + " 至 " + tuiFormatDate(to)
	}
	result = append(result, tuiPerformancePeriod{
		name:      "全部",
		rangeText: fromText,
	})
	return result
}

func tuiPnLSymbolTable(symbols []analysis.SymbolPnL, width int) string {
	limit := min(len(symbols), 8)
	rows := make([][]string, 0, limit)
	for i := range limit {
		s := symbols[i]
		winRate := 0.0
		if s.Trades > 0 {
			winRate = float64(s.Wins) / float64(s.Trades) * 100
		}
		rows = append(rows, []string{
			s.Symbol,
			pnlText(s.RealizedPnL),
			fmt.Sprintf("%d", s.Trades),
			fmt.Sprintf("%.0f%%", winRate),
			pnlText(s.Commission),
		})
	}
	return renderTUITable([]string{"标的", "已实现", "平仓", "胜率", "佣金"}, rows, width)
}

func collectTrades(statements []flex.FlexStatement) []flex.Trade {
	var trades []flex.Trade
	for _, stmt := range statements {
		trades = append(trades, stmt.Trades...)
	}
	sort.Slice(trades, func(i, j int) bool {
		return trades[i].DateTime > trades[j].DateTime
	})
	return trades
}

func (m tuiModel) accountID() string {
	if m.cfg != nil && m.cfg.AccountID != "" {
		return m.cfg.AccountID
	}
	for _, stmt := range m.statements {
		if stmt.AccountID != "" {
			return stmt.AccountID
		}
	}
	return ""
}

func tuiLatestStatementDate(statements []flex.FlexStatement) (time.Time, bool) {
	var latest time.Time
	for _, stmt := range statements {
		t, ok := tuiParseDate(stmt.ToDate)
		if !ok {
			continue
		}
		if latest.IsZero() || t.After(latest) {
			latest = t
		}
	}
	return latest, !latest.IsZero()
}

func tuiEarliestStatementDate(statements []flex.FlexStatement) (time.Time, bool) {
	var earliest time.Time
	for _, stmt := range statements {
		t, ok := tuiParseDate(stmt.FromDate)
		if !ok {
			continue
		}
		if earliest.IsZero() || t.Before(earliest) {
			earliest = t
		}
	}
	return earliest, !earliest.IsZero()
}

func tuiParseDate(s string) (time.Time, bool) {
	d := tuiNormalizeDate(s)
	if len(d) != 8 {
		return time.Time{}, false
	}
	t, err := time.Parse("20060102", d)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

func tuiDateString(t time.Time) string {
	return t.Format("20060102")
}

type tuiKVRow struct {
	label string
	value string
}

func tuiKV(label, value string) string {
	return tuiKVLine(label, value, 18)
}

func tuiKVRows(rows []tuiKVRow) string {
	labelWidth := 0
	for _, row := range rows {
		if w := lipgloss.Width(row.label + ":"); w > labelWidth {
			labelWidth = w
		}
	}

	lines := make([]string, 0, len(rows))
	for _, row := range rows {
		lines = append(lines, tuiKVLine(row.label, row.value, labelWidth))
	}
	return strings.Join(lines, "\n")
}

func tuiKVLine(label, value string, labelWidth int) string {
	labelText := label + ":"
	return tuiPadRight(labelText, labelWidth) + "  " + value
}

func money(v float64) string {
	return fmt.Sprintf("%.2f", v)
}

func pnlText(v float64) string {
	text := fmt.Sprintf("%.2f", v)
	if v > 0 {
		return tuiPositiveStyle.Render("+" + text)
	}
	if v < 0 {
		return tuiNegativeStyle.Render(text)
	}
	return text
}

func tuiNormalizeDate(date string) string {
	if len(date) == 10 && date[4] == '-' && date[7] == '-' {
		return date[:4] + date[5:7] + date[8:10]
	}
	return date
}

func tuiFormatDate(date string) string {
	d := tuiNormalizeDate(date)
	if len(d) == 8 {
		return d[:4] + "-" + d[4:6] + "-" + d[6:]
	}
	return date
}

func tuiPadRight(s string, target int) string {
	padding := target - lipgloss.Width(s)
	if padding <= 0 {
		return s
	}
	return s + strings.Repeat(" ", padding)
}

func tuiClip(s string, width int) string {
	if width <= 0 || lipgloss.Width(s) <= width {
		return s
	}
	if strings.Contains(s, "\x1b") {
		return lipgloss.NewStyle().MaxWidth(width).Render(s)
	}
	if width <= 1 {
		return "…"
	}
	var b strings.Builder
	used := 0
	for _, r := range s {
		w := lipgloss.Width(string(r))
		if used+w > width-1 {
			break
		}
		b.WriteRune(r)
		used += w
	}
	b.WriteString("…")
	return b.String()
}

func tuiWrapText(s string, width int) string {
	if width <= 0 {
		return s
	}
	var wrapped []string
	for line := range strings.SplitSeq(s, "\n") {
		current := ""
		for _, r := range line {
			next := current + string(r)
			if current != "" && lipgloss.Width(next) > width {
				wrapped = append(wrapped, current)
				current = string(r)
				continue
			}
			current = next
		}
		wrapped = append(wrapped, current)
	}
	return strings.Join(wrapped, "\n")
}
