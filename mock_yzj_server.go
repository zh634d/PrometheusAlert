// 云之家 Mock 服务器 - 模拟云之家 Webhook 接口
// 运行: go run mock_yzj_server.go
// 测试告警通道是否正常工作
package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"
)

type MockResponse struct {
	ErrCode int    `json:"errCode"`
	ErrMsg  string `json:"errMsg"`
}

type FailResponse struct {
	ErrCode int    `json:"errCode"`
	ErrMsg  string `json:"errMsg"`
}

func main() {
	http.HandleFunc("/yzj-webhook", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		body, err := ioutil.ReadAll(r.Body)
		if err != nil {
			fmt.Printf("[MOCK] 读取请求体失败: %v\n", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		var msg map[string]interface{}
		json.Unmarshal(body, &msg)
		fmt.Printf("[MOCK] 收到云之家 Webhook 请求\n")
		fmt.Printf("[MOCK] Content-Type: %s\n", r.Header.Get("Content-Type"))
		fmt.Printf("[MOCK] 请求体: %s\n", string(body))
		fmt.Printf("[MOCK] 消息内容: %v\n", msg["content"])
		fmt.Printf("[MOCK] 时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
		fmt.Println("----------------------------------------")

		// 返回成功响应 (模拟云之家 errCode=0)
		resp := MockResponse{
			ErrCode: 0,
			ErrMsg:  "success",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	// 失败模拟端点 - 返回 errCode != 0
	http.HandleFunc("/yzj-webhook-fail", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body, _ := ioutil.ReadAll(r.Body)
		defer r.Body.Close()
		fmt.Printf("[MOCK] 收到请求(模拟失败): %s\n", string(body))

		resp := FailResponse{
			ErrCode: 1001,
			ErrMsg:  "invalid webhook url",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(resp)
	})

	// 健康检查
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "ok")
	})

	addr := ":9999"
	fmt.Printf("╔══════════════════════════════════════╗\n")
	fmt.Printf("║   云之家 Mock 服务器已启动           ║\n")
	fmt.Printf("║   监听地址: http://127.0.0.1%s      ║\n", addr)
	fmt.Printf("║   Webhook:  POST /yzj-webhook        ║\n")
	fmt.Printf("║   失败模拟: POST /yzj-webhook-fail   ║\n")
	fmt.Printf("║   健康检查: GET  /health              ║\n")
	fmt.Printf("╚══════════════════════════════════════╝\n\n")
	fmt.Printf("[MOCK] 等待请求中...\n")
	if err := http.ListenAndServe(addr, nil); err != nil {
		fmt.Printf("[MOCK] 服务器启动失败: %v\n", err)
	}
}
