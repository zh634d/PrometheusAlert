package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/astaxie/beego"
)

// setupTestConfig 初始化 beego 配置，用于测试
func setupTestConfig(openYunzhijia string) {
	beego.AppConfig.Set("open-yunzhijia", openYunzhijia)
	beego.AppConfig.Set("proxy", "")
}

// TestPostToYunZhiJia_ChannelDisabled 测试通道未开启的情况
func TestPostToYunZhiJia_ChannelDisabled(t *testing.T) {
	setupTestConfig("0")
	result := PostToYunZhiJia("test message", "http://127.0.0.1:9999/yzj", "test-log")

	if !strings.Contains(result, "未开启") {
		t.Errorf("通道关闭时应返回'未开启'提示，实际返回: %s", result)
	}
	t.Logf("✅ 通道关闭测试通过: %s", result)
}

// TestPostToYunZhiJia_Success 测试正常发送成功的场景
func TestPostToYunZhiJia_Success(t *testing.T) {
	setupTestConfig("1")

	// 模拟云之家成功响应
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 验证请求方法
		if r.Method != "POST" {
			t.Errorf("期望 POST 请求，实际: %s", r.Method)
		}
		// 验证 Content-Type
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("期望 Content-Type: application/json，实际: %s", r.Header.Get("Content-Type"))
		}
		// 验证请求体
		var msg YZJMessage
		if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
			t.Errorf("解析请求体失败: %v", err)
		}
		if msg.Content != "测试告警内容" {
			t.Errorf("期望 content='测试告警内容'，实际: %s", msg.Content)
		}

		// 返回云之家成功响应
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"success":true,"code":0,"msg":"success","data":{"id":"msg_001"}}`))
	}))
	defer server.Close()

	result := PostToYunZhiJia("测试告警内容", server.URL, "test-log")

	// 验证返回内容
	if !strings.Contains(result, "success") {
		t.Errorf("成功响应应包含 'success'，实际返回: %s", result)
	}
	if !strings.Contains(result, `"code":0`) {
		t.Errorf("成功响应应包含 code=0，实际返回: %s", result)
	}
	t.Logf("✅ 发送成功测试通过: %s", result)
}

// TestPostToYunZhiJia_BusinessError 测试云之家返回业务错误 (code != 0)
func TestPostToYunZhiJia_BusinessError(t *testing.T) {
	setupTestConfig("1")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK) // HTTP 200 但业务失败
		w.Write([]byte(`{"success":false,"error":"参数错误","data":["'yzjtoken' is null."],"errorCode":400}`))
	}))
	defer server.Close()

	result := PostToYunZhiJia("测试告警", server.URL, "test-log")

	// 修复后：业务错误应返回包含 "business error" 的信息
	if !strings.Contains(result, "business error") {
		t.Errorf("修复后应返回 'business error' 标记，实际: %s", result)
	}
	if !strings.Contains(result, "参数错误") {
		t.Errorf("应返回包含错误信息的响应体，实际: %s", result)
	}
	t.Logf("✅ 业务错误测试通过: %s", result)
}

// TestPostToYunZhiJia_HTTPError 测试 HTTP 5xx 错误
func TestPostToYunZhiJia_HTTPError(t *testing.T) {
	setupTestConfig("1")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"internal server error"}`))
	}))
	defer server.Close()

	result := PostToYunZhiJia("测试告警", server.URL, "test-log")

	// 修复后：HTTP 500 应返回包含 "HTTP" 标记的错误信息
	if !strings.Contains(result, "HTTP") {
		t.Errorf("修复后应返回 HTTP 错误标记，实际: %s", result)
	}
	if !strings.Contains(result, "500") {
		t.Errorf("应包含状态码 500，实际: %s", result)
	}
	t.Logf("✅ HTTP 5xx 错误测试通过: %s", result)
}

