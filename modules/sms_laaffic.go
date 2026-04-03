package modules

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/levi380/contrib/helper"

	"github.com/valyala/fasthttp"
)

type laafficResp struct {
	Status  string `json:"status"`
	Reason  string `json:"reason"`
	Success string `json:"success"`
	Fail    string `json:"fail"`
	Array   []struct {
		MsgId   string `json:"msgId"`
		Number  string `json:"number"`
		OrderId string `json:"orderId"`
	} `json:"array"`
}

type laaffic struct {
}

func (that *laaffic) Send(fctx *fasthttp.RequestCtx) ([]byte, error) {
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

	phones := fmt.Sprintf("+%s%s", countryCode, phone)

	// 当前时间戳（秒）
	timestamp := time.Now().Unix()
	timeStr := strconv.FormatInt(timestamp, 10)

	// 计算签名：md5(apiKey + apiSecret + timestamp)
	signStr := conf.Account + conf.Password + timeStr
	hash := md5.Sum([]byte(signStr))
	sign := hex.EncodeToString(hash[:])

	// 准备请求体
	payload := map[string]interface{}{
		"appId":    conf.Sid, // "MFzhJj54"
		"numbers":  phones,
		"content":  content,
		"senderId": "",
		"orderId":  SfGenId(),
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		fmt.Println("JSON 序列化失败:", err)
		return nil, err
	}

	requestURI := fmt.Sprintf("%s", host)
	// 设置请求头
	headers := map[string]string{
		"Content-Type": "application/json;charset=UTF-8",
		"Sign":         sign,
		"Timestamp":    timeStr,
		"Api-Key":      conf.Account,
	}
	respBody, statusCode, err := helper.HttpDoTimeout(jsonData, fasthttp.MethodPost, requestURI, headers, 30*time.Second)
	fmt.Println("laaffic-data err", err, " respBody ", string(respBody), " statusCode ", statusCode, " requestURI ", requestURI)
	if err != nil {
		return nil, fmt.Errorf("请求 HAMS API 失败 (%s): %v", requestURI, err)
	}

	if statusCode != fasthttp.StatusOK {
		return nil, fmt.Errorf("HAMS API 请求失败，HTTP 状态码: %d, 响应: %s", statusCode, string(respBody))
	}

	var result laafficResp
	if err := helper.JsonUnmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析 HAMS 响应失败: %v, 原始响应: %s", err, string(respBody))
	}

	if result.Status != "0" {
		return nil, fmt.Errorf("HAMS API 返回业务错误: Status=%s msg=%s data(%+v)", result.Status, result.Reason, result)
	}

	return nil, nil
}

func (that *laaffic) SendV2(fctx *fasthttp.RequestCtx) ([]byte, error) {
	code := fctx.UserValue("code").(string)
	smsConfig := fctx.UserValue("sms").(SmsDb)
	phone := fctx.UserValue("phone").(string)
	countryCode := fctx.UserValue("country_code").(string)
	args := fctx.UserValue("args").(SendSmsOtpCmdFd)
	var conf hamsDbConf
	if err := helper.JsonUnmarshal([]byte(smsConfig.Config), &conf); err != nil {
		fmt.Printf("laaffic-data : Failed to unmarshal HAMS config: %s\n", smsConfig.Config)
		return nil, fmt.Errorf("解析 HAMS 配置失败: %v", err)
	}

	if conf.Content == "" {
		return nil, fmt.Errorf("HAMS 配置中缺少 Content 模板")
	}

	hosts := DomainGetByReq(fctx)
	txt := "\n" + fmt.Sprintf(`@%s #%s`, hosts, code)
	if len(args.HashCode) > 0 {
		txt = "\n" + fmt.Sprintf(`%s`, args.HashCode)
	}
	content := fmt.Sprintf(conf.Content, code, conf.Expires, txt)

	host := conf.Gateway
	if strings.HasSuffix(host, "/") {
		host = host[:len(host)-1]
	}

	phones := fmt.Sprintf("+%s%s", countryCode, phone)
	// 当前时间戳（秒）
	timestamp := time.Now().Unix()
	timeStr := strconv.FormatInt(timestamp, 10)

	// 计算签名：md5(apiKey + apiSecret + timestamp)
	signStr := conf.Account + conf.Password + timeStr
	hash := md5.Sum([]byte(signStr))
	sign := hex.EncodeToString(hash[:])

	// 准备请求体
	payload := map[string]interface{}{
		"appId":    conf.Sid, // "MFzhJj54"
		"numbers":  phones,
		"content":  content,
		"senderId": "",
		"orderId":  SfGenId(),
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		fmt.Println("JSON 序列化失败:", err)
		return nil, err
	}

	requestURI := fmt.Sprintf("%s", host)
	// 设置请求头
	headers := map[string]string{
		"Content-Type": "application/json;charset=UTF-8",
		"Sign":         sign,
		"Timestamp":    timeStr,
		"Api-Key":      conf.Account,
	}
	respBody, statusCode, err := helper.HttpDoTimeout(jsonData, fasthttp.MethodPost, requestURI, headers, 30*time.Second)
	fmt.Println("laaffic-data err", err, " respBody ", string(respBody), " statusCode ", statusCode, " jsonData ", string(jsonData))
	if err != nil {
		return nil, fmt.Errorf("请求 HAMS API 失败 (%s): %v", requestURI, err)
	}

	if statusCode != fasthttp.StatusOK {
		return nil, fmt.Errorf("HAMS API 请求失败，HTTP 状态码: %d, 响应: %s", statusCode, string(respBody))
	}

	var result laafficResp
	if err := helper.JsonUnmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析 HAMS 响应失败: %v, 原始响应: %s", err, string(respBody))
	}

	if result.Status != "0" {
		return nil, fmt.Errorf("HAMS API 返回业务错误: Status=%s msg=%s data(%+v)", result.Status, result.Reason, result)
	}
	return nil, nil
}
