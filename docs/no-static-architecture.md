# PrometheusAlert no-static 镜像架构说明与配置使用指南

## 一、镜像概览

| 项目 | 值 |
|------|-----|
| 镜像名 | `prometheus-alert:no-static` |
| 大小 | ~66MB(对比全量镜像 121MB,减少 45%) |
| Dockerfile | `Dockerfile.no-static` |
| 构建方式 | 多阶段构建(Go 1.26 builder + Alpine 3.18 runtime) |
| 前端资源 | **不含** `static/` 目录(无 Web UI) |
| 模板资源 | 包含 `views/`(Go 模板引擎所需) |
| 内置数据库 | `db/PrometheusAlertDB.db`(含预置告警模板) |

## 二、架构图

```
┌─────────────────────────────────────────────────────────┐
│                  no-static 镜像 (~66MB)                   │
│                                                         │
│  ┌───────────────────────────────────────────────────┐  │
│  │  Alpine 3.18 base (7.67MB)                        │  │
│  │  + tzdata + sqlite-libs + curl + sqlite           │  │
│  ├───────────────────────────────────────────────────┤  │
│  │                                                   │  │
│  │  /app/PrometheusAlert  (Go 二进制, 44.9MB)        │  │
│  │    ├── beego Web 框架 (HTTP API only, 无 UI)      │  │
│  │    ├── 告警接收: /prometheusalert                  │  │
│  │    ├── 模板渲染: text/template + FuncMap           │  │
│  │    ├── 告警通道: 钉钉/云之家/蓝信/微信/飞书/...     │  │
│  │    └── 告警记录: SQLite (alert_record 表)          │  │
│  │                                                   │  │
│  │  /app/conf/app.conf    (配置文件, 11.5KB)         │  │
│  │  /app/db/              (SQLite 数据库目录)         │  │
│  │    └── PrometheusAlertDB.db (含预置模板)          │  │
│  │  /app/views/           (Go 模板, 260KB)           │  │
│  │                                                   │  │
│  │  [无 /app/static/ — 前端资源已移除]                │  │
│  └───────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────┘
         │                              │
         ▼                              ▼
   ┌───────────┐              ┌───────────────────┐
   │ Alertmgr  │              │ 告警通道           │
   │ Webhook   │──POST──▶     │ 钉钉/云之家/蓝信   │
   │ :8080     │              │ (HTTP POST)       │
   └───────────┘              └───────────────────┘
```

## 三、体积对比

| 组件 | 全量镜像 (121MB) | no-static (66MB) | 差异 |
|------|-----------------|-------------------|------|
| `static/`(前端 JS/CSS 插件) | 55.3MB | **0**(移除) | -55.3MB |
| PrometheusAlert 二进制 | 44.9MB | 44.9MB | — |
| apk 系统包 | 11.1MB | 11.1MB | — |
| Alpine base | 7.67MB | 7.67MB | — |
| views/ + db/ + conf/ | ~0.4MB | ~0.4MB | — |
| **合计** | **121MB** | **66MB** | **-55MB** |

移除的 `static/` 包含:jQuery、DataTables、FontAwesome、CodeMirror、AdminLTE、PDFMake 等前端插件。

## 四、预置告警模板

镜像内置 5 个告警模板(存储在 `db/PrometheusAlertDB.db`):

| ID | 模板名 | 通道 | 用途 | tpl_target_url |
|----|--------|------|------|----------------|
| 1 | prometheus-yzj-test | yzj | 旧版云之家测试模板 | 空(用 app.conf) |
| 2 | prometheus-lx-test | lx | 旧版蓝信测试模板 | 空(用 app.conf) |
| 3 | prometheus-yzj | yzj | 云之家(含级别/实例/时间/链接) | 空(用 app.conf) |
| 4 | prometheus-lx | lx | 蓝信(含级别/实例/时间/链接) | 空(用 app.conf) |
| 5 | prometheus-dd | dd | 钉钉 markdown(含级别/emoji/链接) | 空(用 app.conf) |

