package controllers

import (
	"PrometheusAlert/models"
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/logs"
)

type YZJMessage struct {
	Content string `json:"content"`
}

// YZJResponse 云之家 API 响应结构
type YZJResponse struct {
	Success bool        `json:"success"`
	Code    int         `json:"code"`
	Msg     string      `json:"msg"`
	Data    interface{} `json:"data"`
}

// yzjMaxRetries 最大重试次数
const yzjMaxRetries = 3

// yzjRetryInterval 重试间隔
const yzjRetryInterval = 2 * time.Second

// yzjHTTPTimeout HTTP 请求超时时间
const yzjHTTPTimeout = 10 * time.Second

func PostToYunZhiJia(text, Yzjurl, logsign string) string {
	open := beego.AppConfig.String("open-yunzhijia")
	if open != "1" {
		logs.Warn(logsign, "[yunzhijia] [channel-disabled] YunZhiJia is not enabled in configuration (open-yunzhijia != 1)")
		return "云之家接口未配置未开启状态,请先配置open-yunzhijia为1"
	}

	// 记录整个发送流程的开始时间
	overallStart := time.Now()
	logs.Info(logsign, "[yunzhijia] [lifecycle-start] URL:", Yzjurl, "| MaxRetries:", yzjMaxRetries, "| Timeout:", yzjHTTPTimeout, "| RetryInterval:", yzjRetryInterval)

	SendContent := text
	u := YZJMessage{
		Content: SendContent,
	}
	b := new(bytes.Buffer)
	json.NewEncoder(b).Encode(u)

	var tr *http.Transport
	if proxyUrl := beego.AppConfig.String("proxy"); proxyUrl != "" {
		proxy := func(_ *http.Request) (*url.URL, error) {
			return url.Parse(proxyUrl)
		}
		tr = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			Proxy:           proxy,
		}
	} else {
		tr = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
	}
	client := &http.Client{
		Transport: tr,
		Timeout:   yzjHTTPTimeout,
	}

	var lastErr string
	var totalAttempts int
	var finalResult string
	var succeeded bool

	for attempt := 1; attempt <= yzjMaxRetries; attempt++ {
		totalAttempts = attempt
		attemptStart := time.Now()

		result, shouldRetry, errMsg := yzjSendOnce(client, Yzjurl, b, logsign, attempt)
		attemptElapsed := time.Since(attemptStart)

		if errMsg == "" {
			// 成功
			finalResult = result
			succeeded = true
			logs.Info(logsign, "[yunzhijia] [attempt-summary] Attempt:", attempt, "/", yzjMaxRetries,
				"| Result: SUCCESS", "| Elapsed:", attemptElapsed,
				"| URL:", Yzjurl)
			break
		}

		lastErr = errMsg
		logs.Warn(logsign, "[yunzhijia] [attempt-summary] Attempt:", attempt, "/", yzjMaxRetries,
			"| Result: FAILED", "| Elapsed:", attemptElapsed,
			"| WillRetry:", shouldRetry,
			"| Error:", errMsg,
			"| URL:", Yzjurl)

		if !shouldRetry {
			// 不可重试的错误（4xx、业务错误），直接退出
			logs.Warn(logsign, "[yunzhijia] [stop-retry] Error is not retryable, stopping attempts. | URL:", Yzjurl)
			break
		}

		if attempt < yzjMaxRetries {
			retryWaitStart := time.Now()
			logs.Info(logsign, "[yunzhijia] [retry-wait] Waiting", yzjRetryInterval, "before next attempt...",
				"| NextAttempt:", attempt+1, "/", yzjMaxRetries,
				"| WaitStart:", retryWaitStart.Format("2006-01-02 15:04:05.000"))
			time.Sleep(yzjRetryInterval)
			logs.Info(logsign, "[yunzhijia] [retry-wait-done] Waited", time.Since(retryWaitStart),
				"| Proceeding to attempt", attempt+1)
		}
	}

	overallElapsed := time.Since(overallStart)

	if succeeded {
		logs.Info(logsign, "[yunzhijia] [lifecycle-end] URL:", Yzjurl,
			"| FinalResult: SUCCESS",
			"| TotalAttempts:", totalAttempts,
			"| TotalElapsed:", overallElapsed,
			"| StartTime:", overallStart.Format("2006-01-02 15:04:05.000"),
			"| EndTime:", time.Now().Format("2006-01-02 15:04:05.000"))
		return finalResult
	}

	logs.Error(logsign, "[yunzhijia] [lifecycle-end] URL:", Yzjurl,
		"| FinalResult: FAILED",
		"| TotalAttempts:", totalAttempts,
		"| TotalElapsed:", overallElapsed,
		"| StartTime:", overallStart.Format("2006-01-02 15:04:05.000"),
		"| EndTime:", time.Now().Format("2006-01-02 15:04:05.000"),
		"| LastError:", lastErr)
	return lastErr
}

