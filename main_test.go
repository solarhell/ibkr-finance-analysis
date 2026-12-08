package main

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/solarhell/ibkr-finance-analysis/flex"
)

func TestBuildHistoryWindowsUsesComplete365DayWindowsEndingYesterday(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 5, 26, 12, 0, 0, 0, time.UTC)

	windows := buildHistoryWindows(now, 3)

	want := []historyWindow{
		{From: "20250526", To: "20260525"},
		{From: "20240526", To: "20250525"},
		{From: "20230527", To: "20240525"},
	}
	if len(windows) != len(want) {
		t.Fatalf("len(windows) = %d, want %d", len(windows), len(want))
	}
	for i := range want {
		if windows[i] != want[i] {
			t.Fatalf("windows[%d] = %#v, want %#v", i, windows[i], want[i])
		}
		assertInclusiveDays(t, windows[i], maxWindowDays)
	}
}

func TestFetchQueryHistoryStopsOnStatementUnavailable(t *testing.T) {
	t.Parallel()

	stmt := newStatement()
	stmt.AccountID = "U123"
	stmt.Trades = []flex.Trade{newTrade("SCHD", "", "", 0, 0)}
	client := &fakeRangeFetcher{
		responses: []fakeRangeResponse{
			{
				resp: &flex.FlexQueryResponse{
					XMLName:        xml.Name{Space: "", Local: ""},
					QueryName:      "",
					Type:           "",
					FlexStatements: []flex.FlexStatement{stmt},
				},
				rawXML: []byte("<FlexQueryResponse/>"),
				err:    nil,
			},
			{resp: nil, rawXML: nil, err: &flex.APIError{Code: 1003, Message: "Statement is not available"}},
		},
		calls: nil,
	}
	dataDir := t.TempDir()

	files, statements, logs, err := fetchQueryHistory(dataDir, client, "trades", "query-id", "run-id")
	if err != nil {
		t.Fatalf("fetchQueryHistory returned error: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("len(files) = %d, want 1", len(files))
	}
	if len(statements) != 1 {
		t.Fatalf("len(statements) = %d, want 1", len(statements))
	}
	if len(client.calls) != 2 {
		t.Fatalf("len(calls) = %d, want 2", len(client.calls))
	}
	if client.calls[0].from == "" || client.calls[0].to == "" {
		t.Fatalf("first call should include date range: %#v", client.calls[0])
	}
	if _, statErr := os.Stat(filepath.Join(dataDir, files[0].Filename)); statErr != nil {
		t.Fatalf("saved XML file missing: %v", statErr)
	}
	if len(logs) == 0 || logs[len(logs)-1] == "" {
		t.Fatalf("logs should include stop message: %#v", logs)
	}
}

type fakeRangeFetcher struct {
	responses []fakeRangeResponse
	calls     []fakeRangeCall
}

type fakeRangeResponse struct {
	resp   *flex.FlexQueryResponse
	rawXML []byte
	err    error
}

type fakeRangeCall struct {
	queryID string
	from    string
	to      string
}

func (f *fakeRangeFetcher) FetchQueryRange(queryID, from, to string) (*flex.FlexQueryResponse, []byte, error) {
	f.calls = append(f.calls, fakeRangeCall{queryID: queryID, from: from, to: to})
	if len(f.responses) == 0 {
		return nil, nil, &flex.APIError{Code: 1003, Message: "Statement is not available"}
	}
	next := f.responses[0]
	f.responses = f.responses[1:]
	return next.resp, next.rawXML, next.err
}

func assertInclusiveDays(t *testing.T, window historyWindow, want int) {
	t.Helper()
	from, err := time.Parse("20060102", window.From)
	if err != nil {
		t.Fatal(err)
	}
	to, err := time.Parse("20060102", window.To)
	if err != nil {
		t.Fatal(err)
	}
	got := int(to.Sub(from).Hours()/24) + 1
	if got != want {
		t.Fatalf("%s-%s spans %d days, want %d", window.From, window.To, got, want)
	}
}
