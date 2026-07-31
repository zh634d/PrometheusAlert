#!/bin/bash
# PrometheusAlert 快速测试脚本
# 用法: ./test_alert.sh [通道类型] [告警名称] [告警描述]
# 示例:
#   ./test_alert.sh yzj                           # 测试云之家
#   ./test_alert.sh lx "CPU告警" "CPU使用率超过90%"  # 测试蓝信
#   ./test_alert.sh all                            # 测试所有已配置的通道

# 配置
BASE_URL="http://localhost:8080"
TIMEOUT=10

# 告警模板映射
declare -A TEMPLATES
TEMPLATES[yzj]="prometheus-yzj-test"
TEMPLATES[lx]="prometheus-lx-test"
TEMPLATES[dd]="prometheus-dd"
TEMPLATES[wx]="prometheus-wx"
TEMPLATES[fs]="prometheus-fs"

# 通道名称映射
declare -A CHANNEL_NAMES
CHANNEL_NAMES[yzj]="云之家"
CHANNEL_NAMES[lx]="蓝信"
CHANNEL_NAMES[dd]="钉钉"
CHANNEL_NAMES[wx]="企业微信"
CHANNEL_NAMES[fs]="飞书"

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

# 默认参数
CHANNEL=${1:-"yzj"}
ALERT_NAME=${2:-"TestAlert"}
ALERT_DESC=${3:-"这是一条测试告警消息"}

# 获取当前时间 (macOS兼容)
get_timestamp() {
    if [[ "$(uname)" == "Darwin" ]]; then
        date -u +"%Y-%m-%dT%H:%M:%SZ"
    else
        date -u +"%Y-%m-%dT%H:%M:%SZ"
    fi
}

# 构造告警 JSON
build_alert_json() {
    local alert_name=$1
    local alert_desc=$2
    local timestamp=$3

    cat <<EOF
{
  "status": "firing",
  "alerts": [
    {
      "status": "firing",
      "labels": {
        "alertname": "${alert_name}",
        "instance": "localhost:9090",
        "severity": "critical",
        "channel": "test"
      },
      "annotations": {
        "summary": "${alert_desc}",
        "description": "${alert_desc}"
      },
      "startsAt": "${timestamp}",
      "endsAt": "0001-01-01T00:00:00Z",
      "generatorURL": "http://prometheus:9090/graph"
    }
  ],
  "labels": {
    "alertname": "${alert_name}",
    "severity": "critical"
  },
  "annotations": {},
  "startsAt": "${timestamp}",
  "endsAt": "0001-01-01T00:00:00Z"
}
EOF
}

# 发送单个通道告警
send_alert() {
    local channel=$1
    local alert_name=$2
    local alert_desc=$3
    local timestamp=$4

    local template="${TEMPLATES[$channel]}"
    local channel_name="${CHANNEL_NAMES[$channel]}"

    if [[ -z "$template" ]]; then
        echo -e "${RED}[错误] 未知通道类型: $channel${NC}"
        echo "支持的通道: ${!TEMPLATES[@]}"
        return 1
    fi

    echo -e "\n${YELLOW}========== 发送 ${channel_name}(${channel}) 告警 ==========${NC}"
    echo "模板: $template"
    echo "告警名称: $alert_name"
    echo "告警描述: $alert_desc"
    echo "时间戳: $timestamp"

    local json_data
    json_data=$(build_alert_json "$alert_name" "$alert_desc" "$timestamp")

    local url="${BASE_URL}/prometheusalert?type=${channel}&tpl=${template}"

    echo -e "请求地址: ${BASE_URL}/prometheusalert?type=${channel}&tpl=${template}"

    local response
    response=$(curl -s -w "\n%{http_code}" --connect-timeout "$TIMEOUT" --max-time "$TIMEOUT" \
        -X POST "$url" \
        -H "Content-Type: application/json" \
        -d "$json_data" 2>&1)

    local http_code
    http_code=$(echo "$response" | tail -n1)
    local body
    body=$(echo "$response" | sed '$d')

    if [[ "$http_code" == "000" ]]; then
        echo -e "${RED}[失败] 连接超时或服务不可达${NC}"
        return 1
    elif [[ "$http_code" == "200" ]]; then
        # 检查业务状态码
        if echo "$body" | grep -q '"code":0'; then
            echo -e "${GREEN}[成功] HTTP ${http_code} - ${body}${NC}"
            return 0
        elif echo "$body" | grep -q '"code":'; then
            echo -e "${YELLOW}[警告] HTTP ${http_code} - ${body}${NC}"
            return 1
        else
            echo -e "${GREEN}[成功] HTTP ${http_code} - ${body}${NC}"
            return 0
        fi
    else
        echo -e "${RED}[失败] HTTP ${http_code} - ${body}${NC}"
        return 1
    fi
}

# 打印帮助
print_help() {
    echo "PrometheusAlert 快速测试脚本"
    echo ""
    echo "用法:"
    echo "  ./test_alert.sh [通道类型] [告警名称] [告警描述]"
    echo ""
    echo "通道类型:"
    echo "  yzj    云之家 (默认)"
    echo "  lx     蓝信"
    echo "  dd     钉钉"
    echo "  wx     企业微信"
    echo "  fs     飞书"
    echo "  all    测试所有通道"
    echo ""
    echo "示例:"
    echo "  ./test_alert.sh"
    echo "  ./test_alert.sh yzj"
    echo "  ./test_alert.sh lx 'CPU告警' 'CPU使用率超过90%'"
    echo "  ./test_alert.sh all"
    echo ""
    echo "环境变量:"
    echo "  BASE_URL   服务地址 (默认: http://localhost:8080)"
    echo "  TIMEOUT    超时秒数 (默认: 10)"
}

# 主逻辑
if [[ "$CHANNEL" == "-h" || "$CHANNEL" == "--help" ]]; then
    print_help
    exit 0
fi

# 检查服务是否可用
echo -e "${YELLOW}检查 PrometheusAlert 服务...${NC}"
if ! curl -s --connect-timeout 3 --max-time 3 "${BASE_URL}/health" > /dev/null 2>&1; then
    echo -e "${RED}[错误] 无法连接到 ${BASE_URL}${NC}"
    echo "请确保服务已启动: docker compose up -d"
    exit 1
fi
echo -e "${GREEN}[就绪] 服务正常运行${NC}"

TIMESTAMP=$(get_timestamp)

if [[ "$CHANNEL" == "all" ]]; then
    echo -e "\n${YELLOW}========== 批量测试所有通道 ==========${NC}"
    echo "告警名称: $ALERT_NAME"
    echo "告警描述: $ALERT_DESC"
    echo ""

    success_count=0
    fail_count=0

    for ch in "${!TEMPLATES[@]}"; do
        if send_alert "$ch" "$ALERT_NAME" "$ALERT_DESC" "$TIMESTAMP"; then
            ((success_count++))
        else
            ((fail_count++))
        fi
    done

    echo -e "\n${YELLOW}========== 测试完成 ==========${NC}"
    echo -e "成功: ${GREEN}${success_count}${NC} | 失败: ${RED}${fail_count}${NC}"
else
    if send_alert "$CHANNEL" "$ALERT_NAME" "$ALERT_DESC" "$TIMESTAMP"; then
        echo -e "\n${GREEN}✓ 测试通过${NC}"
        exit 0
    else
        echo -e "\n${RED}✗ 测试失败${NC}"
        exit 1
    fi
fi