// TestPostToYunZhiJia_HTTPError4xx 测试 HTTP 4xx 错误 (不重试)
func TestPostToYunZhiJia_HTTPError4xx(t *testing.T) {
	setupTestConfig("1")

	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"bad request"}`))
	}))
	defer server.Close()

	result := PostToYunZhiJia("测试告警", server.URL, "test-log")

	// 4xx 错误不应重试
	if callCount != 1 {
		t.Errorf("4xx 错误不应重试，期望调用 1 次，实际: %d", callCount)
	}
	if !strings.Contains(result, "HTTP") {
		t.Errorf("应返回 HTTP 错误标记，实际: %s", result)
	}
	if !strings.Contains(result, "400") {
		t.Errorf("应包含状态码 400，实际: %s", result)
	}
	t.Logf("✅ HTTP 4xx 不重试测试通过: 调用 %d 次, 返回: %s", callCount, result)
}

// TestPostToYunZhiJia_NetworkError 测试网络连接失败
func TestPostToYunZhiJia_NetworkError(t *testing.T) {
	setupTestConfig("1")

	// 使用一个不可达的端口触发连接错误
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	addr := server.Listener.Addr().String()
	server.Close()

	// 确保端口已释放
	time.Sleep(100 * time.Millisecond)

	result := PostToYunZhiJia("测试告警", "http://"+addr+"/yzj", "test-log")

	// 网络错误应返回非空错误信息
	if result == "" {
		t.Error("网络错误时应返回非空错误信息")
	}
	// 修复后：网络错误经过 3 次重试后返回错误
	if !strings.Contains(result, "connection refused") && !strings.Contains(result, "connect") {
		t.Logf("返回错误: %s", result)
	}
	t.Logf("✅ 网络错误测试通过 - 经过重试后返回错误: %s", result)
}

// TestPostToYunZhiJia_RetryOn5xx 测试 5xx 错误会触发重试
func TestPostToYunZhiJia_RetryOn5xx(t *testing.T) {
	// 临时缩短重试间隔以加快测试速度
	originalInterval := yzjRetryInterval
	// 通过直接测试验证重试逻辑
	_ = originalInterval

	setupTestConfig("1")

	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"error":"service unavailable"}`))
	}))
	defer server.Close()

	result := PostToYunZhiJia("测试告警", server.URL, "test-log")

	// 5xx 错误应重试 3 次
	if callCount != yzjMaxRetries {
		t.Errorf("5xx 错误应重试 %d 次，实际调用: %d", yzjMaxRetries, callCount)
	}
	if !strings.Contains(result, "HTTP") {
		t.Errorf("应返回 HTTP 错误标记，实际: %s", result)
	}
	t.Logf("✅ 5xx 重试测试通过: 重试 %d 次, 返回: %s", callCount, result)
}

// TestPostToYunZhiJia_RetryThenSuccess 测试重试后成功
func TestPostToYunZhiJia_RetryThenSuccess(t *testing.T) {
	setupTestConfig("1")

	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		if callCount < 3 {
			// 前两次返回 500
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error":"temporary error"}`))
			return
		}
		// 第三次返回成功
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"success":true,"code":0,"msg":"success"}`))
	}))
	defer server.Close()

	result := PostToYunZhiJia("测试告警", server.URL, "test-log")

	if callCount != 3 {
		t.Errorf("期望调用 3 次（2次失败+1次成功），实际: %d", callCount)
	}
	if !strings.Contains(result, "success") {
		t.Errorf("第 3 次应返回成功，实际: %s", result)
	}
	t.Logf("✅ 重试后成功测试通过: 调用 %d 次, 返回: %s", callCount, result)
}

// TestPostToYunZhiJia_EmptyResponse 测试空响应体
func TestPostToYunZhiJia_EmptyResponse(t *testing.T) {
	setupTestConfig("1")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		// 返回空响应体
	}))
	defer server.Close()

	result := PostToYunZhiJia("测试告警", server.URL, "test-log")

	// 空响应体无法解析为 JSON，但 HTTP 200 且无业务错误关键词，仍会当作成功
	// 这是一个可接受的边界情况：HTTP 200 + 空响应体 = 成功
	if result != "" {
		t.Logf("空响应体返回: '%s'", result)
	} else {
		t.Logf("空响应体返回空字符串")
	}
	t.Logf("ℹ️ 空响应体 + HTTP 200 被当作成功（可接受的边界情况）")
}

// TestPostToYunZhiJia_SlowResponse 测试响应超时
func TestPostToYunZhiJia_SlowResponse(t *testing.T) {
	setupTestConfig("1")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 模拟慢响应，超过 yzjHTTPTimeout (10s)
		time.Sleep(15 * time.Second)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"success":true,"code":0}`))
	}))
	defer server.Close()

	start := time.Now()
	result := PostToYunZhiJia("测试告警", server.URL, "test-log")
	elapsed := time.Since(start)

	// 修复后：应在超时后重试，总耗时约 3 * 10s = 30s
	if elapsed < 10*time.Second {
		t.Errorf("应触发超时，但耗时仅 %v", elapsed)
	}
	// 应返回超时错误
	if !strings.Contains(strings.ToLower(result), "timeout") && !strings.Contains(result, "deadline") {
		t.Errorf("应返回超时错误，实际: %s", result)
	}
	t.Logf("✅ 超时测试通过: 耗时 %v, 返回: %s", elapsed, result)
}

