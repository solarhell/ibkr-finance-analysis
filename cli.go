package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/solarhell/ibkr-finance-analysis/analysis"
	"github.com/solarhell/ibkr-finance-analysis/flex"
)

type cliResponse struct {
	OK        bool      `json:"ok"`
	Command   string    `json:"command,omitempty"`
	AccountID string    `json:"account_id,omitempty"`
	AsOf      string    `json:"as_of,omitempty"`
	Data      any       `json:"data,omitempty"`
	Warnings  []string  `json:"warnings,omitempty"`
	Error     *cliError `json:"error,omitempty"`
}

type cliError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type cliContext struct {
	pretty bool
	stdout io.Writer
}

func runCLI(args []string, stdout, stderr io.Writer) int {
	_ = stderr
	ctx := cliContext{stdout: stdout}
	args, ctx.pretty = extractGlobalFlags(args)
	if len(args) == 0 {
		return ctx.writeError("", "", "", "USAGE", "missing command")
	}

	command := args[0]
	commandArgs := args[1:]
	var (
		data       any
		cfg        *Config
		statements []flex.FlexStatement
		warnings   []string
		err        error
	)

	switch command {
	case "help", "-h", "--help":
		err = requireNoArgs(command, commandArgs)
		if err == nil {
			data = cliHelp()
		}
	case "sync":
		err = requireNoArgs(command, commandArgs)
		if err == nil {
			cfg, err = LoadConfig()
			if err == nil {
				data, warnings, err = runSyncCommand(cfg)
			}
		}
	case "summary":
		err = requireNoArgs(command, commandArgs)
		if err == nil {
			cfg, statements, err = loadCLIData()
			if err == nil {
				data = analysis.AnalyzeSummary(statements, "", "")
			}
		}
	case "pnl":
		cfg, statements, err = loadCLIData()
		if err == nil {
			data, err = runPnLCommand(commandArgs, statements)
		}
	case "positions":
		err = requireNoArgs(command, commandArgs)
		if err == nil {
			cfg, statements, err = loadCLIData()
			if err == nil {
				data = analysis.AnalyzeSummary(statements, "", "").Positions
			}
		}
	case "trades":
		cfg, statements, err = loadCLIData()
		if err == nil {
			data, err = runTradesCommand(commandArgs, statements)
		}
	case "dividends":
		err = requireNoArgs(command, commandArgs)
		if err == nil {
			cfg, statements, err = loadCLIData()
			if err == nil {
				data = analysis.AnalyzeDividends(statements, "", "")
			}
		}
	case "tax-refunds", "tax":
		err = requireNoArgs(command, commandArgs)
		if err == nil {
			cfg, statements, err = loadCLIData()
			if err == nil {
				data = analysis.AnalyzeDividendTaxRefunds(statements, "", "")
			}
		}
	case "commissions":
		err = requireNoArgs(command, commandArgs)
		if err == nil {
			cfg, statements, err = loadCLIData()
			if err == nil {
				data = analysis.AnalyzeCommissions(statements, "", "")
			}
		}
	case "snapshot":
		err = requireNoArgs(command, commandArgs)
		if err == nil {
			cfg, err = LoadConfig()
			if err == nil {
				data, err = loadSnapshotManifest(cfg.DataDir)
			}
		}
	default:
		err = fmt.Errorf("unknown command %q", command)
	}

	accountID := accountIDFrom(cfg, statements)
	asOf := latestStatementDate(statements)
	if err != nil {
		return ctx.writeError(command, accountID, asOf, errorCode(err), err.Error())
	}
	return ctx.writeOK(command, accountID, asOf, data, warnings)
}

func extractGlobalFlags(args []string) ([]string, bool) {
	filtered := make([]string, 0, len(args))
	pretty := false
	for _, arg := range args {
		if arg == "--pretty" || arg == "-pretty" {
			pretty = true
			continue
		}
		filtered = append(filtered, arg)
	}
	return filtered, pretty
}

func requireNoArgs(command string, args []string) error {
	if len(args) == 0 {
		return nil
	}
	return fmt.Errorf("%s does not accept arguments: %s", command, strings.Join(args, " "))
}

func loadCLIData() (*Config, []flex.FlexStatement, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return nil, nil, err
	}
	statements, err := loadLatestData(cfg)
	return cfg, statements, err
}

func runSyncCommand(cfg *Config) (any, []string, error) {
	statements, logs, err := fetchAllHistory(cfg, flex.NewClient(cfg.Token), cfg.Queries)
	if err != nil {
		return nil, logs, err
	}
	return map[string]any{
		"statements": len(statements),
		"as_of":      latestStatementDate(statements),
		"logs":       logs,
	}, nil, nil
}

type periodResult struct {
	Period     string                            `json:"period"`
	From       string                            `json:"from,omitempty"`
	To         string                            `json:"to,omitempty"`
	Income     float64                           `json:"income"`
	PnL        *analysis.PnLReport               `json:"pnl"`
	Dividends  *analysis.DividendReport          `json:"dividends"`
	TaxRefunds *analysis.DividendTaxRefundReport `json:"tax_refunds"`
}

