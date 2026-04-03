package modules

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/levi380/contrib/helper"
	"github.com/valyala/fasthttp"
)

// NDRP API配置
const (
	ndrpAPIBaseURL  = "https://ndrpapi.pagcor.ph/_gotech_69q7rf"
	ndrpAPIAction   = "POST"
	ndrpAPIEndpoint = "/api/getall"
	ndrpSignKey     = "HFDAHJWD3XJ98QYB"
	ndrpAESKey      = "PZAZHLKCFLSEWUSU"
)

// NDRP API请求结构
type NDRPRequest struct {
	MemberID   string `json:"memberId"`
	SearchData string `json:"searchData"`
}

// NDRP API响应结构
type NDRPResponse struct {
	ReturnCode    int      `json:"returnCode"`
	ReturnMessage string   `json:"returnMessage"`
	Data          NDRPData `json:"data"`
}

// NDRP API响应数据结构
type NDRPData struct {
	TotalNumberOfRecords int              `json:"totalNumberOfRecords"`
	NumberOfGelRecords   int              `json:"numberOfGelRecords"`
	NumberOfGuestRecords int              `json:"numberOfGuestRecords"`
	NumberOfGovtRecords  int              `json:"numberOfGovtRecords"`
	GetAllResultDos      []NDRPResultItem `json:"getAllResultDtos"`
}

// NDRP API结果项结构
type NDRPResultItem struct {
	FirstName  string `json:"firstName"`
	MiddleName string `json:"middleName"`
	LastName   string `json:"lastName"`
	BirthDate  string `json:"birthDate"`
	Source     string `json:"source"`
	PhotoPath  string `json:"photoPath"`
}

// 检查用户是否在黑名单中
func CheckNDRPBlacklist(fctx *fasthttp.RequestCtx, firstName, middleName, lastName, birthday string) (bool, error) {
	// 组合搜索数据
	searchData := fmt.Sprintf("%s %s %s", firstName, middleName, lastName)
	// 初始化AES加密工具
	aes256 := &AES256{}
	// 加密搜索数据
	encryptedSearchData, err := aes256.Encrypt(searchData, ndrpAESKey)
	if err != nil {
		return false, fmt.Errorf("加密搜索数据失败: %w", err)
	}

	// 构建请求体
	requestBody := NDRPRequest{
		MemberID:   ndrpSignKey,
		SearchData: encryptedSearchData,
	}

	fmt.Println("请求数据:", encryptedSearchData)

	// 序列化请求体
	requestBodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		return false, fmt.Errorf("序列化请求体失败: %w", err)
	}

	// 设置请求头
	headers := map[string]string{
		"AESKey":       ndrpAESKey,
		"Signkey":      ndrpSignKey,
		"Content-Type": "application/json",
	}

	// 发送请求
	respBody, statusCode, err := helper.HttpDoTimeout(requestBodyBytes, ndrpAPIAction, ndrpAPIBaseURL+ndrpAPIEndpoint, headers, 10*time.Second)
	if err != nil {
		return false, fmt.Errorf("发送请求失败: %w", err)
	}
	time.Sleep(time.Millisecond * 500) //接口限频
	// 检查响应状态
	if statusCode != fasthttp.StatusOK {
		fmt.Println("请求参数:", headers, requestBody)
		fmt.Println("API返回非成功状态:", statusCode, string(respBody))
		return false, fmt.Errorf("API返回非成功状态: %d", statusCode)
	}

	// 解析响应
	var ndrpResponse NDRPResponse
	err = json.Unmarshal(respBody, &ndrpResponse)
	if err != nil {
		return false, fmt.Errorf("解析响应失败: %w", err)
	}

	// 检查返回码
	if ndrpResponse.ReturnCode != 200 {
		return false, fmt.Errorf("API返回错误: %s", ndrpResponse.ReturnMessage)
	}

	fmt.Println("响应内容：", string(respBody))

	// 检查是否有匹配记录
	isSame := false
	for _, item := range ndrpResponse.Data.GetAllResultDos {

		// 检查姓名和生日是否匹配（处理不同日期格式和空格）
		trimmedFirstName := strings.TrimSpace(strings.ToLower(item.FirstName))
		trimmedMiddleName := strings.TrimSpace(strings.ToLower(item.MiddleName))
		trimmedLastName := strings.TrimSpace(strings.ToLower(item.LastName))
		inputFirstName := strings.TrimSpace(strings.ToLower(firstName))
		inputMiddleName := strings.TrimSpace(strings.ToLower(middleName))
		inputLastName := strings.TrimSpace(strings.ToLower(lastName))

		fmt.Printf("比较姓名: API返回=[%s,%s,%s], 输入=[%s,%s,%s], 日期: API返回=[%s], 输入=[%s]\n",
			item.FirstName, item.MiddleName, item.LastName,
			firstName, middleName, lastName,
			item.BirthDate, birthday)

		if trimmedFirstName == inputFirstName &&
			trimmedMiddleName == inputMiddleName &&
			trimmedLastName == inputLastName &&
			isDateMatch(item.BirthDate, birthday) {
			isSame = true
		}
	}
	fmt.Println("比对结果：", isSame)
	return isSame, nil
}

// isDateMatch 比较两个可能不同格式的日期字符串是否表示同一日期
func isDateMatch(date1, date2 string) bool {
	if date1 == date2 {
		return true
	}

	// 常见日期格式
	formats := []string{
		"01-02-2006", // MM-DD-YYYY 格式，如 "05-31-1990"
		"2006-01-02", // YYYY-MM-DD 格式，如 "1990-05-31"
		"01/02/2006", // MM/DD/YYYY 格式
		"02-01-2006", // DD-MM-YYYY 格式
		"02/01/2006", // DD/MM/YYYY 格式
	}

	// 尝试解析第一个日期
	var parsedDate1 time.Time
	var err1 error
	for _, format := range formats {
		parsedDate1, err1 = time.Parse(format, date1)
		if err1 == nil {
			break
		}
	}
	if err1 != nil {
		return false // 无法解析第一个日期
	}

	// 尝试解析第二个日期
	var parsedDate2 time.Time
	var err2 error
	for _, format := range formats {
		parsedDate2, err2 = time.Parse(format, date2)
		if err2 == nil {
			break
		}
	}
	if err2 != nil {
		return false // 无法解析第二个日期
	}

	// 比较日期部分（忽略时间）
	return parsedDate1.Year() == parsedDate2.Year() &&
		parsedDate1.Month() == parsedDate2.Month() &&
		parsedDate1.Day() == parsedDate2.Day()
}