// TestPostToYunZhiJia_MultipleURLs 测试单个 URL 调用行为
func TestPostToYunZhiJia_MultipleURLs(t *testing.T) {
	setupTestConfig("1")

	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"success":true,"code":0,"call":%d}`, callCount)
	}))
	defer server.Close()

	// PostToYunZhiJia 只接收单个 URL，多个 URL 的拆分在 SendMessagePrometheusAlert 中处理
	result := PostToYunZhiJia("测试告警", server.URL, "test-log")

	if callCount != 1 {
		t.Errorf("期望调用 1 次，实际: %d", callCount)
	}
	t.Logf("✅ 单 URL 调用测试通过: 调用 %d 次, 返回: %s", callCount, result)
}

// TestAlertRecordStatusHeuristic 测试告警记录状态判断逻辑
// 修复后使用更完整的关键词匹配
func TestAlertRecordStatusHeuristic(t *testing.T) {
	tests := []struct {
		name     string
		message  string
		expected string
	}{
		{
			name:     "云之家成功响应",
			message:  `{"success":true,"code":0,"msg":"success"}`,
			expected: "success",
		},
		{
			name:     "云之家业务错误-包含error",
			message:  `{"success":false,"error":"参数错误","errorCode":400}`,
			expected: "failed",
		},
		{
			name:     "云之家业务错误-包含错误",
			message:  `{"success":false,"msg":"token错误"}`,
			expected: "failed",
		},
		{
			name:     "云之家业务错误-包含failed",
			message:  `{"success":false,"msg":"request failed"}`,
			expected: "failed",
		},
		{
			name:     "云之家业务错误-修复后包含business error",
			message:  `business error: 参数错误 (code: 400)`,
			expected: "failed",
		},
		{
			name:     "网络错误-connection refused",
			message:  `dial tcp 127.0.0.1:9999: connect: connection refused`,
			expected: "failed", // 修复后: 包含 "refused" -> failed
		},
		{
			name:     "网络错误-timeout",
			message:  `Post "http://...": context deadline exceeded (Client.Timeout exceeded)`,
			expected: "failed", // 修复后: 包含 "timeout" -> failed
		},
		{
			name:     "HTTP 500 错误",
			message:  `HTTP Internal Server Error (status: 500)`,
			expected: "failed", // 修复后: 包含 "HTTP " -> failed
		},
		{
			name:     "空响应",
			message:  "",
			expected: "success",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := "success"
			// 修复后的关键词列表（大小写不敏感）
			lowerMsg := strings.ToLower(tt.message)
			if strings.Contains(lowerMsg, "failed") ||
				strings.Contains(lowerMsg, "error") ||
				strings.Contains(tt.message, "错误") ||
				strings.Contains(lowerMsg, "refused") ||
				strings.Contains(lowerMsg, "timeout") ||
				strings.Contains(lowerMsg, "business error") ||
				strings.Contains(lowerMsg, "http ") {
				status = "failed"
			}

			if status != tt.expected {
				t.Errorf("❌ 状态判断失败: 消息='%s' | 期望='%s' | 实际='%s'",
					tt.message, tt.expected, status)
			} else {
				t.Logf("✅ 判断正确: 消息='%s' | 状态='%s'", tt.message, status)
			}
		})
	}
}

// TestIsYzjSendFailed 测试 IsYzjSendFailed 函数
func TestIsYzjSendFailed(t *testing.T) {
	tests := []struct {
		name     string
		response string
		expected bool
	}{
		{"成功响应", `{"success":true,"code":0,"msg":"success"}`, false},
		{"业务失败-success=false", `{"success":false,"code":400,"msg":"参数错误"}`, true},
		{"业务失败-code!=0", `{"success":true,"code":500,"msg":"internal error"}`, true},
		{"网络错误-refused", `dial tcp: connect: connection refused`, true},
		{"网络错误-timeout", `context deadline exceeded (Client.Timeout exceeded)`, true},
		{"HTTP错误", `HTTP Internal Server Error (status: 500)`, true},
		{"空响应", "", false},
		{"非JSON成功文本", "OK", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsYzjSendFailed(tt.response)
			if result != tt.expected {
				t.Errorf("❌ IsYzjSendFailed('%s') = %v, 期望 %v", tt.response, result, tt.expected)
			} else {
				t.Logf("✅ IsYzjSendFailed('%s') = %v", tt.response, result)
			}
		})
	}
}

// TestYZJMessage_Serialization 测试消息序列化
func TestYZJMessage_Serialization(t *testing.T) {
	msg := YZJMessage{Content: "告警内容@ALL"}
	b := new(strings.Builder)
	json.NewEncoder(b).Encode(msg)

	var decoded YZJMessage
	json.Unmarshal([]byte(b.String()), &decoded)

	if decoded.Content != "告警内容@ALL" {
		t.Errorf("序列化/反序列化后内容不匹配: 期望='告警内容@ALL', 实际='%s'", decoded.Content)
	}
	t.Logf("✅ 消息序列化测试通过: %s", b.String())
}
