package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/solarhell/ibkr-finance-analysis/flex"
)

const (
	snapshotManifestName = "latest_snapshot.json"
	maxWindowDays        = 365
	maxHistoryWindows    = 12
)

type snapshotManifest struct {
	GeneratedAt string         `json:"generated_at"`
	Files       []snapshotFile `json:"files"`
}

type snapshotFile struct {
	Query    string `json:"query"`
	FromDate string `json:"from_date"`
	ToDate   string `json:"to_date"`
	Filename string `json:"filename"`
}

type historyWindow struct {
	From string
	To   string
}

type flexRangeFetcher interface {
	FetchQueryRange(queryID, from, to string) (*flex.FlexQueryResponse, []byte, error)
}

func main() {
	if code := runCLI(os.Args[1:], os.Stdout, os.Stderr); code != 0 {
		os.Exit(1)
	}
}

func loadLatestData(cfg *Config) ([]flex.FlexStatement, error) {
	manifest, err := loadSnapshotManifest(cfg.DataDir)
	if err == nil && len(manifest.Files) > 0 {
		return loadManifestStatements(cfg.DataDir, manifest)
	}

	allStatements, err := loadLatestQueryFiles(cfg)
	if err != nil {
		return nil, err
	}
	if len(allStatements) == 0 {
		return nil, fmt.Errorf("无可用数据，请先执行 sync")
	}
	return allStatements, nil
}

// loadManifestStatements 按快照索引读取全部报表文件。
func loadManifestStatements(dataDir string, manifest *snapshotManifest) ([]flex.FlexStatement, error) {
	var allStatements []flex.FlexStatement
	sort.Slice(manifest.Files, func(i, j int) bool {
		if manifest.Files[i].Query == manifest.Files[j].Query {
			return manifest.Files[i].ToDate > manifest.Files[j].ToDate
		}
		return manifest.Files[i].Query < manifest.Files[j].Query
	})
	for _, f := range manifest.Files {
		path := filepath.Join(dataDir, f.Filename)
		statements, err := loadStatementsFile(path)
		if err != nil {
			return nil, err
		}
		allStatements = append(allStatements, statements...)
	}
	return allStatements, nil
}

// loadLatestQueryFiles 没有快照索引时，按查询名读取各自最新的报表文件。
func loadLatestQueryFiles(cfg *Config) ([]flex.FlexStatement, error) {
	var allStatements []flex.FlexStatement
	for name := range cfg.Queries {
		pattern := filepath.Join(cfg.DataDir, name+"_*.xml")
		matches, err := filepath.Glob(pattern)
		if err != nil || len(matches) == 0 {
			continue
		}
		// 文件名含时间戳，字典序最大即最新
		latest := matches[0]
		for _, m := range matches[1:] {
			if filepath.Base(m) > filepath.Base(latest) {
				latest = m
			}
		}

		statements, err := loadStatementsFile(latest)
		if err != nil {
			return nil, err
		}
		allStatements = append(allStatements, statements...)
	}
	return allStatements, nil
}

func fetchAllHistory(cfg *Config, client flexRangeFetcher, queries map[string]string) ([]flex.FlexStatement, []string, error) {
	runID := time.Now().Format("20060102_150405")
	var manifest snapshotManifest
	manifest.GeneratedAt = time.Now().Format(time.RFC3339)
	var allStatements []flex.FlexStatement
	var logs []string

	queryNames := make([]string, 0, len(queries))
	for name := range queries {
		queryNames = append(queryNames, name)
	}
	sort.Strings(queryNames)

	for _, name := range queryNames {
		qid := queries[name]
		files, statements, queryLogs, err := fetchQueryHistory(cfg.DataDir, client, name, qid, runID)
		logs = append(logs, queryLogs...)
		if err != nil {
			return nil, logs, err
		}
		manifest.Files = append(manifest.Files, files...)
		allStatements = append(allStatements, statements...)
	}

	if len(manifest.Files) == 0 {
		return nil, logs, fmt.Errorf("未获取到任何可用 Flex 数据")
	}
	if err := saveSnapshotManifest(cfg.DataDir, manifest); err != nil {
		return nil, logs, err
	}
	logs = append(logs, fmt.Sprintf("✓ 已更新全量快照: %s (%d 个文件)", snapshotManifestName, len(manifest.Files)))
	return allStatements, logs, nil
}