> `tpl_target_url` 为空时,发送 URL 自动回退到 `app.conf` 的配置值(智能回退机制)。

### 模板内容

**prometheus-yzj / prometheus-lx**(纯文本,通用):
```
{{ range $k,$v:=.alerts }}{{if eq $v.status "resolved"}}🟢 [恢复]{{else if eq $v.labels.severity "critical"}}🔴 [告警]{{else if eq $v.labels.severity "warning"}}🟡 [告警]{{else}}🔵 [告警]{{end}} [{{toUpper $v.labels.severity}}] {{$v.labels.alertname}}
实例: {{$v.labels.instance}}
详情: {{$v.annotations.description}}
时间: {{GetCSTtime $v.startsAt}}
详情链接: {{$v.generatorURL}}
{{end}}
```

**prometheus-dd**(钉钉 markdown):
```
{{ range $k,$v:=.alerts }}
### {{if eq $v.status "resolved"}}🟢 [恢复]{{else if eq $v.labels.severity "critical"}}🔴 [告警]{{else if eq $v.labels.severity "warning"}}🟡 [告警]{{else}}🔵 [告警]{{end}} {{$v.labels.alertname}}

- **级别**: {{toUpper $v.labels.severity}}
- **实例**: {{$v.labels.instance}}
- **概要**: {{$v.annotations.summary}}
- **详情**: {{$v.annotations.description}}
- **触发时间**: {{GetCSTtime $v.startsAt}}
- **查看详情**: [点击查看]({{$v.generatorURL}})
{{end}}
```

### 可用模板函数

| 函数 | 用途 |
|------|------|
| `GetCSTtime` | 时间转 CST(北京时间) |
| `GetTimeDuration` | 计算持续时长 |
| `TimeFormat` | 自定义时间格式 |
| `GetTime` | 时间戳转字符串 |
| `toUpper` / `toLower` | 大小写转换 |
| `join` | 字符串拼接 |
| `reReplaceAll` | 正则替换 |
| `match` | 正则匹配 |

## 五、配置说明(app.conf)

### 通道开关

| 配置项 | 说明 | 值 |
|--------|------|-----|
| `open-dingding` | 钉钉通道 | `1`=开启 |
| `open-yunzhijia` | 云之家通道 | `1`=开启 |
| `open-lanxin` | 蓝信通道 | `1`=开启 |
| `open-dingding-secret` | 钉钉加签 | `0`=关闭,`1`=开启 |

### 通道 URL

| 配置项 | 说明 |
|--------|------|
| `ddurl` | 钉钉机器人 webhook 地址 |
| `yzjurl` | 云之家机器人 webhook 地址 |
| `lxurl` | 蓝信机器人 webhook 地址 |

### 其他关键配置

| 配置项 | 说明 |
|--------|------|
| `AlertRecord` | `1`=告警记录入库 |
| `login_user` / `login_password` | API 登录凭证(模板管理需登录) |
| `defaultphone` | 默认值班手机号 |

### URL 解析优先级

```
请求参数 ?ddurl=xxx  >  模板预设 tpl_target_url  >  app.conf 的 ddurl
```

> 当模板 `tpl_target_url` 为空时,自动回退到 `app.conf` 配置值。

## 六、使用方法

### 1. 构建镜像

```bash
docker build -f Dockerfile.no-static -t prometheus-alert:no-static .
```

### 2. 启动容器

```bash
docker run -d --name prometheus-alert \
  -p 8080:8080 \
  -e TZ=Asia/Shanghai \
  --add-host=host.docker.internal:host-gateway \
  prometheus-alert:no-static
```

### 3. 发送告警(Alertmanager 格式)

