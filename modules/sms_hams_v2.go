package modules

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/levi380/contrib/helper"

	"github.com/valyala/fasthttp"
)

type hamsV2 struct {
}

func (that *hamsV2) Send(fctx *fasthttp.RequestCtx) ([]byte, error) {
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
	// 1. 定义原始参数
	account := conf.Account
	extno := conf.Sid
	nonce := helper.GenId()
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	password := conf.Password
	params := make(url.Values)
	params.Set("account", conf.Account)
	params.Set("mobile", phones)
	params.Set("content", content)
	params.Set("extno", conf.Sid)
	params.Set("password", conf.Password)
	params.Set("nonce", nonce)
	params.Set("ts", ts)
	// 2. 构造待签名字符串 (message)
	// 格式: "ais:" + account + phones + content + extno + nonce + ts
	message := "ais:" + account + phones + content + extno + nonce + ts
	fmt.Println("待签名字符串:", message)
	// 3. 使用 HMAC SHA256 算法签名
	key := []byte(password)
	h := hmac.New(sha256.New, key)
	h.Write([]byte(message))
	shaSum := h.Sum(nil)
	params.Set("aistk", base64.StdEncoding.EncodeToString(shaSum))
	requestURI := fmt.Sprintf("%s", host)
	headers := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
	respBody, statusCode, err := helper.HttpDoTimeout([]byte(params.Encode()), fasthttp.MethodPost, requestURI, headers, 30*time.Second)
	fmt.Println("hams-dataV2 err", err, " respBody ", string(respBody), " statusCode ", statusCode, " requestURI ", requestURI+"?", params.Encode())
	if err != nil {
		return nil, fmt.Errorf("请求 HAMS API 失败 (%s): %v", requestURI, err)
	}

	if statusCode != fasthttp.StatusOK {
		return nil, fmt.Errorf("HAMS API 请求失败，HTTP 状态码: %d, 响应: %s", statusCode, string(respBody))
	}

	var result hamsResponseV2
	if err := helper.JsonUnmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析 HAMS 响应失败: %v, 原始响应: %s", err, string(respBody))
	}

	if result.Status != 200 {
		return nil, fmt.Errorf("HAMS API 返回业务错误: Status=%s", result.Status)
	}

	return nil, nil
}

func (that *hamsV2) SendV2(fctx *fasthttp.RequestCtx) ([]byte, error) {
	code := fctx.UserValue("code").(string)
	smsConfig := fctx.UserValue("sms").(SmsDb)
	phone := fctx.UserValue("phone").(string)
	countryCode := fctx.UserValue("country_code").(string)
	args := fctx.UserValue("args").(SendSmsOtpCmdFd)
	var conf hamsDbConf
	if err := helper.JsonUnmarshal([]byte(smsConfig.Config), &conf); err != nil {
		fmt.Printf("DEBUG: Failed to unmarshal HAMS config: %s\n", smsConfig.Config)
		return nil, fmt.Errorf("解析 HAMS 配置失败: %v", err)
	}

	if conf.Content == "" {
		return nil, fmt.Errorf("HAMS 配置中缺少 Content 模板")
	}
	hosts := DomainGetByReq(fctx)
	content := fmt.Sprintf(conf.Content, code, conf.Expires)
	if len(args.HashCode) > 0 {
		content += "\n" + args.HashCode
	} else {
		content += "\n" + fmt.Sprintf(`@%s #%s`, hosts, code)
	}
	host := conf.Gateway
	if strings.HasSuffix(host, "/") {
		host = host[:len(host)-1]
	}

	phones := fmt.Sprintf("+%s%s", countryCode, phone)
	// 1. 定义原始参数
	account := conf.Account
	extno := conf.Sid
	nonce := helper.GenId()
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	password := conf.Password
	params := make(url.Values)
	params.Set("account", conf.Account)
	params.Set("mobile", phones)
	params.Set("content", content)
	params.Set("extno", conf.Sid)
	params.Set("password", conf.Password)
	params.Set("nonce", nonce)
	params.Set("ts", ts)
	// 2. 构造待签名字符串 (message)
	// 格式: "ais:" + account + phones + content + extno + nonce + ts
	message := "ais:" + account + phones + content + extno + nonce + ts
	fmt.Println("待签名字符串:", message)
	// 3. 使用 HMAC SHA256 算法签名
	key := []byte(password)
	h := hmac.New(sha256.New, key)
	h.Write([]byte(message))
	shaSum := h.Sum(nil)
	params.Set("aistk", base64.StdEncoding.EncodeToString(shaSum))
	requestURI := fmt.Sprintf("%s", host)
	headers := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
	respBody, statusCode, err := helper.HttpDoTimeout([]byte(params.Encode()), fasthttp.MethodPost, requestURI, headers, 30*time.Second)
	fmt.Println("hams-dataV2 err", err, " respBody ", string(respBody), " statusCode ", statusCode, " requestURI ", requestURI+"?", params.Encode())
	if err != nil {
		return nil, fmt.Errorf("请求 HAMS API 失败 (%s): %v", requestURI, err)
	}

	if statusCode != fasthttp.StatusOK {
		return nil, fmt.Errorf("HAMS API 请求失败，HTTP 状态码: %d, 响应: %s", statusCode, string(respBody))
	}

	var result hamsResponseV2
	if err := helper.JsonUnmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析 HAMS 响应失败: %v, 原始响应: %s", err, string(respBody))
	}

	if result.Status != 200 {
		return nil, fmt.Errorf("HAMS API 返回业务错误: Status=%s", result.Status)
	}

	return nil, nil
}