func fetchQueryHistory(dataDir string, client flexRangeFetcher, name, qid, runID string) ([]snapshotFile, []flex.FlexStatement, []string, error) {
	var files []snapshotFile
	var allStatements []flex.FlexStatement
	var logs []string

	for _, window := range buildHistoryWindows(time.Now(), maxHistoryWindows) {
		from := window.From
		to := window.To

		logs = append(logs, fmt.Sprintf("发送 Flex Query 请求 (QueryID: %s, %s-%s)", qid, from, to))
		resp, rawXML, err := client.FetchQueryRange(qid, from, to)
		if err != nil {
			if flex.IsStatementUnavailable(err) {
				logs = append(logs, fmt.Sprintf("%s %s-%s 无可用报表，停止继续向前同步", name, from, to))
				break
			}
			return nil, nil, logs, fmt.Errorf("拉取 %s %s-%s 失败: %w", name, from, to, err)
		}

		filename := fmt.Sprintf("%s_%s_%s_%s.xml", name, from, to, runID)
		path := filepath.Join(dataDir, filename)
		if writeErr := os.WriteFile(path, rawXML, 0o600); writeErr != nil {
			return nil, nil, logs, fmt.Errorf("保存文件失败: %w", writeErr)
		}

		stmtCount := len(resp.FlexStatements)
		tradeCount := 0
		for _, s := range resp.FlexStatements {
			tradeCount += len(s.Trades)
		}
		logs = append(logs, fmt.Sprintf("✓ %s: 已保存到 %s (%d 账户, %d 笔交易)", name, filename, stmtCount, tradeCount))

		files = append(files, snapshotFile{
			Query:    name,
			FromDate: from,
			ToDate:   to,
			Filename: filename,
		})
		allStatements = append(allStatements, resp.FlexStatements...)
	}

	return files, allStatements, logs, nil
}

func buildHistoryWindows(now time.Time, maxWindows int) []historyWindow {
	windows := make([]historyWindow, 0, maxWindows)
	// IBKR activity statements are generally available through the previous day.
	windowEnd := now.AddDate(0, 0, -1)
	for range maxWindows {
		windowStart := windowEnd.AddDate(0, 0, -(maxWindowDays - 1))
		windows = append(windows, historyWindow{
			From: formatIBDate(windowStart),
			To:   formatIBDate(windowEnd),
		})
		windowEnd = windowStart.AddDate(0, 0, -1)
	}
	return windows
}

func formatIBDate(t time.Time) string {
	return t.Format("20060102")
}

func loadSnapshotManifest(dataDir string) (*snapshotManifest, error) {
	path := filepath.Join(dataDir, snapshotManifestName)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var manifest snapshotManifest
	if unmarshalErr := json.Unmarshal(data, &manifest); unmarshalErr != nil {
		return nil, fmt.Errorf("解析 %s 失败: %w", path, unmarshalErr)
	}
	return &manifest, nil
}

func saveSnapshotManifest(dataDir string, manifest snapshotManifest) error {
	path := filepath.Join(dataDir, snapshotManifestName)
	data, err := json.Marshal(manifest, jsontext.WithIndent("  "))
	if err != nil {
		return fmt.Errorf("生成快照索引失败: %w", err)
	}
	if writeErr := os.WriteFile(path, data, 0o600); writeErr != nil {
		return fmt.Errorf("保存快照索引失败: %w", writeErr)
	}
	return nil
}

func loadStatementsFile(path string) ([]flex.FlexStatement, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取 %s 失败: %w", path, err)
	}
	var resp flex.FlexQueryResponse
	if unmarshalErr := xml.Unmarshal(data, &resp); unmarshalErr != nil {
		return nil, fmt.Errorf("解析 %s 失败: %w", path, unmarshalErr)
	}
	return resp.FlexStatements, nil
}
