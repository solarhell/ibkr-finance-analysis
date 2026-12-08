package flex_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/solarhell/ibkr-finance-analysis/flex"
)

const (
	testToken = "test-token"
	testRef   = "REF123"

	sendRequestOK = `<FlexStatementResponse><Status>Success</Status>` +
		`<ReferenceCode>` + testRef + `</ReferenceCode></FlexStatementResponse>`
	stillGenerating = `<FlexStatementResponse><Status>Warn</Status>` +
		`<ErrorCode>1019</ErrorCode><ErrorMessage>Statement generation in progress</ErrorMessage></FlexStatementResponse>`
	statementXML = `<FlexQueryResponse queryName="trades" type="AF"><FlexStatements count="1">` +
		`<FlexStatement accountId="U123" fromDate="20250101" toDate="20251231">` +
		`<Trades><Trade symbol="SCHD" quantity="3" tradeDate="20250102"/></Trades>` +
		`</FlexStatement></FlexStatements></FlexQueryResponse>`
)

// newTestClient 起一个假的 Flex Web Service，返回指向它的客户端。
func newTestClient(t *testing.T, handler http.HandlerFunc) *flex.Client {
	t.Helper()
	server := httptest.NewTestServer(t, handler)
	httpClient := server.Client()
	return flex.NewClient(testToken, flex.WithBaseURL(server.URL), flex.WithHTTPClient(httpClient))
}

func flexError(code int, message string) string {
	return fmt.Sprintf(`<FlexStatementResponse><Status>Fail</Status><ErrorCode>%d</ErrorCode>`+
		`<ErrorMessage>%s</ErrorMessage></FlexStatementResponse>`, code, message)
}

// pollingHandler 模拟正常流程：SendRequest 返回 ReferenceCode，
// 第一次 GetStatement 返回“报表生成中”，之后返回完整报表。polls 记录 GetStatement 次数。
func pollingHandler(t *testing.T, polls *atomic.Int32) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		checkCommonRequest(t, r)
		q := r.URL.Query()
		switch r.URL.Path {
		case "/SendRequest":
			if q.Get("q") != "query-id" || q.Get("fd") != "20250101" || q.Get("td") != "20251231" {
				t.Errorf("SendRequest query = %v", q)
			}
			_, _ = fmt.Fprint(w, sendRequestOK)
		case "/GetStatement":
			if q.Get("q") != testRef {
				t.Errorf("GetStatement reference = %q, want %q", q.Get("q"), testRef)
			}
			if polls.Add(1) == 1 {
				_, _ = fmt.Fprint(w, stillGenerating)
				return
			}
			_, _ = fmt.Fprint(w, statementXML)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}
}

// checkCommonRequest 断言每个请求都带有方法、User-Agent、token 与版本号。
func checkCommonRequest(t *testing.T, r *http.Request) {
	t.Helper()
	if r.Method != http.MethodGet {
		t.Errorf("method = %s, want GET", r.Method)
	}
	if got := r.Header.Get("User-Agent"); got != "ibkr-finance-cli/1.0" {
		t.Errorf("User-Agent = %q", got)
	}
	if q := r.URL.Query(); q.Get("t") != testToken || q.Get("v") != "3" {
		t.Errorf("query = %v, want token and v=3", q)
	}
}

func TestFetchQueryRangePollsUntilStatementReady(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		var polls atomic.Int32
		client := newTestClient(t, pollingHandler(t, &polls))

		start := time.Now()
		resp, raw, err := client.FetchQueryRange("query-id", "20250101", "20251231")
		if err != nil {
			t.Fatalf("FetchQueryRange: %v", err)
		}

		if string(raw) != statementXML {
			t.Fatalf("raw = %q, want statement XML", raw)
		}
		if len(resp.FlexStatements) != 1 {
			t.Fatalf("len(FlexStatements) = %d, want 1", len(resp.FlexStatements))
		}
		stmt := resp.FlexStatements[0]
		if stmt.AccountID != "U123" || len(stmt.Trades) != 1 || stmt.Trades[0].Symbol != "SCHD" || stmt.Trades[0].Quantity != 3 {
			t.Fatalf("statement = %#v", stmt)
		}
		if got := polls.Load(); got != 2 {
			t.Fatalf("GetStatement polls = %d, want 2", got)
		}
		// 第一次轮询前限流等 1 秒，报表生成中再等 2 秒；此后距上次请求已超过 1 秒，不再限流。
		if elapsed := time.Since(start); elapsed != 3*time.Second {
			t.Fatalf("elapsed = %v, want 3s", elapsed)
		}
	})
}

func TestSendRequestReturnsAPIError(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/SendRequest" {
				t.Errorf("unexpected path %s", r.URL.Path)
			}
			if q := r.URL.Query(); q.Has("fd") || q.Has("td") {
				t.Errorf("SendRequest without range should not send dates: %v", q)
			}
			_, _ = fmt.Fprint(w, flexError(1003, "Statement is not available."))
		})

		_, err := client.SendRequest("query-id")

		apiErr, ok := errors.AsType[*flex.APIError](err)
		if !ok || apiErr.Code != 1003 || apiErr.Message != "Statement is not available." {
			t.Fatalf("err = %v, want APIError 1003", err)
		}
		if !flex.IsStatementUnavailable(err) {
			t.Fatal("IsStatementUnavailable = false, want true")
		}
		if !flex.IsStatementUnavailable(fmt.Errorf("wrapped: %w", err)) {
			t.Fatal("IsStatementUnavailable on wrapped error = false, want true")
		}
	})
}

func TestGetStatementReturnsAPIErrorOnFailedStatus(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, flexError(1020, "Invalid request"))
		})

		_, _, err := client.GetStatement(testRef)

		apiErr, ok := errors.AsType[*flex.APIError](err)
		if !ok || apiErr.Code != 1020 {
			t.Fatalf("err = %v, want APIError 1020", err)
		}
		if flex.IsStatementUnavailable(err) {
			t.Fatal("IsStatementUnavailable = true, want false")
		}
	})
}

func TestIsStatementUnavailableIgnoresOtherErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
	}{
		{name: "nil", err: nil},
		{name: "plain", err: errors.New("boom")},
		{name: "other code", err: &flex.APIError{Code: 1018, Message: "Too many requests"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if flex.IsStatementUnavailable(tt.err) {
				t.Fatalf("IsStatementUnavailable(%v) = true, want false", tt.err)
			}
		})
	}
}
