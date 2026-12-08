package flex

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	defaultBaseURL = "https://ndcdyn.interactivebrokers.com/AccountManagement/FlexWebService"
	userAgent      = "ibkr-finance-cli/1.0"

	// 错误码
	errStillGenerating      = 1019
	errRateLimit            = 1018
	errStatementUnavailable = 1003

	// 报表生成中、触发限流时的重试等待。
	stillGeneratingWait = 2 * time.Second
	rateLimitWait       = 10 * time.Second
)

type Client struct {
	token      string
	baseURL    string
	httpClient *http.Client
	lastReq    time.Time
}

// Option 调整 [Client] 的请求方式。
type Option func(*Client)

// WithHTTPClient 改用调用方提供的 [http.Client] 发起请求，例如测试服务器的客户端。
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) { c.httpClient = httpClient }
}

// WithBaseURL 替换 Flex Web Service 的地址，例如指向代理或测试服务器。
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = baseURL }
}

type APIError struct {
	Code    int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API 错误 [%d]: %s", e.Code, e.Message)
}

func IsStatementUnavailable(err error) bool {
	apiErr, ok := errors.AsType[*APIError](err)
	return ok && apiErr.Code == errStatementUnavailable
}

func NewClient(token string, opts ...Option) *Client {
	c := &Client{
		token:   token,
		baseURL: defaultBaseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		lastReq: time.Time{},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// SendRequest 发起 Flex Query 请求，返回 ReferenceCode
func (c *Client) SendRequest(queryID string) (string, error) {
	return c.SendRequestRange(queryID, "", "")
}

// SendRequestRange 发起带日期覆盖的 Flex Query 请求，日期格式为 YYYYMMDD。
func (c *Client) SendRequestRange(queryID, from, to string) (string, error) {
	c.rateLimit()

	values := url.Values{}
	values.Set("t", c.token)
	values.Set("q", queryID)
	values.Set("v", "3")
	if from != "" {
		values.Set("fd", from)
	}
	if to != "" {
		values.Set("td", to)
	}
	requestURL := fmt.Sprintf("%s/SendRequest?%s", c.baseURL, values.Encode())

	body, err := c.get(requestURL)
	if err != nil {
		return "", err
	}

	var result SendRequestResponse
	if unmarshalErr := xml.Unmarshal(body, &result); unmarshalErr != nil {
		return "", fmt.Errorf("解析响应失败: %w", unmarshalErr)
	}

	if result.Status != "Success" {
		return "", &APIError{Code: result.ErrorCode, Message: result.ErrorMessage}
	}

	return result.ReferenceCode, nil
}

// GetStatement 轮询获取报表数据
func (c *Client) GetStatement(referenceCode string) (*FlexQueryResponse, []byte, error) {
	maxRetries := 20
	for range maxRetries {
		c.rateLimit()

		requestURL := fmt.Sprintf("%s/GetStatement?t=%s&q=%s&v=3", c.baseURL, c.token, referenceCode)
		body, err := c.get(requestURL)
		if err != nil {
			return nil, nil, err
		}

		wait, err := checkStatementStatus(body)
		if err != nil {
			return nil, nil, err
		}
		if wait > 0 {
			time.Sleep(wait)
			continue
		}

		// 解析为完整的 FlexQueryResponse
		var result FlexQueryResponse
		if unmarshalErr := xml.Unmarshal(body, &result); unmarshalErr != nil {
			return nil, nil, fmt.Errorf("解析报表失败: %w", unmarshalErr)
		}

		return &result, body, nil
	}

	return nil, nil, fmt.Errorf("获取报表超时，已重试 %d 次", maxRetries)
}

// checkStatementStatus 先尝试把 GetStatement 的响应解析为状态响应（FlexStatementResponse）。
// 报表仍在生成或触发限流时返回需要等待的时长；其他失败状态返回 [APIError]；
// 不是状态响应时返回 0 和 nil，由调用方按完整报表解析。
func checkStatementStatus(body []byte) (time.Duration, error) {
	var errResp SendRequestResponse
	if !parseStatusResponse(body, &errResp) {
		return 0, nil
	}
	switch {
	case errResp.ErrorCode == errStillGenerating:
		return stillGeneratingWait, nil
	case errResp.ErrorCode == errRateLimit:
		return rateLimitWait, nil
	case errResp.Status != "Success":
		return 0, &APIError{Code: errResp.ErrorCode, Message: errResp.ErrorMessage}
	default:
		return 0, nil
	}
}

// parseStatusResponse 判断 body 是否为 FlexStatementResponse 状态响应，是则解析到 resp。
func parseStatusResponse(body []byte, resp *SendRequestResponse) bool {
	return xml.Unmarshal(body, resp) == nil && resp.XMLName.Local == "FlexStatementResponse"
}

// get 发起 GET 请求并读取完整响应体。
func (c *Client) get(requestURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}
	return body, nil
}

// FetchQuery 完整的获取流程：SendRequest + GetStatement
func (c *Client) FetchQuery(queryID string) (*FlexQueryResponse, []byte, error) {
	refCode, err := c.SendRequest(queryID)
	if err != nil {
		return nil, nil, err
	}

	return c.GetStatement(refCode)
}

// FetchQueryRange 使用日期覆盖获取指定区间的数据，日期格式为 YYYYMMDD。
func (c *Client) FetchQueryRange(queryID, from, to string) (*FlexQueryResponse, []byte, error) {
	refCode, err := c.SendRequestRange(queryID, from, to)
	if err != nil {
		return nil, nil, err
	}

	return c.GetStatement(refCode)
}

// rateLimit 确保请求间隔至少 1 秒
func (c *Client) rateLimit() {
	elapsed := time.Since(c.lastReq)
	if elapsed < time.Second {
		time.Sleep(time.Second - elapsed)
	}
	c.lastReq = time.Now()
}
