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

// LanXinTextMsg 蓝信文本消息体
type LanXinTextMsg struct {
	Content string `json:"content"`
}

// LanXinMsgData 蓝信消息数据
type LanXinMsgData struct {
	Text LanXinTextMsg `json:"text"`
}

// LanXinMessage 蓝信webhook消息请求体
type LanXinMessage struct {
	MsgType string        `json:"msgType"`
	MsgData LanXinMsgData `json:"msgData"`
}

// PostToLanXin 发送蓝信webhook消息
func PostToLanXin(text, Lxurl, logsign string) string {
	open := beego.AppConfig.String("open-lanxin")
	if open != "1" {
		logs.Warn(logsign, "[lanxin] [channel-disabled] LanXin is not enabled in configuration (open-lanxin != 1)")
		return "蓝信接口未配置未开启状态,请先配置open-lanxin为1"
	}

	msg := LanXinMessage{
		MsgType: "text",
		MsgData: LanXinMsgData{
			Text: LanXinTextMsg{
				Content: text,
			},
		},
	}
	b := new(bytes.Buffer)
	json.NewEncoder(b).Encode(msg)
	logs.Info(logsign, "[lanxin] [send-attempt] Target URL:", Lxurl, "| Payload:", b.String())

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
	res, err := client.Post(Lxurl, "application/json", b)
	if err != nil {
		logs.Error(logsign, "[lanxin] [send-failed] Target URL:", Lxurl, "| Error:", err.Error())
		return err.Error()
	}
	defer res.Body.Close()
	result, err := ioutil.ReadAll(res.Body)
	if err != nil {
		logs.Error(logsign, "[lanxin] [read-response-failed] Target URL:", Lxurl, "| Error:", err.Error())
		return err.Error()
	}
	models.AlertToCounter.WithLabelValues("lanxin").Add(1)
	ChartsJson.LanXin += 1
	logs.Info(logsign, "[lanxin] [send-success] Target URL:", Lxurl, "| Response:", string(result))
	return string(result)
}

var _ = strings.TrimSpace
