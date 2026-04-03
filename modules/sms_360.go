package modules

import (
	"fmt"
	"time"

	"github.com/levi380/contrib/helper"

	"github.com/valyala/fasthttp"
)

type m360DbConf struct {
	Gateway       string `json:"Gateway"`
	AppKey        string `json:"AppKey"`
	AppSecret     string `json:"AppSecret"`
	ShortcodeMask string `json:"ShortcodeMask"`
	Content       string `json:"Content"`
	Expires       int64  `json:"Expires"`
}

type m360 struct {
}

type m360Req struct {
	AppKey        string `json:"app_key"`
	AppSecret     string `json:"app_secret"`
	Msisdn        string `json:"msisdn"`
	Content       string `json:"content"`
	ShortcodeMask string `json:"shortcode_mask"`
}

type m360Resp struct {
	Code      int    `json:"code"`
	Name      string `json:"name"`
	Timestamp string `json:"timestamp"`
	Msgcount  int    `json:"msgcount"`
	TelcoId   int    `json:"telco_id"`
	MessageId string `json:"messageId"`
	Message   string `json:"message"`
}

func (that *m360) Send(fctx *fasthttp.RequestCtx) ([]byte, error) {
	code := fctx.UserValue("code").(string)
	smsConfig := fctx.UserValue("sms").(SmsDb)
	phone := fctx.UserValue("phone").(string)
	countryCode := fctx.UserValue("country_code").(string)

	var conf m360DbConf
	fmt.Println("Send-data ", smsConfig.Config)
	if err := helper.JsonUnmarshal([]byte(smsConfig.Config), &conf); err != nil {
		return nil, fmt.Errorf("解析 m360 配置失败: %v", err)
	}

	if conf.Content == "" {
		return nil, fmt.Errorf("M360 配置中缺少 Content 模板")
	}
	content := fmt.Sprintf(conf.Content, code, conf.Expires)

	// 直接在这里实现发送逻辑，不再调用单独的send方法
	reqData := m360Req{
		AppKey:        conf.AppKey,
		AppSecret:     conf.AppSecret,
		ShortcodeMask: conf.ShortcodeMask,
		Msisdn:        fmt.Sprintf("%s%s", countryCode, phone),
		Content:       content,
	}

	jsonData, err := helper.JsonMarshal(reqData)
	if err != nil {
		return nil, fmt.Errorf("序列化 M360 请求数据失败: %v", err)
	}

	headers := map[string]string{
		"Content-Type": "application/json",
	}

	respBody, statusCode, err := helper.HttpDoTimeout(jsonData, fasthttp.MethodPost, conf.Gateway, headers, 30*time.Second)

	if err != nil {
		return nil, fmt.Errorf("请求 M360 API 失败 (%s): %v", conf.Gateway, err)
	}

	if statusCode != fasthttp.StatusOK && statusCode != fasthttp.StatusCreated {
		return nil, fmt.Errorf("M360 API 请求失败，HTTP 状态码: %d, 响应: %s", statusCode, string(respBody))
	}

	var result m360Resp
	if err := helper.JsonUnmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析 M360 响应失败: %v, 原始响应: %s", err, string(respBody))
	}

	if result.Code != fasthttp.StatusCreated {
		return nil, fmt.Errorf("M360 API 返回业务错误: Code=%d, Message=%s", result.Code, result.Message)
	}

	return nil, nil
}

func (that *m360) SendV2(fctx *fasthttp.RequestCtx) ([]byte, error) {
	code := fctx.UserValue("code").(string)
	smsConfig := fctx.UserValue("sms").(SmsDb)
	phone := fctx.UserValue("phone").(string)
	countryCode := fctx.UserValue("country_code").(string)
	args := fctx.UserValue("args").(SendSmsOtpCmdFd)

	var conf m360DbConf
	fmt.Println("Send-data ", smsConfig.Config)
	if err := helper.JsonUnmarshal([]byte(smsConfig.Config), &conf); err != nil {
		return nil, fmt.Errorf("解析 m360 配置失败: %v", err)
	}

	if conf.Content == "" {
		return nil, fmt.Errorf("M360 配置中缺少 Content 模板")
	}
	hosts := DomainGetByReq(fctx)
	content := fmt.Sprintf(conf.Content, code, conf.Expires)
	if len(args.HashCode) > 0 {
		content += "\n" + args.HashCode
	} else {
		content += "\n" + fmt.Sprintf(`@%s #%s`, hosts, code)
	}
	// 直接在这里实现发送逻辑，不再调用单独的send方法
	reqData := m360Req{
		AppKey:        conf.AppKey,
		AppSecret:     conf.AppSecret,
		ShortcodeMask: conf.ShortcodeMask,
		Msisdn:        fmt.Sprintf("%s%s", countryCode, phone),
		Content:       content,
	}

	jsonData, err := helper.JsonMarshal(reqData)
	if err != nil {
		return nil, fmt.Errorf("序列化 M360 请求数据失败: %v", err)
	}

	headers := map[string]string{
		"Content-Type": "application/json",
	}

	respBody, statusCode, err := helper.HttpDoTimeout(jsonData, fasthttp.MethodPost, conf.Gateway, headers, 30*time.Second)

	if err != nil {
		return nil, fmt.Errorf("请求 M360 API 失败 (%s): %v", conf.Gateway, err)
	}

	if statusCode != fasthttp.StatusOK && statusCode != fasthttp.StatusCreated {
		return nil, fmt.Errorf("M360 API 请求失败，HTTP 状态码: %d, 响应: %s", statusCode, string(respBody))
	}

	var result m360Resp
	if err := helper.JsonUnmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析 M360 响应失败: %v, 原始响应: %s", err, string(respBody))
	}

	if result.Code != fasthttp.StatusCreated {
		return nil, fmt.Errorf("M360 API 返回业务错误: Code=%d, Message=%s", result.Code, result.Message)
	}

	return nil, nil
}
