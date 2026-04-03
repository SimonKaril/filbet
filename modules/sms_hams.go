package modules

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/levi380/contrib/helper"

	"github.com/valyala/fasthttp"
)

type hamsDbConf struct {
	Gateway  string `json:"Gateway"`
	Account  string `json:"Account"`
	Password string `json:"Password"`
	Sid      string `json:"Sid"`
	Content  string `json:"Content"`
	Expires  int64  `json:"Expires"`
}

type hamsResponse struct {
	Status  string `json:"status"`
	Balance int    `json:"balance"`
	List    []struct {
		Mid    string `json:"mid"`
		Mobile string `json:"mobile"`
		Result int    `json:"result"`
	} `json:"list"`
}

type hamsResponseV2 struct {
	Status int    `json:"code"`
	Msg    string `json:"msg"`
	List   struct {
		Mid string `json:"messageId"`
	} `json:"data"`
}
type hams struct {
}

func (that *hams) Send(fctx *fasthttp.RequestCtx) ([]byte, error) {
	code := fctx.UserValue("code").(string)
	smsConfig := fctx.UserValue("sms").(SmsDb)
	phone := fctx.UserValue("phone").(string)
	countryCode := fctx.UserValue("country_code").(string)

	var conf hamsDbConf
	if err := helper.JsonUnmarshal([]byte(smsConfig.Config), &conf); err != nil {
		fmt.Printf("DEBUG: Failed to unmarshal HAMS config: %s\n", smsConfig.Config)
		return nil, fmt.Errorf("解析 HAMS 配置失败: %v", err)
	}

	if conf.Content == "" {
		return nil, fmt.Errorf("HAMS 配置中缺少 Content 模板")
	}
	content := fmt.Sprintf(conf.Content, code, conf.Expires)

	host := conf.Gateway
	if strings.HasSuffix(host, "/") {
		host = host[:len(host)-1]
	}

	number := fmt.Sprintf("%s%s", countryCode, phone)

	params := make(url.Values)
	params.Set("action", "send")
	params.Set("account", conf.Account)
	params.Set("password", conf.Password)
	params.Set("extno", conf.Sid)
	params.Set("rt", "json")
	params.Set("mobile", number)
	params.Set("content", content)

	requestURI := fmt.Sprintf("%s?%s", host, params.Encode())

	headers := map[string]string{
		"Content-Type": "application/json",
	}
	respBody, statusCode, err := helper.HttpDoTimeout(nil, fasthttp.MethodPost, requestURI, headers, 30*time.Second)
	fmt.Println("hams-data err", err, " respBody ", string(respBody), " statusCode ", statusCode, " requestURI ", requestURI)
	if err != nil {
		return nil, fmt.Errorf("请求 HAMS API 失败 (%s): %v", requestURI, err)
	}

	if statusCode != fasthttp.StatusOK {
		return nil, fmt.Errorf("HAMS API 请求失败，HTTP 状态码: %d, 响应: %s", statusCode, string(respBody))
	}

	var result hamsResponse
	if err := helper.JsonUnmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析 HAMS 响应失败: %v, 原始响应: %s", err, string(respBody))
	}

	if result.Status != "0" {
		return nil, fmt.Errorf("HAMS API 返回业务错误: Status=%s", result.Status)
	}
	return nil, nil
}
