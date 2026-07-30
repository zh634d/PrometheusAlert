package controllers

import (
	"PrometheusAlert/models"
	"bytes"
	"crypto/tls"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/logs"
)

type YZJMessage struct {
	Content string `json:"content"`
}

func PostToYunZhiJia(text, Yzjurl, logsign string) string {
	open := beego.AppConfig.String("open-yunzhijia")
	if open != "1" {
		logs.Warn(logsign, "[yunzhijia] [channel-disabled] YunZhiJia is not enabled in configuration (open-yunzhijia != 1)")
		return "云之家接口未配置未开启状态,请先配置open-yunzhijia为1"
	}

	SendContent := text
	u := YZJMessage{
		Content: SendContent,
	}
	b := new(bytes.Buffer)
	json.NewEncoder(b).Encode(u)
	logs.Info(logsign, "[yunzhijia] [send-attempt] Target URL:", Yzjurl, "| Payload:", b.String())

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
	client := &http.Client{Transport: tr}
	res, err := client.Post(Yzjurl, "application/json", b)
	if err != nil {
		logs.Error(logsign, "[yunzhijia] [send-failed] Target URL:", Yzjurl, "| Error:", err.Error())
		return err.Error()
	}
	defer res.Body.Close()
	result, err := ioutil.ReadAll(res.Body)
	if err != nil {
		logs.Error(logsign, "[yunzhijia] [read-response-failed] Target URL:", Yzjurl, "| Error:", err.Error())
		return err.Error()
	}
	models.AlertToCounter.WithLabelValues("yunzhijia").Add(1)
	ChartsJson.YunZhiJia += 1
	logs.Info(logsign, "[yunzhijia] [send-success] Target URL:", Yzjurl, "| Response:", string(result))
	return string(result)
}

var _ = strings.TrimSpace