```bash
curl -X POST "http://localhost:8080/prometheusalert?type=dd&tpl=prometheus-dd" \
  -H 'Content-Type: application/json' \
  -d '{
    "receiver": "webhook",
    "status": "firing",
    "alerts": [{
      "status": "firing",
      "labels": {
        "alertname": "HighCpuUsage",
        "severity": "critical",
        "instance": "prod-web-01:9100"
      },
      "annotations": {
        "summary": "CPU 使用率超过 90%",
        "description": "prod-web-01 CPU 95%,持续 5 分钟"
      },
      "startsAt": "2026-08-02T09:15:00Z",
      "endsAt": "0001-01-01T00:00:00Z",
      "generatorURL": "http://prometheus:9090/graph?expr=..."
    }],
    "version": "4"
  }'
```

### 4. 通道与模板选择

| 通道 | type 参数 | tpl 参数 | 消息格式 |
|------|-----------|----------|----------|
| 钉钉 | `type=dd` | `tpl=prometheus-dd` | markdown |
| 云之家 | `type=yzj` | `tpl=prometheus-yzj` | 纯文本 |
| 蓝信 | `type=lx` | `tpl=prometheus-lx` | 纯文本 |

> **`tpl` 参数必填**:必须指定 DB 中已存在的模板名。不传或传不存在的名称会返回 `"自定义模板接口参数异常!"`。模板名不固定,可自定义,但必须与 DB 中的 `tplname` 字段一致。

### 5. 覆盖 URL(可选)

不传 URL 参数时走 `app.conf`;传参数时优先用参数值:

```bash
# 走 app.conf 的 ddurl
curl -X POST "http://localhost:8080/prometheusalert?type=dd&tpl=prometheus-dd" ...

# 覆盖为指定 URL(需 URL 编码)
DDURL=$(python3 -c "import urllib.parse; print(urllib.parse.quote('https://oapi.dingtalk.com/robot/send?access_token=xxx', safe=''))")
curl -X POST "http://localhost:8080/prometheusalert?type=dd&tpl=prometheus-dd&ddurl=${DDURL}" ...
```

### 6. Alertmanager 配置示例

在 Alertmanager 的 `alertmanager.yml` 中配置 webhook receiver,指向 PrometheusAlert 的 `/prometheusalert` 接口,通过 URL 参数指定通道和模板:

#### 单通道(钉钉)

```yaml
global:
  resolve_timeout: 5m

route:
  group_by: ['alertname', 'env']
  group_wait: 10s
  group_interval: 30s
  repeat_interval: 4h
  receiver: 'dingtalk'

receivers:
  - name: 'dingtalk'
    webhook_configs:
      - url: 'http://prometheus-alert:8080/prometheusalert?type=dd&tpl=prometheus-dd'
        send_resolved: true
```

#### 多通道(钉钉 + 云之家 + 蓝信)

```yaml
global:
  resolve_timeout: 5m

route:
  group_by: ['alertname', 'env']
  group_wait: 10s
  group_interval: 30s
  repeat_interval: 4h
  receiver: 'all-channels'

receivers:
  # 钉钉通道
  - name: 'dingtalk'
    webhook_configs:
      - url: 'http://prometheus-alert:8080/prometheusalert?type=dd&tpl=prometheus-dd'
        send_resolved: true

  # 云之家通道
  - name: 'yunzhijia'
    webhook_configs:
      - url: 'http://prometheus-alert:8080/prometheusalert?type=yzj&tpl=prometheus-yzj'
        send_resolved: true

  # 蓝信通道
  - name: 'lanxin'
    webhook_configs:
      - url: 'http://prometheus-alert:8080/prometheusalert?type=lx&tpl=prometheus-lx'
        send_resolved: true

  # 多通道同时发送(通过路由分组)
  - name: 'all-channels'
    webhook_configs:
      - url: 'http://prometheus-alert:8080/prometheusalert?type=dd&tpl=prometheus-dd'
        send_resolved: true
      - url: 'http://prometheus-alert:8080/prometheusalert?type=yzj&tpl=prometheus-yzj'
        send_resolved: true
      - url: 'http://prometheus-alert:8080/prometheusalert?type=lx&tpl=prometheus-lx'
        send_resolved: true
```

#### 按级别路由(critical → 钉钉,warning → 云之家)

