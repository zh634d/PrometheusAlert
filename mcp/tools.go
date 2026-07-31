package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"PrometheusAlert/models"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/logs"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// AlertMCPServer 封装 MCP Server 及其工具
type AlertMCPServer struct {
	server *server.MCPServer
}

// NewAlertMCPServer 创建 MCP Server 并注册所有工具
func NewAlertMCPServer() *server.MCPServer {
	s := server.NewMCPServer(
		"PrometheusAlert MCP",
		"1.0.0",
		server.WithToolCapabilities(false),
	)

	registerQueryAlerts(s)
	registerRecentAlerts(s)
	registerAlertStats(s)
	registerChannels(s)
	registerAlertRouters(s)

	return s
}

// ─── 工具1: query_alerts ───

func registerQueryAlerts(s *server.MCPServer) {
	tool := mcp.NewTool("query_alerts",
		mcp.WithDescription("查询告警记录，支持按来源、渠道、状态过滤和关键词搜索。"+
			"来源如 Prometheus/Zabbix/GitLab；渠道如 dd(钉钉)/wx(企业微信)/fs(飞书)/yzj(云之家)/lx(蓝信)；状态如 success/failed/firing/resolved。"),
		mcp.WithNumber("limit",
			mcp.Description("返回记录数量上限，默认20，最大100"),
		),
		mcp.WithString("source",
			mcp.Description("按告警来源过滤，如 Prometheus、Zabbix、GitLab"),
		),
		mcp.WithString("channel",
			mcp.Description("按转发渠道过滤，如 dd、wx、fs、yzj、lx、email"),
		),
		mcp.WithString("status",
			mcp.Description("按发送状态过滤: success 或 failed"),
		),
		mcp.WithString("search",
			mcp.Description("关键词搜索，匹配告警名称、摘要、描述等字段"),
		),
	)

	s.AddTool(tool, handleQueryAlerts)
}

func handleQueryAlerts(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	logs.Info("[mcp] [query_alerts] 收到查询请求")

	limit := getIntParam(req, "limit", 20)
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	source := getStringParam(req, "source", "")
	channel := getStringParam(req, "channel", "")
	status := getStringParam(req, "status", "")
	search := getStringParam(req, "search", "")

	logs.Info("[mcp] [query_alerts] limit=%d source=%s channel=%s status=%s search=%s",
		limit, source, channel, status, search)

	records, total, filtered, err := models.GetRecordPage(0, limit, search, source, channel, status)
	if err != nil {
		logs.Error("[mcp] [query_alerts] 查询失败:", err)
		return mcp.NewToolResultError(fmt.Sprintf("查询失败: %v", err)), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("共 %d 条记录 (筛选后 %d 条)，返回前 %d 条:\n\n", total, filtered, len(records)))

	for i, r := range records {
		d := r.ToDisplay()
		sb.WriteString(fmt.Sprintf("### %d. [%s] %s\n", i+1, d.Status, d.Summary))
		sb.WriteString(fmt.Sprintf("- **时间**: %s\n", d.Time))
		sb.WriteString(fmt.Sprintf("- **来源**: %s\n", d.Source))
		sb.WriteString(fmt.Sprintf("- **渠道**: %s\n", d.Channel))
		sb.WriteString(fmt.Sprintf("- **结果**: %s\n", truncate(d.Result, 200)))
		if d.OriginalPayload != "" {
			sb.WriteString(fmt.Sprintf("- **原始内容**: %s\n", truncate(d.OriginalPayload, 200)))
		}
		sb.WriteString("\n")
	}

	return mcp.NewToolResultText(sb.String()), nil
}

// ─── 工具2: get_recent_alerts ───

func registerRecentAlerts(s *server.MCPServer) {
	tool := mcp.NewTool("get_recent_alerts",
		mcp.WithDescription("获取最近的告警记录，快速查看最新告警动态。"),
		mcp.WithNumber("count",
			mcp.Description("返回记录数量，默认10，最大50"),
		),
	)

	s.AddTool(tool, handleRecentAlerts)
}

func handleRecentAlerts(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	count := getIntParam(req, "count", 10)
	if count < 1 {
		count = 10
	}
	if count > 50 {
		count = 50
	}

	logs.Info("[mcp] [get_recent_alerts] count=%d", count)

	records, err := models.GetAllRecord()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("查询失败: %v", err)), nil
	}

	if len(records) > count {
		records = records[:count]
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("最近 %d 条告警:\n\n", len(records)))

	for i, r := range records {
		d := r.ToDisplay()
		statusIcon := "✅"
		if d.Status != "success" && d.Status != "resolved" && d.Status != "firing" {
			statusIcon = "❌"
		}
		sb.WriteString(fmt.Sprintf("%d. %s **[%s]** %s\n", i+1, statusIcon, d.Status, d.Summary))
		sb.WriteString(fmt.Sprintf("   - 时间: %s | 来源: %s | 渠道: %s\n", d.Time, d.Source, d.Channel))
	}

	return mcp.NewToolResultText(sb.String()), nil
}