func runPnLCommand(args []string, statements []flex.FlexStatement) (*periodResult, error) {
	fs := flag.NewFlagSet("pnl", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	period := fs.String("period", "all", "month, 1m, 6m, ytd, 1y, all")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if fs.NArg() > 0 {
		return nil, fmt.Errorf("pnl does not accept positional arguments: %s", strings.Join(fs.Args(), " "))
	}
	from, to, label, err := resolvePeriod(*period, statements)
	if err != nil {
		return nil, err
	}
	pnl := analysis.AnalyzePnL(statements, from, to)
	dividends := analysis.AnalyzeDividends(statements, from, to)
	taxRefunds := analysis.AnalyzeDividendTaxRefunds(statements, from, to)
	return &periodResult{
		Period:     label,
		From:       from,
		To:         to,
		Income:     pnl.TotalPnL + dividends.TotalNet + taxRefunds.TotalRefund,
		PnL:        pnl,
		Dividends:  dividends,
		TaxRefunds: taxRefunds,
	}, nil
}

func runTradesCommand(args []string, statements []flex.FlexStatement) ([]flex.Trade, error) {
	fs := flag.NewFlagSet("trades", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	limit := fs.Int("limit", 50, "maximum number of trades to return")
	symbol := fs.String("symbol", "", "filter by symbol")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if fs.NArg() > 0 {
		return nil, fmt.Errorf("trades does not accept positional arguments: %s", strings.Join(fs.Args(), " "))
	}
	trades := collectTrades(statements)
	filtered := make([]flex.Trade, 0, len(trades))
	for _, trade := range trades {
		if *symbol != "" && !strings.EqualFold(trade.Symbol, *symbol) {
			continue
		}
		filtered = append(filtered, trade)
		if *limit > 0 && len(filtered) >= *limit {
			break
		}
	}
	return filtered, nil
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

func resolvePeriod(period string, statements []flex.FlexStatement) (string, string, string, error) {
	anchor, ok := latestStatementTime(statements)
	if !ok {
		return "", "", "", nil
	}
	to := anchor.Format("20060102")
	switch strings.ToLower(period) {
	case "month", "mtd":
		from := time.Date(anchor.Year(), anchor.Month(), 1, 0, 0, 0, 0, anchor.Location()).Format("20060102")
		return from, to, "month", nil
	case "1m":
		return anchor.AddDate(0, -1, 1).Format("20060102"), to, "1m", nil
	case "6m":
		return anchor.AddDate(0, -6, 1).Format("20060102"), to, "6m", nil
	case "ytd":
		from := time.Date(anchor.Year(), 1, 1, 0, 0, 0, 0, anchor.Location()).Format("20060102")
		return from, to, "ytd", nil
	case "1y":
		return anchor.AddDate(-1, 0, 1).Format("20060102"), to, "1y", nil
	case "all":
		return "", "", "all", nil
	default:
		return "", "", "", fmt.Errorf("unknown period %q", period)
	}
}

func latestStatementTime(statements []flex.FlexStatement) (time.Time, bool) {
	var latest time.Time
	for _, stmt := range statements {
		d := normalizeIBDate(stmt.ToDate)
		if d == "" {
			continue
		}
		t, err := time.Parse("20060102", d)
		if err != nil {
			continue
		}
		if latest.IsZero() || t.After(latest) {
			latest = t
		}
	}
	return latest, !latest.IsZero()
}

func latestStatementDate(statements []flex.FlexStatement) string {
	latest, ok := latestStatementTime(statements)
	if !ok {
		return ""
	}
	return latest.Format("20060102")
}

func normalizeIBDate(date string) string {
	if len(date) == 10 && date[4] == '-' && date[7] == '-' {
		return date[:4] + date[5:7] + date[8:10]
	}
	if len(date) == 8 {
		return date
	}
	return ""
}

func accountIDFrom(cfg *Config, statements []flex.FlexStatement) string {
	if cfg != nil && cfg.AccountID != "" {
		return cfg.AccountID
	}
	for _, stmt := range statements {
		if stmt.AccountID != "" {
			return stmt.AccountID
		}
	}
	return ""
}

func cliHelp() map[string]any {
	return map[string]any{
		"commands":     []string{"sync", "summary", "pnl", "positions", "trades", "dividends", "tax-refunds", "commissions", "snapshot"},
		"global_flags": []string{"--pretty"},
		"examples": []string{
			"ibkr --pretty sync",
			"ibkr summary",
			"ibkr pnl --period ytd",
			"ibkr trades --symbol SCHD --limit 20",
		},
	}
}

func (c cliContext) writeOK(command, accountID, asOf string, data any, warnings []string) int {
	c.write(cliResponse{
		OK:        true,
		Command:   command,
		AccountID: accountID,
		AsOf:      asOf,
		Data:      data,
		Warnings:  warnings,
	})
	return 0
}

func (c cliContext) writeError(command, accountID, asOf, code, message string) int {
	c.write(cliResponse{
		OK:        false,
		Command:   command,
		AccountID: accountID,
		AsOf:      asOf,
		Error:     &cliError{Code: code, Message: message},
	})
	return 1
}

func (c cliContext) write(resp cliResponse) {
	var opts []json.Options
	if c.pretty {
		opts = append(opts, jsontext.WithIndent("  "))
	}
	if data, err := json.Marshal(resp, opts...); err == nil {
		_, _ = c.stdout.Write(append(data, '\n'))
	}
}

func errorCode(err error) string {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "无可用数据"):
		return "NO_DATA"
	case strings.Contains(msg, "unknown command"),
		strings.Contains(msg, "unknown period"),
		strings.Contains(msg, "does not accept"),
		strings.Contains(msg, "flag"):
		return "USAGE"
	default:
		return "ERROR"
	}
}