```yaml
route:
  receiver: 'default'
  routes:
    - match:
        severity: critical
      receiver: 'dingtalk'
    - match:
        severity: warning
      receiver: 'yunzhijia'

receivers:
  - name: 'dingtalk'
    webhook_configs:
      - url: 'http://prometheus-alert:8080/prometheusalert?type=dd&tpl=prometheus-dd'
        send_resolved: true
  - name: 'yunzhijia'
    webhook_configs:
      - url: 'http://prometheus-alert:8080/prometheusalert?type=yzj&tpl=prometheus-yzj'
        send_resolved: true
  - name: 'default'
    webhook_configs:
      - url: 'http://prometheus-alert:8080/prometheusalert?type=dd&tpl=prometheus-dd'
        send_resolved: true
```

#### 关键参数说明

| URL 参数 | 必填 | 说明 |
|----------|------|------|
| `type` | 是 | 告警通道:`dd`(钉钉)/ `yzj`(云之家)/ `lx`(蓝信)/ `wx`(微信)/ `fs`(飞书) |
| `tpl` | 是 | 模板名,必须与 DB 中 `tplname` 一致(如 `prometheus-dd`) |
| `ddurl` | 否 | 覆盖钉钉 webhook URL(需 URL 编码) |
| `yzjurl` | 否 | 覆盖云之家 webhook URL |
| `lxurl` | 否 | 覆盖蓝信 webhook URL |
| `split` | 否 | `false`=不拆分 Alertmanager 批量告警 |
| `at` | 否 | @指定手机号(逗号分隔) |

> `send_resolved: true` 让 Alertmanager 在告警恢复时也发通知(模板会渲染为 `[恢复]`)。

## 七、模板管理(无前端)

### 方式 A:API 创建(容器启动后)

```bash
# 1. 登录
curl -c cookies.txt -X POST http://localhost:8080/login \
  -d "username=prometheusalert&password=prometheusalert"

# 2. 创建模板
curl -b cookies.txt -X POST http://localhost:8080/template/addtpl \
  -d "name=my-template" \
  -d "type=dd" \
  -d "use=Prometheus" \
  --data-urlencode 'content={{ range $k,$v:=.alerts }}...{{end}}' \
  -d "contentType=application/json"
```

### 方式 B:预置进 DB(构建前)

```bash
sqlite3 db/PrometheusAlertDB.db "INSERT INTO prometheus_alert_d_b (tpltype, tpluse, tplname, tpl, webhook_content_type, tpl_target_url, created) VALUES ('dd', 'Prometheus', 'my-tpl', '...', 'application/json', '', datetime('now'));"
docker build -f Dockerfile.no-static -t prometheus-alert:no-static .
```

## 八、部署到其他机器

### 方式 A:拉取镜像 + 挂载 app.conf

```bash
# 拉取镜像
docker pull registry.cn-hangzhou.aliyuncs.com/floa/prometheus-alert:no-static

# 准备 app.conf(含真实 webhook URL)
# 挂载到容器
docker run -d -p 8080:8080 \
  -v /path/to/app.conf:/app/conf/app.conf \
  -e TZ=Asia/Shanghai \
  registry.cn-hangzhou.aliyuncs.com/floa/prometheus-alert:no-static
```

### 方式 B:docker-compose

```yaml
version: "3"
services:
  prometheus-alert:
    image: registry.cn-hangzhou.aliyuncs.com/floa/prometheus-alert:no-static
    ports:
      - "8080:8080"
    volumes:
      - ./conf/app.conf:/app/conf/app.conf
      - alert-data:/app/db
    environment:
      - TZ=Asia/Shanghai
    restart: unless-stopped

volumes:
  alert-data:
```

## 九、安全注意事项

1. **app.conf 已 gitignored** — 真实 webhook token 不会提交到 Git
2. **镜像含 app.conf** — 推送到镜像仓库前,需将 webhook URL 改回占位符(`your_token`)重建
3. **生产部署** — 通过挂载 app.conf 注入真实 URL,不烘焙进镜像
4. **钉钉安全设置** — 钉钉机器人需配置 IP 白名单或自定义关键词
