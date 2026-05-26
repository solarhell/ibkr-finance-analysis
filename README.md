# IBKR Finance Analysis

Interactive Brokers (IBKR) Flex Query 数据分析 TUI，用来查看账户总览、盈亏、持仓、交易、股息、股息退税和佣金。

## 功能

- 通过 IBKR Flex API 同步全量历史数据
- 按 365 天窗口从新到旧拉取，遇到无可用报表后停止
- 保存最新全量快照索引，启动时自动加载最新数据
- TUI 内查看账户总览、盈亏周期、持仓、交易明细、股息、股息退税和佣金
- 股息退税基于 Cash Transactions 和 Statement of Funds 中已入账的真实现金流水识别

## 配置

复制配置示例文件：

```bash
cp config.example.toml config.toml
```

编辑 `config.toml`，填入 IBKR Flex API 信息：

```toml
token = "your_personal_access_token_here"
account_id = "U1234567"
data_dir = "./data"

[queries]
trades = "your_query_id_here"
```

`account_id` 用于在 TUI 中显示当前账户。它是可选字段；如果不配置，程序会从 Flex Query 返回的 XML 中读取账户 ID。

## IBKR Flex Query

### Personal Access Token

在 IBKR Portal 生成 Personal Access Token：

1. 登录 IBKR Portal
2. 进入 Settings -> Account Settings
3. 找到 Access 部分
4. 创建并复制 Token 到 `config.toml`

### Query 配置

在 IBKR Flex Queries 创建查询，推荐用一个覆盖分析所需数据的 XML query。

基础配置：

| 配置项 | 值 |
| --- | --- |
| 时间范围 | Last 365 Calendar Days |
| 输出格式 | XML |
| Date Format | yyyy-MM-dd |
| Time Format | HH:mm:ss TimeZone |
| Date/Time Separator | ; |

建议勾选的 Sections：

- Cash Report
- Cash Transactions
- Statement of Funds
- Open Positions
- Trades
- Transfers

Cash Transactions 建议至少包含：

- Dividends
- Payment in Lieu of Dividends
- Withholding Tax
- Deposits & Withdrawals

Statement of Funds 用于补充真实现金流水，尤其是识别已经到账的税款返还或调整记录。

## 使用

启动 TUI：

```bash
go run .
```

快捷键：

| 按键 | 功能 |
| --- | --- |
| 1 | 账户总览 |
| 2 | 盈亏分析 |
| 3 | 持仓 |
| 4 | 交易明细 |
| 5 | 股息 |
| 6 | 股息退税 |
| 7 | 佣金 |
| r | 同步全量数据 |
| ↑/↓ 或 k/j | 选择条目 |
| ←/→ 或 h/l | 翻页 |
| q | 退出 |

同步时程序会从最近一个完整可用日开始，按 365 天窗口向前获取，不需要手动输入 from/to 日期。

## 数据口径

- 账户总览的持仓和现金使用最新报表窗口的快照。
- 已实现盈亏按 FIFO 计算，并归属到真实平仓日期。
- 盈亏分析里的「入账」= 已实现盈亏 + 净股息收入 + 股息退税。
- 周期盈亏分析不计算未实现变化；当前未实现盈亏只在账户总览和持仓页展示。
- 股息退税只统计已经出现在 Cash Transactions 或 Statement of Funds 中的真实到账记录。
- Tax Receivables 显示为「待收税款」，它是报表里的待收项目，不等同于已经到账的退税。

## 项目结构

```text
.
├── main.go             # 程序入口和数据同步
├── tui.go              # Bubble Tea TUI
├── config.go           # 配置加载
├── flex/               # IBKR Flex API 客户端和 XML 类型
├── analysis/           # 数据分析模块
└── data/               # 本地 XML 数据和快照索引
```