// ─── 工具3: get_alert_stats ───

func registerAlertStats(s *server.MCPServer) {
	tool := mcp.NewTool("get_alert_stats",
		mcp.WithDescription("获取告警统计信息，包括今日/本月告警数量、各渠道和来源的成功率。"),
	)

	s.AddTool(tool, handleAlertStats)
}

func handleAlertStats(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	logs.Info("[mcp] [get_alert_stats] 收到统计请求")

	stats, err := models.GetDashboardStats()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("统计失败: %v", err)), nil
	}

	var sb strings.Builder
	sb.WriteString("## 告警统计概览\n\n")

	// 总体统计
	todayRate := 0.0
	if stats.TodayReceived > 0 {
		todayRate = float64(stats.TodaySentSuccess) / float64(stats.TodayReceived) * 100
	}
	monthRate := 0.0
	if stats.MonthReceived > 0 {
		monthRate = float64(stats.MonthSentSuccess) / float64(stats.MonthReceived) * 100
	}

	sb.WriteString("### 总体统计\n")
	sb.WriteString(fmt.Sprintf("- **今日告警**: %d 条 (成功 %d, 成功率 %.1f%%)\n",
		stats.TodayReceived, stats.TodaySentSuccess, todayRate))
	sb.WriteString(fmt.Sprintf("- **本月告警**: %d 条 (成功 %d, 成功率 %.1f%%)\n\n",
		stats.MonthReceived, stats.MonthSentSuccess, monthRate))

	// 渠道统计
	if len(stats.ChannelRows) > 0 {
		sb.WriteString("### 渠道统计\n")
		sb.WriteString("| 渠道 | 总数 | 成功 | 失败 | 成功率 |\n")
		sb.WriteString("|------|------|------|------|--------|\n")
		for _, row := range stats.ChannelRows {
			sb.WriteString(fmt.Sprintf("| %s | %d | %d | %d | %.1f%% |\n",
				row.Name, row.Total, row.Success, row.Failed, row.SuccessRate))
		}
		sb.WriteString("\n")
	}

	// 来源统计
	if len(stats.SourceRows) > 0 {
		sb.WriteString("### 来源统计\n")
		sb.WriteString("| 来源 | 总数 | 成功 | 失败 | 成功率 |\n")
		sb.WriteString("|------|------|------|------|--------|\n")
		for _, row := range stats.SourceRows {
			sb.WriteString(fmt.Sprintf("| %s | %d | %d | %d | %.1f%% |\n",
				row.Name, row.Total, row.Success, row.Failed, row.SuccessRate))
		}
	}

	return mcp.NewToolResultText(sb.String()), nil
}

// ─── 工具4: get_channels ───

func registerChannels(s *server.MCPServer) {
	tool := mcp.NewTool("get_channels",
		mcp.WithDescription("获取所有告警通道及其开关状态，查看哪些通道已启用。"),
	)

	s.AddTool(tool, handleGetChannels)
}

func handleGetChannels(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	logs.Info("[mcp] [get_channels] 收到通道查询请求")

	type channelInfo struct {
		Code    string `json:"code"`
		Name    string `json:"name"`
		Enabled bool   `json:"enabled"`
		URL     string `json:"url,omitempty"`
	}

	channels := []channelInfo{
		{Code: "dd", Name: "钉钉", Enabled: beego.AppConfig.String("open-dingtalk") == "1", URL: beego.AppConfig.String("ddurl")},
		{Code: "wx", Name: "企业微信", Enabled: beego.AppConfig.String("open-weixin") == "1", URL: beego.AppConfig.String("wxurl")},
		{Code: "fs", Name: "飞书", Enabled: beego.AppConfig.String("open-feishu") == "1", URL: beego.AppConfig.String("fsurl")},
		{Code: "yzj", Name: "云之家", Enabled: beego.AppConfig.String("open-yunzhijia") == "1", URL: beego.AppConfig.String("yzjurl")},
		{Code: "lx", Name: "蓝信", Enabled: beego.AppConfig.String("open-lanxin") == "1", URL: beego.AppConfig.String("lxurl")},
		{Code: "txdx", Name: "腾讯云短信", Enabled: beego.AppConfig.String("open-txdx") == "1"},
		{Code: "txdh", Name: "腾讯云电话", Enabled: beego.AppConfig.String("open-txdh") == "1"},
		{Code: "alydx", Name: "阿里云短信", Enabled: beego.AppConfig.String("open-alydx") == "1"},
		{Code: "alydh", Name: "阿里云电话", Enabled: beego.AppConfig.String("open-alydh") == "1"},
		{Code: "rlydh", Name: "容联云电话", Enabled: beego.AppConfig.String("open-rlydh") == "1"},
		{Code: "7moordx", Name: "七陌短信", Enabled: beego.AppConfig.String("open-7moordx") == "1"},
		{Code: "7moordh", Name: "七陌语音电话", Enabled: beego.AppConfig.String("open-7moordh") == "1"},
		{Code: "email", Name: "邮件", Enabled: beego.AppConfig.String("open-email") == "1"},
		{Code: "tg", Name: "Telegram", Enabled: beego.AppConfig.String("open-tg") == "1"},
		{Code: "rl", Name: "百度Hi(如流)", Enabled: beego.AppConfig.String("open-rl") == "1"},
		{Code: "bark", Name: "Bark推送", Enabled: beego.AppConfig.String("open-bark") == "1"},
		{Code: "workwechat", Name: "企业微信应用", Enabled: beego.AppConfig.String("open-workwechat") == "1"},
	}

	var sb strings.Builder
	sb.WriteString("## 告警通道状态\n\n")
	sb.WriteString("| 通道 | 代码 | 状态 | Webhook URL |\n")
	sb.WriteString("|------|------|------|-------------|\n")

	enabledCount := 0
	for _, ch := range channels {
		status := "❌ 未启用"
		if ch.Enabled {
			status = "✅ 已启用"
			enabledCount++
		}
		urlDisplay := ch.URL
		if urlDisplay == "" {
			urlDisplay = "-"
		} else if len(urlDisplay) > 50 {
			urlDisplay = urlDisplay[:50] + "..."
		}
		sb.WriteString(fmt.Sprintf("| %s | %s | %s | `%s` |\n", ch.Name, ch.Code, status, urlDisplay))
	}

	sb.WriteString(fmt.Sprintf("\n**共 %d 个通道启用 / %d 个通道未启用**\n", enabledCount, len(channels)-enabledCount))

	// 额外配置信息
	alertRecord := beego.AppConfig.String("AlertRecord")
	sb.WriteString(fmt.Sprintf("\n**告警记录**: %s\n", map[string]string{"1": "✅ 已启用", "0": "❌ 未启用"}[alertRecord]))

	return mcp.NewToolResultText(sb.String()), nil
}

