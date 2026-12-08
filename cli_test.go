package main

import (
	"bytes"
	"encoding/json/v2"
	"testing"

	"github.com/solarhell/ibkr-finance-analysis/flex"
)

func TestRunCLIHelpReturnsJSON(t *testing.T) {
	t.Parallel()

	var stdout, stderr bytes.Buffer

	code := runCLI([]string{"--pretty", "help"}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("code = %d, want 0; stderr=%q stdout=%q", code, stderr.String(), stdout.String())
	}
	var resp cliResponse
	if err := json.Unmarshal(stdout.Bytes(), &resp); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, stdout.String())
	}
	if !resp.OK || resp.Command != "help" {
		t.Fatalf("response = %#v, want ok help", resp)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestRunCLIMissingCommandReturnsUsageJSON(t *testing.T) {
	t.Parallel()

	var stdout, stderr bytes.Buffer

	code := runCLI(nil, &stdout, &stderr)

	if code == 0 {
		t.Fatal("code = 0, want non-zero")
	}
	var resp cliResponse
	if err := json.Unmarshal(stdout.Bytes(), &resp); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, stdout.String())
	}
	if resp.OK || resp.Error == nil || resp.Error.Code != "USAGE" {
		t.Fatalf("response = %#v, want usage error", resp)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestRunCLIRejectsUnexpectedArgs(t *testing.T) {
	t.Parallel()

	var stdout, stderr bytes.Buffer

	code := runCLI([]string{"summary", "--wat"}, &stdout, &stderr)

	if code == 0 {
		t.Fatal("code = 0, want non-zero")
	}
	var resp cliResponse
	if err := json.Unmarshal(stdout.Bytes(), &resp); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, stdout.String())
	}
	if resp.OK || resp.Error == nil || resp.Error.Code != "USAGE" {
		t.Fatalf("response = %#v, want usage error", resp)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestRunCLIAcceptsPrettyAfterCommand(t *testing.T) {
	t.Parallel()

	var stdout, stderr bytes.Buffer

	code := runCLI([]string{"help", "--pretty"}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if !bytes.Contains(stdout.Bytes(), []byte("\n  \"ok\": true")) {
		t.Fatalf("stdout is not pretty JSON: %q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestRunPnLCommandPeriodYTD(t *testing.T) {
	t.Parallel()

	stmt := newStatement()
	stmt.ToDate = "2026-05-25"
	stmt.Trades = []flex.Trade{
		newTrade("ABC", "2026-01-10", "2026-01-10;09:30:00", 1, -10),
		newTrade("ABC", "2026-02-10", "2026-02-10;09:30:00", -1, 12),
	}
	statements := []flex.FlexStatement{stmt}

	result, err := runPnLCommand([]string{"--period", "ytd"}, statements)
	if err != nil {
		t.Fatal(err)
	}
	if result.Period != "ytd" || result.From != "20260101" || result.To != "20260525" {
		t.Fatalf("period = %#v, want ytd 20260101-20260525", result)
	}
	if result.Income != 2 {
		t.Fatalf("Income = %.2f, want 2.00", result.Income)
	}
}
