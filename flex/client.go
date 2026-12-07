package flex

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	baseURL   = "https://ndcdyn.interactivebrokers.com/AccountManagement/FlexWebService"
	userAgent = "ibkr-finance-cli/1.0"

	// 错误码
	errStillGenerating      = 1019
	errRateLimit            = 1018
	errStatementUnavailable = 1003
)

type Client struct {
	token      string
	httpClient *http.Client
	lastReq    time.Time
}

type APIError struct {
	Code    int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API 错误 [%d]: %s", e.Code, e.Message)
}

func IsStatementUnavailable(err error) bool {
	apiErr, ok := err.(*APIError)
	return ok && apiErr.Code == errStatementUnavailable
}

func NewClient(token string) *Client {
	return &Client{
		token: token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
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
	requestURL := fmt.Sprintf("%s/SendRequest?%s", baseURL, values.Encode())

	req, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("发送请求失败: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	var result SendRequestResponse
	if err := xml.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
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

		url := fmt.Sprintf("%s/GetStatement?t=%s&q=%s&v=3", baseURL, c.token, referenceCode)

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, nil, fmt.Errorf("创建请求失败: %w", err)
		}
		req.Header.Set("User-Agent", userAgent)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, nil, fmt.Errorf("发送请求失败: %w", err)
		}

		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return nil, nil, fmt.Errorf("读取响应失败: %w", err)
		}

		// 先尝试解析为错误响应（FlexStatementResponse）
		var errResp SendRequestResponse
		if xml.Unmarshal(body, &errResp) == nil && errResp.XMLName.Local == "FlexStatementResponse" {
			if errResp.ErrorCode == errStillGenerating {
				time.Sleep(2 * time.Second)
				continue
			}
			if errResp.ErrorCode == errRateLimit {
				time.Sleep(10 * time.Second)
				continue
			}
			if errResp.Status != "Success" {
				return nil, nil, &APIError{Code: errResp.ErrorCode, Message: errResp.ErrorMessage}
			}
		}

		// 解析为完整的 FlexQueryResponse
		var result FlexQueryResponse
		if err := xml.Unmarshal(body, &result); err != nil {
			return nil, nil, fmt.Errorf("解析报表失败: %w", err)
		}

		return &result, body, nil
	}

	return nil, nil, fmt.Errorf("获取报表超时，已重试 %d 次", maxRetries)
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