// yzjSendOnce 执行一次发送请求，返回 (响应体, 是否应重试, 错误信息)
func yzjSendOnce(client *http.Client, Yzjurl string, body *bytes.Buffer, logsign string, attempt int) (string, bool, string) {
	bodyBytes := body.Bytes()

	logs.Info(logsign, "[yunzhijia] [send-attempt] Attempt:", attempt,
		"| URL:", Yzjurl,
		"| Payload:", string(bodyBytes),
		"| Timestamp:", time.Now().Format("2006-01-02 15:04:05.000"))

	res, err := client.Post(Yzjurl, "application/json", bytes.NewReader(bodyBytes))
	if err != nil {
		logs.Error(logsign, "[yunzhijia] [send-failed] Attempt:", attempt,
			"| URL:", Yzjurl,
			"| Error:", err.Error(),
			"| Timestamp:", time.Now().Format("2006-01-02 15:04:05.000"))
		return "", true, err.Error()
	}
	defer res.Body.Close()

	result, err := ioutil.ReadAll(res.Body)
	if err != nil {
		logs.Error(logsign, "[yunzhijia] [read-response-failed] Attempt:", attempt,
			"| URL:", Yzjurl,
			"| HTTPStatus:", res.StatusCode,
			"| Error:", err.Error())
		return "", true, err.Error()
	}

	// 检查 HTTP 状态码
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		errMsg := "HTTP " + http.StatusText(res.StatusCode) + " (status: " + strconv.Itoa(res.StatusCode) + ") | Response: " + string(result)
		shouldRetry := res.StatusCode >= 500
		logs.Error(logsign, "[yunzhijia] [http-error] Attempt:", attempt,
			"| URL:", Yzjurl,
			"| HTTPStatus:", res.StatusCode,
			"| Retryable:", shouldRetry,
			"| Response:", string(result),
			"| Timestamp:", time.Now().Format("2006-01-02 15:04:05.000"))
		return errMsg, shouldRetry, errMsg
	}

	// 检查业务响应
	var yzjResp YZJResponse
	if err := json.Unmarshal(result, &yzjResp); err == nil {
		if !yzjResp.Success || yzjResp.Code != 0 {
			errMsg := "business error: " + yzjResp.Msg + " (code: " + strconv.Itoa(yzjResp.Code) + ") | Response: " + string(result)
			logs.Error(logsign, "[yunzhijia] [business-error] Attempt:", attempt,
				"| URL:", Yzjurl,
				"| BizCode:", yzjResp.Code,
				"| BizSuccess:", yzjResp.Success,
				"| BizMsg:", yzjResp.Msg,
				"| Retryable: false",
				"| Timestamp:", time.Now().Format("2006-01-02 15:04:05.000"))
			return errMsg, false, errMsg
		}
	} else {
		logs.Warn(logsign, "[yunzhijia] [parse-warning] Attempt:", attempt,
			"| URL:", Yzjurl,
			"| Response is not valid JSON, treating as success (HTTP 200)",
			"| RawResponse:", string(result))
	}

	models.AlertToCounter.WithLabelValues("yunzhijia").Add(1)
	ChartsJson.YunZhiJia += 1
	logs.Info(logsign, "[yunzhijia] [send-success] Attempt:", attempt,
		"| URL:", Yzjurl,
		"| HTTPStatus:", res.StatusCode,
		"| Response:", string(result),
		"| Timestamp:", time.Now().Format("2006-01-02 15:04:05.000"))
	return string(result), false, ""
}

// IsYzjSendFailed 判断云之家发送结果是否为失败
func IsYzjSendFailed(response string) bool {
	// 优先检查结构化响应
	var yzjResp YZJResponse
	if err := json.Unmarshal([]byte(response), &yzjResp); err == nil {
		return !yzjResp.Success || yzjResp.Code != 0
	}
	// 如果不是 JSON（如网络错误消息），检查常见错误关键词
	lowerResp := strings.ToLower(response)
	if strings.Contains(lowerResp, "error") ||
		strings.Contains(lowerResp, "failed") ||
		strings.Contains(lowerResp, "错误") ||
		strings.Contains(lowerResp, "refused") ||
		strings.Contains(lowerResp, "timeout") ||
		strings.Contains(lowerResp, "connection") {
		return true
	}
	return false
}

// YzjSendLogSummary 生成一行可读的发送摘要，便于日志检索
func YzjSendLogSummary(url string, succeeded bool, attempts int, elapsed time.Duration, lastErr string) string {
	status := "SUCCESS"
	if !succeeded {
		status = "FAILED"
	}
	return fmt.Sprintf("[yunzhijia-summary] url=%s | status=%s | attempts=%d | elapsed=%v | lastErr=%s",
		url, status, attempts, elapsed, lastErr)
}

var _ = strings.TrimSpace