// ─── 工具5: get_alert_routers ───

func registerAlertRouters(s *server.MCPServer) {
	tool := mcp.NewTool("get_alert_routers",
		mcp.WithDescription("获取告警路由规则列表，查看告警是如何分发到不同通道的。"),
	)

	s.AddTool(tool, handleGetAlertRouters)
}

func handleGetAlertRouters(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	logs.Info("[mcp] [get_alert_routers] 收到路由查询请求")

	routers, err := models.GetAllAlertRouter(models.AlertRouterQuery{})
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("查询路由失败: %v", err)), nil
	}

	if len(routers) == 0 {
		return mcp.NewToolResultText("当前没有配置告警路由规则。所有告警将使用默认通道发送。"), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("## 告警路由规则 (共 %d 条)\n\n", len(routers)))

	for i, r := range routers {
		status := "✅ 启用"
		if r.Status != 1 {
			status = "❌ 禁用"
		}

		sb.WriteString(fmt.Sprintf("### %d. %s %s\n", i+1, r.Name, status))
		sb.WriteString(fmt.Sprintf("- **规则**: `%s`\n", r.Rules))
		sb.WriteString(fmt.Sprintf("- **Webhook**: `%s`\n", truncate(r.UrlOrPhone, 80)))
		if r.Tpl != nil {
			sb.WriteString(fmt.Sprintf("- **模板**: %s\n", r.Tpl.Tplname))
		}
		sb.WriteString(fmt.Sprintf("- **@所有人**: %v\n", r.AtSomeOneRR))
		sb.WriteString(fmt.Sprintf("- **发送恢复通知**: %v\n", r.SendResolved))
		sb.WriteString(fmt.Sprintf("- **时间范围**: %s - %s\n", r.TimeRangeStart, r.TimeRangeEnd))
		sb.WriteString("\n")
	}

	return mcp.NewToolResultText(sb.String()), nil
}

// ─── 启动函数 ───

func StartStdioServer(s *server.MCPServer) error {
	return server.ServeStdio(s)
}

func StartHTTPServer(s *server.MCPServer, addr string) error {
	httpServer := server.NewStreamableHTTPServer(s,
		server.WithStateLess(true),
	)
	return httpServer.Start(addr)
}

// ─── 辅助函数 ───

func getStringParam(req mcp.CallToolRequest, key, defaultVal string) string {
	args, ok := req.Params.Arguments.(map[string]interface{})
	if !ok {
		return defaultVal
	}
	if val, ok := args[key].(string); ok && val != "" {
		return val
	}
	return defaultVal
}

func getIntParam(req mcp.CallToolRequest, key string, defaultVal int) int {
	args, ok := req.Params.Arguments.(map[string]interface{})
	if !ok {
		return defaultVal
	}
	if val, ok := args[key].(float64); ok {
		return int(val)
	}
	if val, ok := args[key].(string); ok {
		if n, err := strconv.Atoi(val); err == nil {
			return n
		}
	}
	return defaultVal
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// 确保编译时引入 json 包 (用于未来扩展)
var _ = json.Marshal
