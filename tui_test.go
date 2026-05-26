package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/solarhell/ibkr-finance-analysis/analysis"
	"github.com/solarhell/ibkr-finance-analysis/flex"
)

func TestRenderTUITableFitsMaxWidth(t *testing.T) {
	table := renderTUITable(
		[]string{"", "日期", "描述", "金额"},
		[][]string{{"›", "2026-05-25", "这是一条非常非常长的现金流水描述", "+123.45"}},
		36,
	)

	for _, line := range strings.Split(strings.TrimRight(table, "\n"), "\n") {
		if width := lipgloss.Width(line); width > 36 {
			t.Fatalf("line width = %d, want <= 36: %q", width, line)
		}
	}
	if !strings.Contains(table, "…") {
		t.Fatalf("table should clip long cells with ellipsis: %q", table)
	}
}

func TestTUIClipHandlesWideRunes(t *testing.T) {
	got := tuiClip("待收税款（Tax Receivables）", 12)
	if width := lipgloss.Width(got); width > 12 {
		t.Fatalf("width = %d, want <= 12: %q", width, got)
	}
	if !strings.HasSuffix(got, "…") {
		t.Fatalf("got %q, want ellipsis suffix", got)
	}
}

func TestTUIViewFitsNarrowWidthWithoutMenu(t *testing.T) {
	summary := minimalSummary()
	model := tuiModel{
		cfg:        &Config{AccountID: "U1234567"},
		statements: []flex.FlexStatement{{AccountID: "U1234567"}},
		summary:    &summary,
		message:    "已加载 1 个报表窗口",
		width:      70,
		height:     24,
	}

	view := model.View()
	for _, line := range strings.Split(view, "\n") {
		if width := lipgloss.Width(line); width > 70 {
			t.Fatalf("line width = %d, want <= 70: %q", width, line)
		}
	}
	if strings.Contains(view, "2 盈亏分析") {
		t.Fatalf("narrow view should hide side navigation: %q", view)
	}
}

func minimalSummary() analysis.SummaryReport {
	return analysis.SummaryReport{
		AccountValue:   100,
		TotalValue:     80,
		CashBalance:    20,
		TotalUnrealPnL: 5,
	}
}
