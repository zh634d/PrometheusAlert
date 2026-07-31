# PrometheusAlert 部署文档

## 目录

- [镜像信息](#镜像信息)
- [环境要求](#环境要求)
- [镜像构建](#镜像构建)
  - [本地构建](#本地构建)
  - [多架构构建 (推荐)](#多架构构建-推荐)
  - [镜像推送](#镜像推送)
- [Docker Compose 部署](#docker-compose-部署)
  - [快速启动](#快速启动)
  - [配置说明](#配置说明)
  - [运维命令](#运维命令)
- [Kubernetes 部署](#kubernetes-部署)
  - [快速部署](#快速部署)
  - [配置说明](#k8s-配置说明)
  - [运维命令](#k8s-运维命令)
- [通道配置](#通道配置)
- [云之家发送机制](#云之家发送机制)
- [日志排查指南](#日志排查指南)
- [单元测试](#单元测试)
- [常见问题](#常见问题)

---

## 镜像信息

| 项目 | 说明 |
|------|------|
| **镜像仓库** | `registry.cn-hangzhou.aliyuncs.com/floa/prometheus-alert` |
| **镜像标签** | `yzj` (云之家版) |
| **支持架构** | `linux/amd64`, `linux/arm64` |
| **基础镜像** | `golang:1.20.6-alpine3.18` + `alpine:3.18` |
| **容器端口** | `8080` |
| **健康检查** | `GET /health` |

## 环境要求

- Docker >= 20.10
- Docker Buildx >= 0.8.0 (多架构构建)
- 阿里云 ACR 账号 (推送镜像)
- 操作系统: Linux / macOS / Windows

```bash
# 检查环境
docker version
docker buildx version
```

---

## 镜像构建

### 本地构建

适用于开发调试，单架构构建：

```bash
# 克隆代码
git clone git@github.com:zh634d/PrometheusAlert.git
cd PrometheusAlert

# 构建镜像
docker build -t prometheus-alert:local .

# 本地测试
docker run -d -p 8080:8080 \
  -e PA_LOGIN_USER=admin \
  -e PA_LOGIN_PASSWORD=admin \
  -e PA_OPEN_YUNZHIJIA=1 \
  -e PA_YZJURL="https://your-webhook-url" \
  prometheus-alert:local
```

### 多架构构建 (推荐)

使用 Docker Buildx 构建支持 `amd64` 和 `arm64` 的镜像：

#### 1. 启用 Buildx

```bash
# 查看已有 builder
docker buildx ls

# 创建多架构 builder (如不存在)
docker buildx create \
  --name multiarch-builder \
  --driver docker-container \
  --use

# 验证 builder 支持的平台
docker buildx inspect --bootstrap
```

#### 2. 登录阿里云 ACR

```bash
docker login registry.cn-hangzhou.aliyuncs.com
# 输入用户名和密码
```

#### 3. 构建并推送多架构镜像

```bash
# 构建参数
IMAGE_NAME="registry.cn-hangzhou.aliyuncs.com/floa/prometheus-alert"
IMAGE_TAG="yzj"
PLATFORMS="linux/amd64,linux/arm64"

# 一键构建并推送
docker buildx build \
  --platform ${PLATFORMS} \
  -t ${IMAGE_NAME}:${IMAGE_TAG} \
  --push \
  .

# 或者本地存储 (不推送)
docker buildx build \
  --platform ${PLATFORMS} \
  -t ${IMAGE_NAME}:${IMAGE_TAG} \
  --load \
  .
```

#### 4. 验证镜像

```bash
# 查看镜像列表
docker buildx imagetools inspect ${IMAGE_NAME}:${IMAGE_TAG}

# 预期输出:
# Name:      registry.cn-hangzhou.aliyuncs.com/floa/prometheus-alert:yzj
# MediaType: application/vnd.oci.image.index.v1+json
#
# Manifests:
#   Platform:    linux/arm64
#   Platform:    linux/amd64
```

### 镜像推送

多架构构建时已使用 `--push` 直接推送到远程仓库。

如需单独推送：

```bash
# 推送本地构建的镜像
docker tag prometheus-alert:local ${IMAGE_NAME}:${IMAGE_TAG}
docker push ${IMAGE_NAME}:${IMAGE_TAG}
```

---

## Docker Compose 部署

### 快速启动

```bash
# 1. 克隆项目
git clone git@github.com:zh634d/PrometheusAlert.git
cd PrometheusAlert

# 2. 准备配置文件
cp conf/app-example.conf conf/app.conf

# 3. 编辑配置 (按需修改)
vi conf/app.conf

# 4. 启动服务
docker compose up -d

# 5. 查看日志
docker compose logs -f
```

### 配置说明

#### docker-compose.yml 主要配置

```yaml
version: "3.8"

services:
  prometheus-alert:
    image: registry.cn-hangzhou.aliyuncs.com/floa/prometheus-alert:yzj
    container_name: prometheus-alert
    restart: always
    ports:
      - "8080:8080"
    environment:
      TZ: Asia/Shanghai
      # --- 基础配置 ---
      PA_LOGIN_USER: prometheusalert
      PA_LOGIN_PASSWORD: prometheusalert
      PA_TITLE: PrometheusAlert
      # --- 告警通道开关 (1=开启, 0=关闭) ---
      PA_OPEN_DINGDING: "1"
      PA_OPEN_WEIXIN: "1"
      PA_OPEN_FEISHU: "1"
      PA_OPEN_YUNZHIJIA: "1"
      PA_OPEN_LANXIN: "1"
      # --- 云之家配置 ---
      PA_YZJURL: https://www.yunzhijia.com/gateway/robot/webhook/send?yzjtype=0&your_token
      # --- 蓝信配置 ---
      PA_LXURL: https://apigw-example.domain/v1/bot/hook/messages/create?hook_token=xxxxx
      # --- 钉钉配置 ---
      PA_DDURL: https://oapi.dingtalk.com/robot/send?access_token=your_token
      PA_DD_ISATALL: "1"
      # --- 企业微信配置 ---
      PA_WXURL: https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=your_key
      # --- 飞书配置 ---
      PA_FSURL: https://open.feishu.cn/open-apis/bot/hook/your_hook
      # --- 告警记录 ---
      PA_ALERTRECORD: "1"         # 开启告警记录
      PA_RECORDELIVE: "0"         # 告警记录存活时间(天), 0=永久
      # --- 数据库 (默认 sqlite3, 如需 mysql 请取消注释) ---
      PA_DB_DRIVER: sqlite3
      # PA_DB_HOST: mysql
      # PA_DB_PORT: "3306"
      # PA_DB_USER: root
      # PA_DB_PASSWORD: root
      # PA_DB_NAME: prometheusalert
    volumes:
      - alert-data:/app/db       # 数据库持久化
      - alert-logs:/app/logs     # 日志持久化
      - ./conf/app.conf:/app/conf/app.conf  # 配置文件挂载
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/health"]
      interval: 30s
      timeout: 5s
      retries: 3
      start_period: 10s
    logging:
      driver: json-file
      options:
        max-size: "10m"
        max-file: "3"

  # --- 如需 MySQL, 取消下面注释 ---
  # mysql:
  #   image: mysql:8.0
  #   container_name: prometheus-alert-mysql
  #   restart: always
  #   environment:
  #     MYSQL_ROOT_PASSWORD: root
  #     MYSQL_DATABASE: prometheusalert
  #   volumes:
  #     - mysql-data:/var/lib/mysql
  #   ports:
  #     - "3306:3306"

volumes:
  alert-data:
  alert-logs:
  # mysql-data:
```

#### 环境变量映射

| 环境变量 | 配置项 | 说明 |
|---------|--------|------|
| `PA_LOGIN_USER` | `login_user` | 登录用户名 |
| `PA_LOGIN_PASSWORD` | `login_password` | 登录密码 |
| `PA_TITLE` | `title` | 系统标题 |
| `PA_OPEN_DINGDING` | `open-dingtalk` | 开启钉钉通道 |
| `PA_OPEN_WEIXIN` | `open-weixin` | 开启企业微信通道 |
| `PA_OPEN_FEISHU` | `open-feishu` | 开启飞书通道 |
| `PA_OPEN_YUNZHIJIA` | `open-yunzhijia` | 开启云之家通道 |
| `PA_OPEN_LANXIN` | `open-lanxin` | 开启蓝信通道 |
| `PA_DDURL` | `ddurl` | 钉钉 Webhook URL |
| `PA_DD_ISATALL` | `dd_isatall` | 钉钉是否@所有人 |
| `PA_WXURL` | `wxurl` | 企业微信 Webhook URL |
| `PA_FSURL` | `fsurl` | 飞书 Webhook URL |
| `PA_YZJURL` | `yzjurl` | 云之家 Webhook URL |
| `PA_LXURL` | `lxurl` | 蓝信 Webhook URL |
| `PA_ALERTRECORD` | `AlertRecord` | 开启告警记录 |
| `PA_RECORDELIVE` | `RecordLive` | 告警记录存活天数 (0=永久) |
| `PA_DB_DRIVER` | `db_driver` | 数据库驱动 (sqlite3/mysql) |

> **注意**: 环境变量会覆盖 `app.conf` 中的同名配置。

### 运维命令

```bash
# 查看服务状态
docker compose ps

# 查看日志
docker compose logs -f
docker compose logs --tail=100 prometheus-alert

# 重启服务
docker compose restart

# 停止服务
docker compose down

# 拉取最新镜像并重建
docker compose pull
docker compose up -d

# 进入容器
docker compose exec prometheus-alert sh

# 备份数据库
docker compose exec prometheus-alert \
  cp /app/db/PrometheusAlertDB.db /app/db/PrometheusAlertDB.db.bak
```

---

## Kubernetes 部署

### 快速部署

```bash
# 1. 创建命名空间 (如不存在)
kubectl create namespace monitoring

# 2. 部署应用
kubectl apply -f example/kubernetes/prometheus-alert-yzj.yaml

# 3. 检查部署状态
kubectl get pods -n monitoring

# 4. 查看日志
kubectl logs -f deployment/prometheus-alert -n monitoring
```

### K8s 配置说明

#### prometheus-alert-yzj.yaml 包含组件

| 组件 | 说明 |
|------|------|
| `ConfigMap` | 应用配置 (app.conf, user.csv) |
| `Secret` | 敏感信息 (AccessKey, Token) |
| `Deployment` | 主应用，1 副本 |
| `PVC` | 数据持久化 (1Gi) |
| `Service` | NodePort 暴露 (30080) |

#### 配置修改

1. **Webhook 地址**: 修改 `ConfigMap` 中的 `yzjurl` 和 `lxurl`
2. **登录凭证**: 修改 `ConfigMap` 中的 `login_user` 和 `login_password`
3. **资源限制**: 根据实际需求调整 `resources.limits` 和 `resources.requests`
4. **副本数量**: 修改 `Deployment.spec.replicas`

#### 暴露方式

```bash
# NodePort (默认)
kubectl get svc -n monitoring
# 访问: http://<NodeIP>:30080

# 端口转发 (测试用)
kubectl port-forward -n monitoring svc/prometheus-alert 8080:8080

# Ingress (可选)
# 取消 prometheus-alert-yzj.yaml 末尾的 Ingress 注释
```

### K8s 运维命令

```bash
# 查看 Pod 状态
kubectl get pods -n monitoring -l app=prometheus-alert

# 查看详情
kubectl describe pod -n monitoring <pod-name>

# 查看日志
kubectl logs -f -n monitoring <pod-name>
kubectl logs --previous -n monitoring <pod-name>  # 上一次的日志

# 进入容器
kubectl exec -it -n monitoring <pod-name> -- sh

# 滚动更新 (更新镜像后)
kubectl set image deployment/prometheus-alert \
  prometheus-alert=registry.cn-hangzhou.aliyuncs.com/floa/prometheus-alert:yzj \
  -n monitoring

# 回滚
kubectl rollout undo deployment/prometheus-alert -n monitoring

# 扩缩容
kubectl scale deployment prometheus-alert -n monitoring --replicas=2

# 持久化数据备份
kubectl exec -n monitoring <pod-name> -- \
  cp /app/db/PrometheusAlertDB.db /tmp/backup.db
kubectl cp -n monitoring <pod-name>:/tmp/backup.db ./backup.db
```

---

## 通道配置

### 云之家 (YunZhiJia)

1. 在云之家创建自定义机器人，获取 Webhook URL
2. 配置环境变量或 app.conf:

```bash
# docker-compose 方式
PA_OPEN_YUNZHIJIA: "1"
PA_YZJURL: "https://www.yunzhijia.com/gateway/robot/webhook/send?yzjtype=0&your_token"
```

### 蓝信 (LanXin)

1. 在蓝信创建机器人，获取 Webhook URL
2. 配置环境变量或 app.conf:

```bash
# docker-compose 方式
PA_OPEN_LANXIN: "1"
PA_LXURL: "https://your-lanxin-webhook-url"
```

### 钉钉 (DingTalk)

```bash
PA_OPEN_DINGDING: "1"
PA_DDURL: "https://oapi.dingtalk.com/robot/send?access_token=your_token"
PA_DD_ISATALL: "1"  # 是否@所有人
```

### 企业微信 (WeCom)

```bash
PA_OPEN_WEIXIN: "1"
PA_WXURL: "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=your_key"
```

### 飞书 (Feishu)

```bash
PA_OPEN_FEISHU: "1"
PA_FSURL: "https://open.feishu.cn/open-apis/bot/hook/your_hook"
```

---

## 测试命令

### 发送测试告警

使用项目根目录的 `test_alert.sh` 脚本：

```bash
# 测试云之家 (默认)
./test_alert.sh

# 测试蓝信
./test_alert.sh lx

# 测试钉钉
./test_alert.sh dd

# 自定义告警名称和描述
./test_alert.sh yzj "CPU告警" "CPU使用率超过90%"

# 测试所有通道
./test_alert.sh all
```

### 手动 curl 测试

```bash
# 云之家告警
curl -X POST "http://localhost:8080/prometheusalert?type=yzj&tpl=prometheus-yzj-test" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "firing",
    "alerts": [{
      "status": "firing",
      "labels": {
        "alertname": "TestAlert",
        "instance": "localhost:9090",
        "severity": "critical"
      },
      "annotations": {
        "summary": "这是一条测试告警"
      },
      "startsAt": "2026-07-31T00:00:00Z"
    }]
  }'

# 蓝信告警
curl -X POST "http://localhost:8080/prometheusalert?type=lx&tpl=prometheus-lx-test" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "firing",
    "alerts": [{
      "status": "firing",
      "labels": {
        "alertname": "TestAlert",
        "instance": "localhost:9090",
        "severity": "critical"
      },
      "annotations": {
        "summary": "这是一条测试告警"
      },
      "startsAt": "2026-07-31T00:00:00Z"
    }]
  }'
```

---

## 云之家发送机制

### 重试策略

| 参数 | 值 | 说明 |
|------|-----|------|
| 最大重试次数 | 3 | 网络错误和 5xx 自动重试 |
| 重试间隔 | 2 秒 | 每次重试前等待时间 |
| HTTP 超时 | 10 秒 | 单次请求超时时间 |

### 错误处理规则

| 错误类型 | 是否重试 | 示例 |
|---------|---------|------|
| 网络错误 | ✅ 重试 | `connection refused`、`timeout` |
| HTTP 5xx | ✅ 重试 | `500 Internal Server Error`、`503 Service Unavailable` |
| HTTP 4xx | ❌ 不重试 | `400 Bad Request`、`401 Unauthorized` |
| 业务错误 | ❌ 不重试 | `{"success":false,"code":400}` (token 无效、参数错误等) |

### 告警记录状态判断

告警记录的 `status` 字段通过以下方式判断：

1. **结构化检查** (优先): 解析响应 JSON，检查 `success` 和 `code` 字段
2. **关键词匹配** (兜底): 大小写不敏感匹配 `error`、`failed`、`错误`、`refused`、`timeout`、`business error`、`http`

---

## 日志排查指南

### 日志标签索引

每条日志都有 `[yunzhijia]` 前缀 + 语义化标签，便于 `grep` 过滤：

| 标签 | 级别 | 含义 |
|------|------|------|
| `[lifecycle-start]` | INFO | 发送流程开始，含配置参数 |
| `[send-attempt]` | INFO | 每次请求发出，含时间戳和 Payload |
| `[send-success]` | INFO | 单次请求成功 |
| `[send-failed]` | ERROR | 网络错误 |
| `[http-error]` | ERROR | HTTP 状态码错误，含是否可重试 |
| `[business-error]` | ERROR | 业务 code 错误，不重试 |
| `[parse-warning]` | WARN | 响应体非 JSON (HTTP 200 时当作成功) |
| `[attempt-summary]` | INFO/WARN | 每次尝试的汇总 (成功/失败 + 耗时) |
| `[retry-wait]` | INFO | 重试等待开始，含精确时间 |
| `[retry-wait-done]` | INFO | 重试等待结束，含实际等待时长 |
| `[stop-retry]` | WARN | 不可重试错误，停止重试 |
| `[lifecycle-end]` | INFO/ERROR | 发送流程结束，含最终结果 + 总耗时 + 起止时间 |

### 常用排查命令

```bash
# 查看某次告警的完整发送链路
docker compose logs -f --tail=200 | grep "\[yunzhijia\]"

# 只看失败的发送
docker compose logs -f | grep "\[yunzhijia\].*\[lifecycle-end\].*FAILED"

# 只看重试过程
docker compose logs -f | grep -E "\[retry-wait\]|\[attempt-summary\]"

# 只看最终结果 (成功+失败)
docker compose logs -f | grep "\[lifecycle-end\]"

# 查看某次告警的耗时
docker compose logs --tail=500 | grep "TotalElapsed"
```

### 日志示例

**成功 (1 次尝试):**
```
[yunzhijia] [lifecycle-start] URL: https://... | MaxRetries: 3 | Timeout: 10s
[yunzhijia] [send-attempt] Attempt: 1 | Timestamp: 2026-07-31 21:27:10.211
[yunzhijia] [send-success] Attempt: 1 | HTTPStatus: 200 | Response: {"success":true,...}
[yunzhijia] [attempt-summary] Attempt: 1/3 | Result: SUCCESS | Elapsed: 1.16ms
[yunzhijia] [lifecycle-end] FinalResult: SUCCESS | TotalAttempts: 1 | TotalElapsed: 1.59ms
```

**重试后成功 (3 次尝试):**
```
[yunzhijia] [attempt-summary] Attempt: 1/3 | FAILED | WillRetry: true  | Elapsed: 548µs
[yunzhijia] [retry-wait] Waiting 2s | WaitStart: 21:27:14.217
[yunzhijia] [retry-wait-done] Waited 2.001s
[yunzhijia] [attempt-summary] Attempt: 2/3 | FAILED | WillRetry: true  | Elapsed: 445µs
[yunzhijia] [retry-wait] Waiting 2s | WaitStart: 21:27:16.219
[yunzhijia] [retry-wait-done] Waited 2.001s
[yunzhijia] [attempt-summary] Attempt: 3/3 | SUCCESS | Elapsed: 328µs
[yunzhijia] [lifecycle-end] FinalResult: SUCCESS | TotalAttempts: 3 | TotalElapsed: 4.003s
```

**不可重试错误 (业务错误):**
```
[yunzhijia] [business-error] Attempt: 1 | BizCode: 400 | BizSuccess: false | Retryable: false
[yunzhijia] [attempt-summary] Attempt: 1/3 | FAILED | WillRetry: false
[yunzhijia] [stop-retry] Error is not retryable, stopping attempts.
[yunzhijia] [lifecycle-end] FinalResult: FAILED | TotalAttempts: 1 | LastError: business error...
```

---

## 单元测试

### 运行测试

```bash
# 运行所有云之家相关测试 (排除超时测试，约 17 秒)
go test -v ./controllers/ \
  -run "TestPostToYunZhiJia|TestAlertRecordStatus|TestIsYzjSendFailed|TestYZJMessage" \
  -timeout 30s

# 包含超时测试 (约 60 秒)
go test -v ./controllers/ \
  -run "TestPostToYunZhiJia|TestAlertRecordStatus|TestIsYzjSendFailed|TestYZJMessage" \
  -timeout 120s

# 只运行状态判断测试 (快速)
go test -v ./controllers/ -run "TestAlertRecordStatus|TestIsYzjSendFailed" -timeout 10s
```

### 测试覆盖

| 测试用例 | 说明 |
|---------|------|
| `TestPostToYunZhiJia_ChannelDisabled` | 通道关闭时正确拦截 |
| `TestPostToYunZhiJia_Success` | 正常发送成功 |
| `TestPostToYunZhiJia_BusinessError` | 业务错误 (success=false) 不重试 |
| `TestPostToYunZhiJia_HTTPError` | HTTP 5xx 错误重试 3 次后失败 |
| `TestPostToYunZhiJia_HTTPError4xx` | HTTP 4xx 错误不重试 |
| `TestPostToYunZhiJia_NetworkError` | 网络错误重试 3 次后失败 |
| `TestPostToYunZhiJia_RetryOn5xx` | 5xx 错误确认重试 3 次 |
| `TestPostToYunZhiJia_RetryThenSuccess` | 重试后第 3 次成功 |
| `TestPostToYunZhiJia_EmptyResponse` | 空响应体处理 |
| `TestPostToYunZhiJia_SlowResponse` | 超时触发重试 (耗时约 34 秒) |
| `TestPostToYunZhiJia_MultipleURLs` | 单 URL 调用行为 |
| `TestAlertRecordStatusHeuristic` | 状态判断 (9 个子用例) |
| `TestIsYzjSendFailed` | IsYzjSendFailed 函数 (8 个子用例) |
| `TestYZJMessage_Serialization` | 消息序列化 |

---

## 常见问题

### 1. 镜像构建失败

```bash
# 检查 Go Proxy 配置
grep GOPROXY Dockerfile

# 确保使用国内代理
# ENV GOPROXY https://goproxy.cn,direct
```

### 2. 容器启动后无法访问

```bash
# 检查端口映射
docker compose ps

# 检查健康检查
curl http://localhost:8080/health

# 查看启动日志
docker compose logs --tail=50
```

### 3. 告警记录为空

```bash
# 确保开启告警记录
# 在 app.conf 或环境变量中设置:
# AlertRecord=1
# PA_ALERTRECORD: "1"

# 检查数据库
docker compose exec prometheus-alert sqlite3 /app/db/PrometheusAlertDB.db \
  "SELECT * FROM alert_record ORDER BY id DESC LIMIT 10;"
```

### 4. 通道发送失败

```bash
# 检查通道是否开启
# 环境变量: PA_OPEN_YUNZHIJIA=1
# 配置文件: open-yunzhijia=1

# 检查 Webhook URL 是否正确
echo $PA_YZJURL

# 查看云之家完整发送链路 (含重试、耗时)
docker compose logs -f | grep "\[yunzhijia\]"

# 只看失败的发送
docker compose logs -f | grep "\[yunzhijia\].*\[lifecycle-end\].*FAILED"

# 只看最终结果 (成功+失败)
docker compose logs -f | grep "\[lifecycle-end\]"

# 查看重试过程
docker compose logs -f | grep -E "\[retry-wait\]|\[attempt-summary\]"

# 查看其他通道
docker compose logs -f | grep -i "lanxin\|error"
```

### 5. 时区问题

```bash
# 容器默认使用 Asia/Shanghai
# 如需修改:
# docker-compose.yml 中设置:
environment:
  TZ: Asia/Shanghai
```

### 6. macOS Docker 卷挂载警告

```bash
# macOS 下可能出现 "Resource busy" 警告
# 这是已知问题，不影响功能
# 建议使用 named volumes 而非 bind mounts
volumes:
  - alert-data:/app/db   # named volume
  # 而非:
  # - ./data:/app/db     # bind mount
```

---

## 版本更新

```bash
# 更新代码
git pull origin feature/yunzhijia-adapter

# 重新构建镜像
docker buildx build \
  --platform linux/amd64,linux/arm64 \
  -t registry.cn-hangzhou.aliyuncs.com/floa/prometheus-alert:yzj \
  --push \
  .

# 重新部署
# Docker Compose
docker compose pull && docker compose up -d

# Kubernetes
kubectl rollout restart deployment/prometheus-alert -n monitoring
```

---

## 参考链接

- [PrometheusAlert GitHub](https://github.com/feiyu563/PrometheusAlert)
- [云之家 Webhook 文档](https://www.yunzhijia.com/)
- [蓝信开放平台](https://www.bcc.com.cn/)
- [Docker Buildx 文档](https://docs.docker.com/buildx/)
