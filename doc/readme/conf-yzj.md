# 云之家告警配置

云之家是企业移动办公平台，支持通过 Webhook 接口发送告警消息。

## 一、在云之家创建机器人

1. 登录云之家管理后台
2. 进入「消息通知」或「智能群助手」
3. 创建机器人，获取 Webhook 地址
4. 记录 Webhook 地址，格式类似：`https://www.yunzhijia.com/gateway/robot/webhook/send?yzjtype=0&...`

## 二、PrometheusAlert 配置

### 1. 修改 app.conf

在 `conf/app.conf` 中添加或修改以下配置：

```ini
# 是否开启云之家告警通道,可同时开始多个通道0为关闭,1为开启
open-yunzhijia=1
# 默认云之家机器人地址
yzjurl=https://www.yunzhijia.com/gateway/robot/webhook/send?yzjtype=0&xxxxxxxx
```

### 2. URL 参数方式（推荐）

在调用 `/prometheusalert` 接口时，可以通过 URL 参数动态指定云之家机器人地址：

```
http://localhost:8080/prometheusalert?type=yzj&yzjurl=https://www.yunzhijia.com/gateway/robot/webhook/send?yzjtype=0&xxx&title=告警标题&content=告警内容
```

**参数说明：**

| 参数 | 必填 | 说明 |
|------|------|------|
| type | 是 | 固定值 `yzj`，表示云之家通道 |
| yzjurl | 否 | 云之家机器人地址，不填则使用 app.conf 中的默认值 |
| title | 否 | 告警标题 |
| content | 否 | 告警内容 |

## 三、消息格式

云之家机器人支持简单文本消息格式：

```json
{
  "content": "告警消息内容"
}
```

## 四、云之家渠道特性

- **支持 @所有人**：在消息内容中包含 `@ALL` 即可 @所有人
- **支持多地址轮询**：配置多个 Webhook 地址（用逗号分隔），支持随机轮询
- **支持自定义模板**：可在 Dashboard 中配置自定义告警模板
- **支持告警路由**：可通过告警路由功能按规则发送到不同云之家群

## 五、模板类型

在 Dashboard 创建告警模板时，模板类型选择 **云之家**，即可使用云之家专属模板。

## 六、测试

### Dashboard 测试

在 Dashboard → 模板页面，创建云之家类型模板后，点击「测试」按钮即可发送测试消息。

### 命令行测试

```bash
# 测试云之家通道
curl -X POST "http://localhost:8080/prometheusalert" \
  -d '{
    "type": "yzj",
    "title": "测试告警",
    "content": "这是一条测试消息@ALL",
    "yzjurl": "https://www.yunzhijia.com/gateway/robot/webhook/send?yzjtype=0&xxx"
  }'
```

## 七、注意事项

1. **云之家 Webhook 地址有效期**：部分云之家机器人 Webhook 可能有有效期限制，如发送失败请检查地址是否有效
2. **消息频率限制**：云之家机器人可能有消息发送频率限制，避免短时间内发送大量消息
3. **网络可达性**：确保 PrometheusAlert 服务器可以访问云之家 Webhook 地址（通常是公网地址）
4. **编码格式**：消息内容使用 UTF-8 编码，确保中文正常显示
5. **模板语法**：云之家使用纯文本格式，不支持 Markdown 或富文本

## 八、常见问题

### Q: 发送失败提示"云之家接口未配置未开启状态"？

A: 请检查 `app.conf` 中 `open-yunzhijia` 是否设置为 `1`。

### Q: 发送成功但云之家群没有收到消息？

A: 请检查：
- Webhook 地址是否正确
- 云之家机器人是否已启用
- 是否被云之家安全策略拦截

### Q: 如何同时发送到多个云之家群？

A: 在 `yzjurl` 配置中使用逗号分隔多个地址，如：
```
yzjurl=https://xxx1,https://xxx2,https://xxx3
```

### Q: 支持 @特定成员 吗？

A: 目前云之家仅支持 `@ALL`，即 @所有人。
