package platform

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/levi380/contrib/helper"
	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

/*

1.reserve == 40  bet_amount == 40
2.debit_reserve == 10  valid_bet_amount = 10
3.debit_reserve == 20  valid_bet_amount = 20
4.commit_reserve == unused_amount = 10  valid_bet_amount = 30
5.
*/
// 固定游戏
var (
	btiGameId string = "202602251654"
)

type single_bti_t struct{}

func (single_bti_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_bti_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

func (single_bti_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	gameCode := args["gamecode"]
	config, curNode := utils.GetPlatConfig(args["uid"], "bti", gameCode)

	if config.BTI.SportsbookURL == "" {
		ctx.Logger().Printf("BTI.Launch.ERR sportsbook_url not configured")
		return "", errors.New("bti platform not configured")
	}

	phone := args["phone"]
	operatorToken := utils.GenSpecialVenuePlayerId(curNode, "A", phone)

	launchURL := config.BTI.SportsbookURL + "/?operatorToken=" + operatorToken
	ctx.Logger().Printf("BTI.Launch curNode=%d, launchURL=%s", curNode, launchURL)
	return launchURL, nil
}

func BTIWriteResponse(ctx *fasthttp.RequestCtx, action string, resp BTIBodyResponse) {
	body := resp.Body()
	ctx.Logger().Printf("BTI.%s.path=%s reqQuery=%s  resp=%s\n",
		action, string(ctx.Path()), string(ctx.QueryArgs().QueryString()), body)
	ctx.Response.Header.Set("Content-Type", "text/plain; charset=UTF-8")
	ctx.SetBodyString(body)
	utils.PushCallbackLog(ctx, "BTI", body)
}

// BTIRefreshBalance JS端调用刷新余额
// GET /api/js/refresh?token=xxx
// 返回: {"status":"success","balance":"100.00"} 或 {"status":"failure","balance":"0"}
func BTIRefreshBalance(ctx *fasthttp.RequestCtx) BTIRefreshBalanceResp {
	resp := BTIRefreshBalanceResp{
		Status:  "failure",
		Balance: "0",
	}

	token := strings.TrimSpace(string(ctx.QueryArgs().Peek("token")))
	if token == "" {
		ctx.Logger().Printf("BTI.RefreshBalance.error: token required\n")
		return resp
	}

	playerID := utils.ParseSpecialPlayerId(token, "A")
	if strings.TrimSpace(playerID) == "" {
		ctx.Logger().Printf("BTI.RefreshBalance.error: invalid token\n")
		return resp
	}

	//兼容如果是uid 则判定是否纯数字，如果不是返回错误
	if !strings.HasPrefix(playerID, "filbet_") && !strings.HasPrefix(playerID, "rtg_") && len(playerID) > 11 {
		_, err := strconv.ParseUint(playerID, 10, 64)
		if err != nil {
			ctx.Logger().Printf("BTI.RefreshBalance.error: token invalid\n")
			return resp
		}
	}

	mb, err := utils.MemberFindOne(playerID)
	if err != nil {
		ctx.Logger().Printf("BTI.RefreshBalance.MemberFindOne.error: %v\n", err)
		return resp
	}

	if mb.State != 0 {
		ctx.Logger().Printf("BTI.RefreshBalance.error: user restricted, uid=%s\n", mb.Uid)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		ctx.Logger().Printf("BTI.RefreshBalance.MemberBalance.error: %v\n", err)
		return resp
	}

	resp.Status = "success"
	resp.Balance = balance.Truncate(2).StringFixed(2)
	return resp
}

func BTIValidateToken(ctx *fasthttp.RequestCtx) BTIValidateTokenResp {
	resp := BTINewValidateTokenResp()

	// 3.2 文档: GET .../ValidateToken?auth_token=[token]
	authToken := strings.TrimSpace(string(ctx.QueryArgs().Peek("auth_token")))

	if authToken == "" {
		resp.ErrorCode = BTIErrorCodeTokenNotValid
		resp.ErrorMessage = "auth_token required"
		return resp
	}

	playerID := utils.ParseSpecialPlayerId(authToken, "A")
	if strings.TrimSpace(playerID) == "" {
		resp.ErrorCode = BTIErrorCodeTokenNotValid
		resp.ErrorMessage = "token invalid"
		return resp
	}

	//兼容如果是uid 则判定是否纯数字，如果不是返回错误
	if !strings.HasPrefix(playerID, "filbet_") && !strings.HasPrefix(playerID, "rtg_") && len(playerID) > 11 {
		_, err := strconv.ParseUint(playerID, 10, 64)
		if err != nil {
			resp.ErrorCode = BTIErrorCodeTokenNotValid
			resp.ErrorMessage = "token invalid"
			return resp
		}
	}

	mb, err := utils.MemberFindOne(playerID)
	if err != nil {
		resp.ErrorCode = BTIErrorCodeTokenNotValid
		resp.ErrorMessage = "Invalid token"
		return resp
	}
	if mb.State != 0 {
		resp.ErrorCode = BTIErrorCodeRestricted
		resp.ErrorMessage = "restricted customer"
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.ErrorCode = BTIErrorCodeInternal
		resp.ErrorMessage = "system error"
		resp.CustID = authToken
		resp.CustLogin = authToken
		resp.CurrencyCode = "PHP"
		resp.City = ""
		resp.Country = btiCountryCode(mb)
		return resp
	}

	resp.Balance = balance
	resp.CustID = authToken
	resp.CustLogin = authToken
	resp.CurrencyCode = "PHP"
	resp.City = "PH"
	resp.Country = btiCountryCode(mb)
	return resp
}

func BTIReserve(ctx *fasthttp.RequestCtx) BTIReserveResp {
	resp := BTINewReserveResp()
	resp.TrxID = helper.GenId()
	resp.ErrorMessage = "No Error"
	const method = "BTIReserve"

	var (
		err    error
		qReq   BTIReserveQueryReq
		xReq   BTIReserveXMLReq
		uid    string
		custID string

		reserveID  string
		amountRaw  string
		purchaseID string
	)

	qReq, err = btiParseQuery[BTIReserveQueryReq](ctx)
	qReqRaw, _ := json.Marshal(qReq)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, nil, "parse query failed: %v", err)
		resp.ErrorCode = BTIErrorCodeWrongRequest
		resp.ErrorMessage = "wrong request"
		return resp
	}
	xReq, err = btiParseXML[BTIReserveXMLReq](ctx)
	xReqRaw, _ := json.Marshal(xReq)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, "", "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "parse xml failed: %v", err)
		resp.ErrorCode = BTIErrorCodeWrongRequest
		resp.ErrorMessage = "wrong request"
		return resp
	}

	custID = btiFirstNonEmptyValues(qReq.CustID)
	reserveID = btiFirstNonEmptyValues(qReq.ReserveID)
	amountRaw = btiFirstNonEmptyValues(qReq.Amount)
	if len(xReq.Bets) > 0 {
		purchaseID = strings.TrimSpace(xReq.Bets[0].PurchaseBetID)
	}

	if custID == "" || reserveID == "" || amountRaw == "" {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, "", "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "missing required fields")
		resp.ErrorCode = BTIErrorCodeWrongRequest
		resp.ErrorMessage = "wrong request"
		return resp
	}

	curPlayerId := utils.ParseSpecialPlayerId(custID, "A")
	playerID := strings.TrimSpace(curPlayerId)
	if playerID == "" {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, "", "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "parse player id empty")
		resp.ErrorCode = BTIErrorCodeNoExistingSession
		resp.ErrorMessage = "no existing session"
		return resp
	}

	//兼容如果是uid 则判定是否纯数字，如果不是返回错误
	if !strings.HasPrefix(playerID, "filbet_") && !strings.HasPrefix(playerID, "rtg_") && len(playerID) > 11 {
		_, err := strconv.ParseUint(playerID, 10, 64)
		if err != nil {
			resp.ErrorCode = BTIErrorCodeCustomerNotFound
			resp.ErrorMessage = "non-existent_Customer"
			return resp
		}
	}

	mb, err := utils.MemberFindOne(playerID)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, "", "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "member not found: playerID=%s err=%v", playerID, err)
		resp.ErrorCode = BTIErrorCodeCustomerNotFound
		resp.ErrorMessage = "non-existent_Customer"
		return resp
	}
	if mb.State != 0 {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "member restricted: state=%d", mb.State)
		resp.ErrorCode = BTIErrorCodeRestricted
		resp.ErrorMessage = "restricted customer"
		return resp
	}
	uid = mb.Uid

	amountRaw = strings.ReplaceAll(amountRaw, ",", "")
	amount, err := decimal.NewFromString(amountRaw)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "parse amount failed: %v", err)
		resp.ErrorCode = BTIErrorCodeWrongRequest
		resp.ErrorMessage = "wrong request"
		return resp
	}
	if amount.IsNegative() {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "amount is negative")
		resp.ErrorCode = BTIErrorCodeWrongRequest
		resp.ErrorMessage = "wrong request"
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "query balance failed: %v", err)
		resp.ErrorCode = BTIErrorCodeGeneralError
		resp.ErrorMessage = "general error"
		return resp
	}
	resp.Balance = balance

	// 幂等：同一个 reserve_id 必须回第一次成功结果。
	trans, findErr := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, reserveID, "", "", 2)
	if findErr == nil {
		utils.ReqInfoF(ctx, "bti", method, btiLogArgs(custID, reserveID, uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "idempotent hit, trans_id=%s", trans.Id)
		resp.TrxID = trans.Id
		if afterAmount, parseErr := decimal.NewFromString(strings.TrimSpace(trans.AfterAmount)); parseErr == nil {
			resp.Balance = afterAmount
		}
		resp.ErrorCode = BTIErrorCodeSuccess
		return resp
	}
	if !errors.Is(findErr, sql.ErrNoRows) {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "find reserve trans failed: %v", findErr)
		resp.ErrorCode = BTIErrorCodeGeneralError
		resp.ErrorMessage = "general error"
		return resp
	}

	if amount.GreaterThan(decimal.Zero) && balance.LessThan(amount) {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "insufficient funds: balance=%s amount=%s", balance.String(), amount.String())
		resp.ErrorCode = BTIErrorCodeInsufficientFunds
		resp.ErrorMessage = "insufficient funds"
		return resp
	}

	//获取游戏信息
	game, err := utils.CacheGameFindOne("bti", btiGameId)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "cache game failed: %v", err)
		resp.ErrorCode = BTIErrorCodeGeneralError
		resp.ErrorMessage = "general error"
		return resp
	}

	record := utils.SportsReserveRecord{
		BillNoHash:      utils.Xxhash(reserveID, 0),
		Uid:             uid,
		BillNo:          reserveID,
		PlatformBillNo:  purchaseID,
		PlatformName:    "bti",
		PlayerName:      custID,
		Phone:           mb.Phone,
		ReqID:           "",
		Step:            utils.BTIReserveStepReserve,
		Amount:          amount.String(),
		Balance:         balance.Truncate(2).StringFixed(2),
		TrxID:           "",
		QReq:            string(qReqRaw),
		XmlReq:          string(xReqRaw),
		CreatedAt:       utils.UTCUnixMilli(ctx),
		UpdatedAt:       utils.UTCUnixMilli(ctx),
		SelectionID:     "",
		SelectionBody:   "{}",
		SelectionStatus: "",
		SelectionSeq:    "",
	}

	//写入父单信息
	if err := utils.SportsReserveInsertParent(record); err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "insert parent failed: %v", err)
		resp.ErrorCode = BTIErrorCodeGeneralError
		resp.ErrorMessage = "general error"
		fmt.Println("BTIReserve.SportsReserveInsertParent.ERR", err)
		return resp
	}

	//写入子单信息
	if err := utils.SportsReserveInsertLines(record, btiSportsReserveLinesFromReserveXML(xReq)); err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "insert lines failed: %v", err)
		resp.ErrorCode = BTIErrorCodeGeneralError
		resp.ErrorMessage = "general error"
		fmt.Println("BTIReserve.SportsReserveInsertLines.ERR", err)
		return resp
	}

	ts := time.Now()
	transArg := utils.TransactionArg{
		BillNo:      reserveID,
		OperationNo: "",
		PlatformID:  game.PlatformId,
		Amount:      amount,
		CreatedAt:   utils.UTCUnixMilli(ctx),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(game),
		Provider:    "bti",
		CashType:    modules.TransactionBet,
	}
	_, err = utils.TransactionSub(mb, transArg)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			if trans, e := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, reserveID, "", "", 2); e == nil {
				utils.ReqInfoF(ctx, "bti", method, btiLogArgs(custID, reserveID, uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "duplicate bet transaction, use existing trans_id=%s", trans.Id)
				resp.TrxID = reserveID
				if afterAmount, parseErr := decimal.NewFromString(strings.TrimSpace(trans.AfterAmount)); parseErr == nil {
					resp.Balance = afterAmount
				}
				resp.ErrorCode = BTIErrorCodeSuccess
				return resp
			}
			utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "duplicate bet map but query existing trans failed")
			return resp
		}
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "transaction sub failed: %v", err)
		resp.ErrorCode = BTIErrorCodeGeneralError
		resp.ErrorMessage = "general error"
		return resp
	}

	//推送注单
	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(reserveID, 0),
		BillNo:         reserveID,
		RoundId:        purchaseID,
		PlatformBillNo: reserveID,
		PlatformId:     game.PlatformId,
		PlatformName:   "bti",
		PlayerName:     custID,
		Detail:         "[]",
		GameName:       game.EnName,
		GameCode:       btiGameId,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      ts.UnixMilli(),
		UpdatedAt:      ts.UnixMilli(),
		GameClass:      game.GameType,
		BetAmount:      amount.String(),
		ValidBetAmount: amount.String(),
		NetAmount:      "0",
		Tester:         mb.Tester,
		State:          0, // 0:下注确认(未结算)
		BetTime:        ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode("bti", mb.Uid, btiGameId),
	}

	_ = utils.ProduceBetOrder(gm)

	//记录体育单

	resp.TrxID = reserveID
	// 重新查询余额
	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, uid, "", reserveID, amountRaw, string(xReqRaw), string(qReqRaw)), "query balance after reserve failed: %v", err)
		ctx.Logger().Printf("BTIReserve.MemberBalance2.ERR %s %v\n", btiGameId, err)
		return resp
	}
	resp.Balance = balance
	resp.ErrorCode = BTIErrorCodeSuccess
	resp.ErrorMessage = "No Error"
	return resp
}

func BTIDebitReserve(ctx *fasthttp.RequestCtx) BTIDebitReserveResp {
	resp := BTINewDebitReserveResp()
	resp.TrxID = helper.GenId()
	resp.ErrorMessage = "No Error"
	const method = "BTIDebitReserve"

	var (
		err        error
		qReq       BTIDebitReserveQueryReq
		xReq       BTIDebitReserveXMLReq
		mb         modules.Member
		custID     string
		reserveID  string
		reqID      string
		purchaseID string
		amountRaw  string
	)

	qReq, err = btiParseQuery[BTIDebitReserveQueryReq](ctx)
	if err != nil {
		// 文档要求该接口必须返回成功，避免 BTI 持续重试
		utils.ReqErrorF(ctx, "bti", method, nil, "parse query failed: %v", err)
		return resp
	}
	xReq, err = btiParseXML[BTIDebitReserveXMLReq](ctx)
	qReqRaw, _ := json.Marshal(qReq)
	xReqRaw, _ := json.Marshal(xReq)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, "", reqID, "", amountRaw, string(xReqRaw), string(qReqRaw)), "parse xml failed: %v", err)
		return resp
	}

	custID = btiFirstNonEmptyValues(qReq.CustID)
	reserveID = btiFirstNonEmptyValues(qReq.ReserveID)
	amountRaw = btiFirstNonEmptyValues(qReq.Amount)
	reqID = btiFirstNonEmptyValues(qReq.ReqID, xReq.ReqID)
	purchaseID = btiFirstNonEmptyValues(qReq.PurchaseID)
	if reserveID == "" {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, "", reqID, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw)), "reserve_id empty")
		return resp
	}

	curPlayerId := utils.ParseSpecialPlayerId(custID, "A")
	playerID := strings.TrimSpace(curPlayerId)
	if playerID == "" {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, "", reqID, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw)), "parse player id empty")
		return resp
	}
	mb, err = utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, "", reqID, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw)), "member invalid: err=%v state=%v", err, func() int {
			if err != nil {
				return -1
			}
			return mb.State
		}())
		return resp
	}

	if balance, balErr := utils.MemberBalance(mb.Uid); balErr == nil {
		resp.Balance = balance
	}

	betTrans, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, reserveID, "", "", 2)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			resp.ErrorMessage = "ReserveID Not Exist"
			utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, reqID, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw)), "reserve trans not found")
		} else {
			utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, reqID, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw)), "find reserve trans failed: %v", err)
		}
		return resp
	}

	resp.TrxID = betTrans.Id
	if afterAmount, parseErr := decimal.NewFromString(strings.TrimSpace(betTrans.AfterAmount)); parseErr == nil {
		resp.Balance = afterAmount
	}

	// req_id 幂等：重复请求返回首次响应内容（error_code 仍固定为 0）
	if strings.TrimSpace(reqID) != "" {
		lastRecord, lastErr := utils.SportsReserveExistsByReqId(mb.Uid, reserveID, purchaseID, reqID)
		if lastErr != nil && !errors.Is(lastErr, sql.ErrNoRows) {
			fmt.Println("BTIDebitReserve.SportsReserveExistsByReqId.ERR", lastErr)
			resp.ErrorMessage = "general error"
			resp.ErrorCode = BTIErrorCodeGeneralError
			utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, reqID, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw)), "find req_id record failed: %v", lastErr)
			return resp
		}

		if lastRecord != nil && lastRecord.BillNoHash > 0 {
			if strings.TrimSpace(lastRecord.TrxID) != "" {
				resp.TrxID = strings.TrimSpace(lastRecord.TrxID)
			}
			if savedBalance, parseErr := decimal.NewFromString(strings.TrimSpace(lastRecord.Balance)); parseErr == nil {
				resp.Balance = savedBalance
			}
		}

	}

	// reserve 已取消时，不再处理 DebitReserve
	cancelTrans, cancelErr := utils.TransactionFindOneByMap(modules.TransactionBetCancel, mb.Uid, reserveID, "", "", 2)
	if cancelErr == nil {
		utils.ReqInfoF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, reqID, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw)), "already cancelled reserve")
		resp.ErrorMessage = "Already cancelled reserve"
		resp.TrxID = cancelTrans.Id

		return resp
	}
	if !errors.Is(cancelErr, sql.ErrNoRows) {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, reqID, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw)), "query cancel trans failed: %v", cancelErr)
		return resp
	}

	// bti reserve record表存在commit，视为已完成确认（已提交）
	commitRecord, commitErr := utils.SportsReserveExistsByReqId(mb.Uid, reserveID, purchaseID, reqID)
	if commitErr == nil && commitRecord != nil {
		resp.TrxID = commitRecord.TrxID
		if commitBlance, parseErr := decimal.NewFromString(strings.TrimSpace(commitRecord.Balance)); parseErr == nil {
			resp.Balance = commitBlance
		}
	} else if commitErr != nil && !errors.Is(commitErr, sql.ErrNoRows) {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", purchaseID, "", string(xReqRaw), string(qReqRaw)), "find reserve commit trans failed: %v", commitErr)
		resp.ErrorMessage = "general error"
		return resp
	}

	//直接新增父单核更新子单
	record := utils.SportsReserveRecord{
		BillNoHash:      utils.Xxhash(reserveID, 0),
		Uid:             mb.Uid,
		BillNo:          reserveID,
		PlatformBillNo:  purchaseID,
		PlatformName:    "bti",
		PlayerName:      custID,
		Phone:           mb.Phone,
		ReqID:           reqID,
		Step:            utils.BTIReserveStepDebit,
		Amount:          amountRaw,
		Balance:         resp.Balance.String(),
		TrxID:           resp.TrxID,
		QReq:            string(qReqRaw),
		XmlReq:          string(xReqRaw),
		CreatedAt:       utils.UTCUnixMilli(ctx),
		UpdatedAt:       utils.UTCUnixMilli(ctx),
		SelectionID:     "",
		SelectionBody:   "{}",
		SelectionStatus: "",
		SelectionSeq:    "",
	}
	if err := utils.SportsReserveInsertParent(record); err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, reqID, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw)), "insert parent failed: %v", err)
		resp.ErrorCode = BTIErrorCodeGeneralError
		resp.ErrorMessage = "general error"
		fmt.Println("BTIDebitReserve.SportsReserveInsertParent.ERR", err)
		return resp
	}

	if err := utils.SportsReserveUpdateLines(record, utils.Xxhash(reserveID, 0), btiSportsReserveLinesFromDebitXML(xReq)); err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, reqID, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw)), "update lines failed: %v", err)
		resp.ErrorCode = BTIErrorCodeGeneralError
		resp.ErrorMessage = "general error"
		fmt.Println("BTIDebitReserve.SportsReserveUpdateLines.ERR", err)
		return resp
	}

	return resp
}

func BTICancelReserve(ctx *fasthttp.RequestCtx) BTICancelReserveResp {
	resp := BTINewCancelReserveResp()
	resp.TrxID = helper.GenId()
	resp.ErrorMessage = "No Error"
	const method = "BTICancelReserve"

	var (
		err       error
		qReq      BTICancelReserveQueryReq
		xReq      BTICommandXML
		mb        modules.Member
		custID    string
		reserveID string
		amountRaw string
	)

	qReq, err = btiParseQuery[BTICancelReserveQueryReq](ctx)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, nil, "parse query failed: %v", err)
		return resp
	}
	xReq, _ = btiParseXML[BTICommandXML](ctx)
	qReqRaw, _ := json.Marshal(qReq)
	xReqRaw, _ := json.Marshal(xReq)

	custID = btiFirstNonEmptyValues(qReq.CustID, qReq.CustomerID)
	reserveID = btiFirstNonEmptyValues(qReq.ReserveID)
	if reserveID == "" {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, "", "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "reserve_id empty")
		resp.ErrorMessage = "ReserveID not exists"
		return resp
	}

	curPlayerId := utils.ParseSpecialPlayerId(custID, "A")
	playerID := strings.TrimSpace(curPlayerId)
	mb, err = utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, "", "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "member invalid: err=%v", err)
		return resp
	}

	if balance, err := utils.MemberBalance(mb.Uid); err == nil {
		resp.Balance = balance
	}

	betTrans, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, reserveID, "", "", 2)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			resp.ErrorMessage = "ReserveID not exists"
		} else {
			utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "find reserve trans failed: %v", err)
		}
		return resp
	}

	cancelTrans, err := utils.TransactionFindOneByMap(modules.TransactionBetCancel, mb.Uid, reserveID, "", "", 2)
	if err == nil {
		utils.ReqInfoF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "cancel idempotent hit, trans_id=%s", cancelTrans.Id)
		resp.TrxID = cancelTrans.Id
		if afterAmount, parseErr := decimal.NewFromString(strings.TrimSpace(cancelTrans.AfterAmount)); parseErr == nil {
			resp.Balance = afterAmount
		}
		return resp
	}

	if !errors.Is(err, sql.ErrNoRows) {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "find cancel trans failed: %v", err)
		resp.ErrorMessage = "general error"
		return resp
	}

	// 若该 reserve 已发生 DebitReserve，禁止取消（改为流程表校验）
	hasDebitReserve, _ := utils.SportsReserveExistsByStep(mb.Uid, reserveID, utils.BTIReserveStepDebit)
	if hasDebitReserve != nil {
		utils.ReqInfoF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "already debitted reserve, reject cancel")
		resp.ErrorMessage = "Already Debitted Reserve"
		resp.TrxID = hasDebitReserve.TrxID
		if savedBalance, parseErr := decimal.NewFromString(strings.TrimSpace(hasDebitReserve.Balance)); parseErr == nil {
			resp.Balance = savedBalance
		}
		return resp
	}

	amount, parseErr := decimal.NewFromString(betTrans.Amount)
	if parseErr != nil {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "parse reserve amount failed: %v", parseErr)
		resp.ErrorMessage = "general error"
		return resp
	}
	amountRaw = amount.Abs().String()

	ts := time.Now()
	//获取游戏信息
	game, err := utils.CacheGameFindOne("bti", btiGameId)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "cache game failed: %v", err)
		resp.ErrorMessage = "general error"
		return resp
	}

	transArg := utils.TransactionArg{
		BillNo:      reserveID,
		OperationNo: betTrans.OperationNo,
		PlatformID:  game.PlatformId,
		Amount:      amount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      false,
		Provider:    "bti",
		CashType:    modules.TransactionBetCancel,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			utils.ReqInfoF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "duplicate cancel transaction")
			if trans, transErr := utils.TransactionFindOneByMap(modules.TransactionBetCancel, mb.Uid, reserveID, "", "", 2); transErr == nil {
				resp.TrxID = reserveID
				if afterAmount, parseErr := decimal.NewFromString(strings.TrimSpace(trans.AfterAmount)); parseErr == nil {
					resp.Balance = afterAmount
				}
			}
			return resp
		}
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "transaction add failed: %v", err)
		resp.ErrorMessage = "general error"
		return resp
	}

	//记录体育单
	record := utils.SportsReserveRecord{
		Uid:             mb.Uid,
		BillNoHash:      utils.Xxhash(reserveID, 0),
		BillNo:          reserveID,
		PlatformBillNo:  "",
		PlatformName:    "bti",
		PlayerName:      custID,
		Phone:           mb.Phone,
		ReqID:           reserveID,
		Step:            utils.BTIReserveStepCancel,
		Amount:          amount.String(),
		Balance:         resp.Balance.Truncate(2).StringFixed(2),
		TrxID:           "",
		QReq:            string(qReqRaw),
		XmlReq:          string(xReqRaw),
		CreatedAt:       utils.UTCUnixMilli(ctx),
		UpdatedAt:       utils.UTCUnixMilli(ctx),
		SelectionID:     "",
		SelectionBody:   "{}",
		SelectionStatus: "",
		SelectionSeq:    "",
	}
	if err := utils.SportsReserveInsertParent(record); err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", "", amountRaw, string(xReqRaw), string(qReqRaw)), "insert reserve record failed: %v", err)
		resp.ErrorMessage = "general error"
		return resp
	}
	// 推送游戏记录
	gm := modules.GameRecord{
		BillNoHash:     utils.Xxhash(reserveID, 0),
		BillNo:         reserveID,
		ValidBetAmount: "0",
		NetAmount:      "0",
		State:          2, // 2:已取消
		SettleTime:     ts.UnixMilli(),
		UpdatedAt:      ts.UnixMilli(),
	}

	_ = utils.ProduceBetOrder(gm)

	resp.TrxID = ""
	if trans, transErr := utils.TransactionFindOneByMap(modules.TransactionBetCancel, mb.Uid, reserveID, "", "", 2); transErr == nil {
		if afterAmount, parseErr := decimal.NewFromString(strings.TrimSpace(trans.AfterAmount)); parseErr == nil {
			resp.Balance = afterAmount
		}
	}
	return resp
}

func BTICommitReserve(ctx *fasthttp.RequestCtx) BTICommitReserveResp {
	resp := BTINewCommitReserveResp()

	resp.ErrorMessage = "No Error"
	const method = "BTICommitReserve"

	var (
		err    error
		qReq   BTICommitReserveQueryReq
		xReq   BTICommandXML
		mb     modules.Member
		custID string

		reserveID  string
		purchaseID string
	)
	qReq, err = btiParseQuery[BTICommitReserveQueryReq](ctx)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, nil, "parse query failed: %v", err)
		return resp
	}
	xReq, _ = btiParseXML[BTICommandXML](ctx)
	qReqRaw, _ := json.Marshal(qReq)
	xReqRaw, _ := json.Marshal(xReq)

	resp.TrxID = helper.GenId()
	custID = btiFirstNonEmptyValues(qReq.CustID, qReq.CustomerID)
	reserveID = btiFirstNonEmptyValues(qReq.ReserveID)
	purchaseID = btiFirstNonEmptyValues(qReq.PurchaseID)
	if reserveID == "" {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, "", "", purchaseID, "", string(xReqRaw), string(qReqRaw)), "reserve_id empty")
		resp.ErrorMessage = "ReserveID Not Exists"
		return resp
	}

	curPlayerId := utils.ParseSpecialPlayerId(custID, "A")
	playerID := strings.TrimSpace(curPlayerId)
	mb, err = utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, "", "", purchaseID, "", string(xReqRaw), string(qReqRaw)), "member invalid: err=%v", err)
		resp.ErrorMessage = "ReserveID Not Exists"
		return resp
	}
	if balance, balErr := utils.MemberBalance(mb.Uid); balErr == nil {
		resp.Balance = balance
	}

	betTrans, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, reserveID, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", purchaseID, "", string(xReqRaw), string(qReqRaw)), "find reserve trans failed: %v", err)
		resp.ErrorMessage = "general error"
		return resp
	} else if errors.Is(err, sql.ErrNoRows) {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", purchaseID, "", string(xReqRaw), string(qReqRaw)), "reserve not found")
		resp.ErrorMessage = "ReserveID Not Exists"
		return resp
	}

	// // Idempotency for duplicate commit request.
	// if commitTrans, commitErr := utils.TransactionFindOneByMap(modules.TransactionReserveCommit, mb.Uid, reserveID, "", "", 2); commitErr == nil {
	// 	utils.ReqInfoF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", purchaseID, "", string(xReqRaw), string(qReqRaw)), "commit idempotent hit by reserve commit, trans_id=%s", commitTrans.Id)
	// 	resp.TrxID = commitTrans.Id
	// 	if afterAmount, parseErr := decimal.NewFromString(strings.TrimSpace(commitTrans.AfterAmount)); parseErr == nil {
	// 		resp.Balance = afterAmount
	// 	}
	// 	return resp
	// } else if !errors.Is(commitErr, sql.ErrNoRows) {
	// 	utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", purchaseID, "", string(xReqRaw), string(qReqRaw)), "find reserve commit trans failed: %v", commitErr)
	// 	resp.ErrorMessage = "general error"
	// 	return resp
	// }

	//重复请求直接返回
	commitRecord, commitErr := utils.SportsReserveExistsByStep(mb.Uid, reserveID, utils.BTIReserveStepCommit)
	if commitErr == nil && commitRecord != nil {
		resp.TrxID = commitRecord.TrxID
		if commitBlance, parseErr := decimal.NewFromString(strings.TrimSpace(commitRecord.Balance)); parseErr == nil {
			resp.Balance = commitBlance
		}
		return resp
	} else if commitErr != nil && !errors.Is(commitErr, sql.ErrNoRows) {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", purchaseID, "", string(xReqRaw), string(qReqRaw)), "find reserve commit trans failed: %v", commitErr)
		resp.ErrorMessage = "general error"
		return resp
	}

	// Commit 前按流程表汇总计算未使用 Reserve 金额
	processSummary, summaryErr := utils.BTIReserveRecordGetProcessSummary(mb.Uid, reserveID)
	if summaryErr != nil && !errors.Is(summaryErr, sql.ErrNoRows) {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", purchaseID, "", string(xReqRaw), string(qReqRaw)), "get process summary failed: %v", summaryErr)
		if errors.Is(summaryErr, sql.ErrNoRows) {
			resp.ErrorMessage = "ReserveID Not Exists"
		} else {
			resp.ErrorMessage = "general error"
		}
		return resp
	}
	reserveAmount, parseErr := decimal.NewFromString(strings.TrimSpace(processSummary.ReserveRecord.Amount))
	if parseErr != nil {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", purchaseID, "", string(xReqRaw), string(qReqRaw)), "parse reserve amount failed: %v", parseErr)
		resp.ErrorMessage = "general error"
		return resp
	}
	reserveAmount = reserveAmount.Abs()
	debitTotal := processSummary.DebitTotal.Abs()
	hasDebitReserve := processSummary.DebitCount > 0 || debitTotal.GreaterThan(decimal.Zero)
	unusedReserveAmount := decimal.Zero
	if hasDebitReserve && reserveAmount.GreaterThan(decimal.Zero) {
		toleranceLimit := reserveAmount.Add(decimal.NewFromFloat(0.01))
		if debitTotal.GreaterThan(toleranceLimit) {
			utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", purchaseID, "", string(xReqRaw), string(qReqRaw)), "debit total exceed reserve: debit=%s reserve=%s", debitTotal.String(), reserveAmount.String())
			resp.ErrorMessage = "Total DebitReserve amount larger than Reserve amount"
		}
		if reserveAmount.GreaterThan(debitTotal) {
			unusedReserveAmount = reserveAmount.Sub(debitTotal)
		}
	}

	ts := time.Now()
	if hasDebitReserve && unusedReserveAmount.GreaterThan(decimal.Zero) {
		// Use single TransactionReserveCommit entry for commit + unused refund.
		transArg := utils.TransactionArg{
			BillNo:      reserveID,
			OperationNo: purchaseID,
			PlatformID:  betTrans.PlatformId,
			Amount:      unusedReserveAmount,
			CreatedAt:   utils.UTCUnixMilli(ctx),
			GenType:     2,
			IsCmpl:      false,
			Provider:    "bti",
			CashType:    modules.TransactionBetCancel,
		}
		_, err = utils.TransactionAdd(mb, transArg)
	}
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			utils.ReqInfoF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", purchaseID, "", string(xReqRaw), string(qReqRaw)), "duplicate commit transaction")
			resp.ErrorMessage = "general error"
			// commitRecord, commitErr := utils.SportsReserveExistsByStep(mb.Uid, reserveID, utils.BTIReserveStepCommit)
			// if commitErr != nil && !errors.Is(commitErr, sql.ErrNoRows) {
			// 	utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", purchaseID, "", string(xReqRaw), string(qReqRaw)), "find reserve commit trans failed: %v", commitErr)
			// 	resp.ErrorMessage = "general error"
			// 	return resp
			// } else {
			// 	resp.TrxID = commitRecord.TrxID
			// 	if commitBlance, parseErr := decimal.NewFromString(strings.TrimSpace(commitRecord.Balance)); parseErr == nil {
			// 		resp.Balance = commitBlance
			// 	}
			// }
			return resp
		}
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", purchaseID, "", string(xReqRaw), string(qReqRaw)), "commit transaction failed: %v", err)
		resp.ErrorMessage = "general error"
		return resp
	}
	resp.TrxID = reserveID
	if balance, err := utils.MemberBalance(mb.Uid); err == nil {
		resp.Balance = balance
	}

	//获取游戏信息
	game, err := utils.CacheGameFindOne("bti", btiGameId)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", "", "", string(xReqRaw), string(qReqRaw)), "cache game failed: %v", err)
		resp.ErrorCode = BTIErrorCodeGeneralError
		resp.ErrorMessage = "general error"
		return resp
	}

	// 增加父单
	record := utils.SportsReserveRecord{
		Uid:             mb.Uid,
		BillNoHash:      utils.Xxhash(reserveID, 0),
		BillNo:          reserveID,
		PlatformBillNo:  purchaseID,
		PlatformName:    "bti",
		PlayerName:      custID,
		Phone:           mb.Phone,
		ReqID:           "",
		Step:            utils.BTIReserveStepCommit,
		Amount:          debitTotal.String(),
		Balance:         resp.Balance.Truncate(2).StringFixed(2),
		TrxID:           "",
		QReq:            string(qReqRaw),
		XmlReq:          string(xReqRaw),
		CreatedAt:       utils.UTCUnixMilli(ctx),
		UpdatedAt:       utils.UTCUnixMilli(ctx),
		SelectionID:     "",
		SelectionBody:   "{}",
		SelectionStatus: "",
		SelectionSeq:    "",
	}
	if err := utils.SportsReserveInsertParent(record); err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", purchaseID, "", string(xReqRaw), string(qReqRaw)), "insert reserve record failed: %v", err)
		resp.ErrorMessage = "general error"
		return resp
	}

	//推送注单-更新有效投注金额
	gm := modules.GameRecord{
		PlatformId:     game.PlatformId,
		Uid:            mb.Uid,
		BillNoHash:     utils.Xxhash(reserveID, 0),
		BillNo:         reserveID,
		PlatformBillNo: reserveID,
		ValidBetAmount: debitTotal.String(),
		UpdatedAt:      ts.UnixMilli(),
		BetTime:        ts.UnixMilli(),
	}
	_ = utils.ProduceBetOrder(gm)

	return resp
}

func BTIDebitCustomer(ctx *fasthttp.RequestCtx) BTIDebitCustomerResp {
	resp := BTINewDebitCustomerResp()

	resp.ErrorCode = BTIErrorCodeSuccess
	resp.ErrorMessage = "No Error"
	const method = "BTIDebitCustomer"

	var (
		err    error
		qReq   BTIDebitCustomerQueryReq
		xReq   BTIDebitCustomerXMLReq
		uid    string
		mb     modules.Member
		custID string

		reqID      string
		purchaseID string
		amountRaw  string
	)

	qReq, err = btiParseQuery[BTIDebitCustomerQueryReq](ctx)
	qReqRaw, _ := json.Marshal(qReq)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, nil, "parse query failed: %v", err)
		return resp
	}
	xReq, _ = btiParseXML[BTIDebitCustomerXMLReq](ctx)
	xReqRaw, _ := json.Marshal(xReq)

	resp.TrxID = qReq.ReqID
	custID = btiFirstNonEmptyValues(qReq.CustID, qReq.CustomerID, xReq.CustID, xReq.CustomerID)
	reqID = btiFirstNonEmptyValues(qReq.ReqID, xReq.ReqID)
	purchaseID = btiFirstNonEmptyValues(qReq.PurchaseID, xReq.PurchaseID)
	amountRaw = btiFirstNonEmptyValues(qReq.Amount, qReq.DebitAmount, qReq.DeductAmount)
	actionType := btiFirstNonEmptyValues(xReq.ActionType, btiDebitCustomerActionTypeFromBets(xReq, purchaseID))

	if custID == "" {
		utils.ReqErrorF(ctx, "bti", method, btiCustomerLogArgsWithAction(custID, reqID, "", purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "cust_id empty")
		resp.ErrorMessage = "cust_id required"
		return resp
	}
	if reqID == "" {
		utils.ReqErrorF(ctx, "bti", method, btiCustomerLogArgsWithAction(custID, reqID, "", purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "req_id empty")
		resp.ErrorMessage = "req_id required"
		return resp
	}
	if amountRaw == "" {
		utils.ReqErrorF(ctx, "bti", method, btiCustomerLogArgsWithAction(custID, reqID, "", purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "amount empty")
		resp.ErrorMessage = "amount required"
		return resp
	}

	curPlayerId := utils.ParseSpecialPlayerId(custID, "A")
	playerID := strings.TrimSpace(curPlayerId)
	if playerID == "" {
		utils.ReqErrorF(ctx, "bti", method, btiCustomerLogArgsWithAction(custID, reqID, "", purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "parse player id empty")
		resp.ErrorMessage = "invalid cust_id"
		return resp
	}

	//根据purchaseId获取reserveId
	reserveID := ""
	for _, purchase := range xReq.Purchases {
		if purchase.PurchaseID == qReq.PurchaseID {
			reserveID = purchase.ReserveID
			break
		}
	}
	fmt.Printf("btiDebitCustomer reserveID: %s actionType: %s\n", reserveID, actionType)

	mb, err = utils.MemberFindOne(playerID)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiCustomerLogArgsWithAction(custID, reqID, "", purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "member not found: playerID=%s err=%v", playerID, err)
		resp.ErrorMessage = "customer not found"
		return resp
	}
	if mb.State != 0 {
		utils.ReqErrorF(ctx, "bti", method, btiCustomerLogArgsWithAction(custID, reqID, mb.Uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "member restricted: state=%d", mb.State)
		resp.ErrorMessage = "restricted customer"
		return resp
	}
	uid = mb.Uid

	//获取游戏信息
	game, err := utils.CacheGameFindOne("bti", btiGameId)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiCustomerLogArgsWithAction(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "cache game failed: %v", err)
		resp.ErrorCode = BTIErrorCodeGeneralError
		resp.ErrorMessage = "general error"
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiCustomerLogArgsWithAction(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "query balance failed: %v", err)
		resp.ErrorMessage = "query balance failed"
		return resp
	}
	resp.Balance = balance

	// 根据reqid 做幂等
	existReserve, err := utils.SportsReserveExistsByStepAndReqId(mb.Uid, reserveID, utils.BTIReserveStepDebitCustomer, reqID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		utils.ReqErrorF(ctx, "bti", method, btiCustomerLogArgsWithAction(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "find reserve record failed: %v", err)
		resp.ErrorMessage = "general error"
		resp.ErrorCode = BTIErrorCodeGeneralError
		return resp
	}

	if existReserve != nil {
		utils.ReqInfoF(ctx, "bti", method, btiCustomerLogArgsWithAction(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "idempotent hit, reserve_id=%s", existReserve.BillNo)
		resp.TrxID = existReserve.TrxID
		resp.Balance = balance
		return resp
	}

	amountRaw = strings.ReplaceAll(amountRaw, ",", "")
	amount, err := decimal.NewFromString(amountRaw)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiCustomerLogArgsWithAction(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "parse amount failed: %v", err)
		resp.ErrorMessage = "invalid amount"
		return resp
	}

	amount = amount.Abs()
	// // req_id 幂等：同一个 req_id 必须返回首次成功结果
	trans, err := utils.TransactionFindOneByMap(modules.TransactionResettleDeduction, mb.Uid, reqID, "", "", 2)
	if err == nil {
		utils.ReqInfoF(ctx, "bti", method, btiCustomerLogArgsWithAction(custID, reserveID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "idempotent hit, trans_id=%s", trans.Id)
		resp.TrxID = trans.Id
		if afterAmount, parseErr := decimal.NewFromString(strings.TrimSpace(trans.AfterAmount)); parseErr == nil {
			resp.Balance = afterAmount
		}
		return resp
	}
	if !errors.Is(err, sql.ErrNoRows) {
		utils.ReqErrorF(ctx, "bti", method, btiCustomerLogArgsWithAction(custID, reserveID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "find req_id record failed: %v", err)
		resp.ErrorMessage = "query idempotent failed"
		return resp
	}

	transArg := utils.TransactionArg{
		BillNo:      reqID,
		OperationNo: reserveID,
		PlatformID:  game.PlatformId,
		Amount:      amount,
		CreatedAt:   utils.UTCUnixMilli(ctx),
		GenType:     2,
		IsCmpl:      false,
		Provider:    "bti",
		CashType:    modules.TransactionResettleDeduction,
	}

	_, terr := utils.TransactionSub(mb, transArg)
	if terr != nil {
		if strings.HasPrefix(terr.Error(), "Error 1062") {
			resp.Balance = balance
			resp.ErrorCode = BTIErrorCodeSuccess
			resp.ErrorMessage = "No Error"
			resp.TrxID = reqID
			utils.ReqErrorF(ctx, "bti", method, btiCustomerLogArgsWithAction(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "duplicate debit map but query existing trans failed")
			return resp
		}
		utils.ReqErrorF(ctx, "bti", method, btiCustomerLogArgsWithAction(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "transaction sub failed: %v", terr)
		resp.ErrorMessage = "general error"
		resp.ErrorCode = BTIErrorCodeGeneralError
		return resp
	}

	resp.TrxID = reqID
	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiCustomerLogArgsWithAction(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "query balance after debit failed: %v", err)
	} else {
		resp.Balance = balance
	}

	// 新增父单
	record := utils.SportsReserveRecord{
		Uid:             mb.Uid,
		BillNoHash:      utils.Xxhash(reserveID, 0),
		BillNo:          reserveID,
		PlatformBillNo:  purchaseID,
		PlatformName:    "bti",
		PlayerName:      custID,
		Phone:           mb.Phone,
		ReqID:           reqID,
		Step:            utils.BTIReserveStepDebitCustomer,
		Amount:          amount.String(),
		Balance:         balance.Truncate(2).StringFixed(2),
		TrxID:           reqID,
		QReq:            string(qReqRaw),
		XmlReq:          string(xReqRaw),
		CreatedAt:       utils.UTCUnixMilli(ctx),
		UpdatedAt:       utils.UTCUnixMilli(ctx),
		SelectionID:     "",
		SelectionBody:   "{}",
		SelectionStatus: "",
		SelectionSeq:    "",
	}
	if err := utils.SportsReserveInsertParent(record); err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiCustomerLogArgsWithAction(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "insert reserve record failed: %v", err)
		resp.ErrorMessage = "insert reserve record failed"
		return resp
	}

	// 更新子单
	lines := btiSportsReserveLinesFromDebitCustomerXML(utils.BTIReserveStepDebitCustomer, xReq, qReq)
	if err := utils.SportsReserveUpdateLines(record, utils.Xxhash(reserveID, 0), lines); err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiCustomerLogArgsWithAction(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "update reserve lines failed: %v", err)
		resp.ErrorMessage = "general error"
		return resp
	}

	//Combo Bonus 不更新注单
	if actionType == "Combo Bonus" {
		return resp
	}
	//更新注单
	_, err = utils.GameRecordDecreaseNetAmountByBillNoHash(utils.Xxhash(reserveID, 0), amount)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiCustomerLogArgsWithAction(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "update game record failed: %v", err)
		resp.ErrorMessage = "general error"
		resp.ErrorCode = BTIErrorCodeGeneralError
		return resp
	}
	return resp
}

func BTICreditCustomer(ctx *fasthttp.RequestCtx) BTICreditCustomerResp {
	resp := BTINewCreditCustomerResp()
	resp.ErrorCode = BTIErrorCodeSuccess
	resp.ErrorMessage = "No Error"
	const method = "BTICreditCustomer"

	var (
		err        error
		qReq       BTICreditCustomerQueryReq
		xReq       BTICreditCustomerXMLReq
		uid        string
		mb         modules.Member
		custID     string
		reqID      string
		purchaseID string
		reserveID  string
		amountRaw  string
	)

	qReq, err = btiParseQuery[BTICreditCustomerQueryReq](ctx)
	qReqRaw, _ := json.Marshal(qReq)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, nil, "parse query failed: %v", err)
		return resp
	}
	xReq, _ = btiParseXML[BTICreditCustomerXMLReq](ctx)
	xReqRaw, _ := json.Marshal(xReq)

	custID = btiFirstNonEmptyValues(qReq.CustID)
	reqID = btiFirstNonEmptyValues(qReq.ReqID)
	purchaseID = btiFirstNonEmptyValues(qReq.PurchaseID)
	amountRaw = btiFirstNonEmptyValues(qReq.Amount)
	actionType := btiFirstNonEmptyValues(xReq.ActionType, btiCreditCustomerActionTypeFromBets(xReq))
	resp.TrxID = qReq.ReqID

	curPlayerId := utils.ParseSpecialPlayerId(custID, "A")
	playerID := strings.TrimSpace(curPlayerId)
	if playerID == "" {
		utils.ReqErrorF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, "", purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "parse player id empty")
		return resp
	}

	//根据purchaseId获取reserveId和NumberOfOpenLines
	reserveID = ""
	for _, purchase := range xReq.Purchases {
		if purchase.PurchaseID == qReq.PurchaseID {
			reserveID = purchase.ReserveID
			break
		}
	}
	fmt.Printf("btiCreditCustomer reserveID: %s actionType: %s\n", reserveID, actionType)

	mb, err = utils.MemberFindOne(playerID)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, "", purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "member not found: playerID=%s err=%v", playerID, err)
		return resp
	}
	if mb.State != 0 {
		utils.ReqErrorF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, mb.Uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "member restricted: state=%d", mb.State)
		return resp
	}
	uid = mb.Uid

	if record, recordErr := utils.SportsReserveExistsByReqId(uid, reserveID, purchaseID, reqID); recordErr == nil && record != nil {
		if strings.TrimSpace(record.TrxID) != "" {
			resp.TrxID = strings.TrimSpace(record.TrxID)
		}
		if savedBalance, parseErr := decimal.NewFromString(strings.TrimSpace(record.Balance)); parseErr == nil {
			resp.Balance = savedBalance
		}
		return resp
	} else if recordErr != nil && !errors.Is(recordErr, sql.ErrNoRows) {
		utils.ReqErrorF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "find req_id reserve record failed: %v", recordErr)
		resp.ErrorMessage = "general error"
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "query balance failed: %v", err)
		resp.ErrorMessage = "No Error"
		resp.ErrorCode = BTIErrorCodeSuccess
		return resp
	}
	resp.Balance = balance

	amountRaw = strings.ReplaceAll(amountRaw, ",", "")
	amount, err := decimal.NewFromString(amountRaw)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "parse amount failed: %v", err)
		resp.ErrorMessage = "No Error"
		resp.ErrorCode = BTIErrorCodeSuccess
		return resp
	}
	amount = amount.Abs()

	ts := ctx.Time()
	//获取游戏信息
	game, err := utils.CacheGameFindOne("bti", btiGameId)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "cache game failed: %v", err)
		resp.ErrorCode = BTIErrorCodeGeneralError
		resp.ErrorMessage = "general error"
		return resp
	}

	//新增主单
	record := utils.SportsReserveRecord{
		Uid:             mb.Uid,
		BillNoHash:      utils.Xxhash(reserveID, 0),
		BillNo:          reserveID,
		PlatformBillNo:  purchaseID,
		PlatformName:    "bti",
		PlayerName:      custID,
		Phone:           mb.Phone,
		ReqID:           reqID,
		Step:            utils.BTIReserveStepCreditCustomer,
		Amount:          amount.String(),
		Balance:         resp.Balance.Truncate(2).StringFixed(2),
		TrxID:           qReq.ReqID,
		QReq:            string(qReqRaw),
		XmlReq:          string(xReqRaw),
		CreatedAt:       utils.UTCUnixMilli(ctx),
		UpdatedAt:       utils.UTCUnixMilli(ctx),
		SelectionID:     "",
		SelectionBody:   "{}",
		SelectionStatus: "",
		SelectionSeq:    "",
	}
	if err := utils.SportsReserveInsertParent(record); err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "insert reserve record failed: %v", err)
		resp.ErrorMessage = "general error"
		return resp
	}

	//更新子单
	lines := btiSportsReserveLinesFromCreditCustomerXML(utils.BTIReserveStepCreditCustomer, xReq, qReq)
	if err := utils.SportsReserveUpdateLines(record, utils.Xxhash(reserveID, 0), lines); err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "update reserve lines failed: %v", err)
		resp.ErrorMessage = "general error"
		return resp
	}

	//更新完成后查询当前是否有未结算子单
	hasNonOpenedLine, err := utils.SportsReserveHasNonOpenedLine(record.BillNoHash)
	if err != nil {
		utils.ReqErrorF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "find reserve lines failed: %v", err)
		resp.ErrorMessage = "general error"
		return resp
	}

	// 有未结算子单直接返回
	if hasNonOpenedLine {
		resp.TrxID = qReq.ReqID
		resp.Balance = balance
		resp.ErrorMessage = "No Error"
		resp.ErrorCode = BTIErrorCodeSuccess
		return resp
	}

	if actionType == "Combo Bonus" {
		//帐变做幂等验证
		trans, err := utils.TransactionFindOneByMap(modules.TransactionPromoBonus, mb.Uid, reserveID, "", "", 2)
		if err == nil {
			utils.ReqInfoF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "idempotent hit, trans_id=%s", trans.Id)
			resp.TrxID = trans.Id
			if afterAmount, parseErr := decimal.NewFromString(strings.TrimSpace(trans.AfterAmount)); parseErr == nil {
				resp.Balance = afterAmount
			}
			return resp
		}

		if !errors.Is(err, sql.ErrNoRows) {
			utils.ReqErrorF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "find trans failed: %v", err)
			resp.ErrorMessage = "query idempotent failed"
			return resp
		}

		//amount大于0，进行帐变
		if amount.GreaterThan(decimal.Zero) {
			transArg := utils.TransactionArg{
				BillNo:      reserveID,
				OperationNo: purchaseID,
				PlatformID:  game.PlatformId,
				Amount:      amount,
				CreatedAt:   utils.UTCUnixMilli(ctx),
				GenType:     2,
				IsCmpl:      false,
				Provider:    "bti",
				CashType:    modules.TransactionPromoBonus,
			}
			_, err := utils.TransactionAdd(mb, transArg)
			if err != nil {
				if strings.HasPrefix(err.Error(), "Error 1062") {
					if trans, transErr := utils.TransactionFindOneByMap(modules.TransactionPromoBonus, mb.Uid, reqID, "", "", 2); transErr == nil {
						utils.ReqInfoF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "duplicate credit transaction, use existing trans_id=%s", trans.Id)
						resp.TrxID = trans.Id
						if afterAmount, parseErr := decimal.NewFromString(strings.TrimSpace(trans.AfterAmount)); parseErr == nil {
							resp.Balance = afterAmount
						}
						return resp
					}
					utils.ReqErrorF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "duplicate credit map but query existing trans failed")
					return resp
				}
				utils.ReqErrorF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "transaction add failed: %v", err)
				resp.ErrorMessage = "transaction failed"
				return resp
			}

			//重新查询余额
			balance, err = utils.MemberBalance(mb.Uid)
			if err != nil {
				utils.ReqErrorF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "query balance after credit failed: %v", err)
			} else {
				resp.Balance = balance
			}

			resp.TrxID = reqID
			resp.Balance = balance
			resp.ErrorMessage = "No Error"
			resp.ErrorCode = BTIErrorCodeSuccess
			return resp
		}
	} else {

		// 获取总派彩
		totalAmount, err := utils.SportsReserveSumCreditCustomerAmount(record.BillNoHash, purchaseID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			utils.ReqErrorF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "get reserve lines sum amount failed: %v", err)
			resp.ErrorMessage = "general error"
			return resp
		}

		amount = totalAmount

		//帐变做幂等验证
		trans, err := utils.TransactionFindOneByMap(modules.TransactionPayout, mb.Uid, reserveID, "", "", 2)
		if err == nil {
			utils.ReqInfoF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "idempotent hit, trans_id=%s", trans.Id)
			resp.TrxID = trans.Id
			if afterAmount, parseErr := decimal.NewFromString(strings.TrimSpace(trans.AfterAmount)); parseErr == nil {
				resp.Balance = afterAmount
			}
			return resp
		}

		if !errors.Is(err, sql.ErrNoRows) {
			utils.ReqErrorF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "find trans failed: %v", err)
			resp.ErrorMessage = "query idempotent failed"
			return resp
		}

		//amount大于0，进行帐变
		if amount.GreaterThan(decimal.Zero) {
			transArg := utils.TransactionArg{
				BillNo:      reserveID,
				OperationNo: purchaseID,
				PlatformID:  game.PlatformId,
				Amount:      amount,
				CreatedAt:   utils.UTCUnixMilli(ctx),
				GenType:     2,
				IsCmpl:      false,
				Provider:    "bti",
				CashType:    modules.TransactionPayout,
			}
			_, err := utils.TransactionAdd(mb, transArg)
			if err != nil {
				if strings.HasPrefix(err.Error(), "Error 1062") {
					if trans, transErr := utils.TransactionFindOneByMap(modules.TransactionPayout, mb.Uid, reqID, "", "", 2); transErr == nil {
						utils.ReqInfoF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "duplicate credit transaction, use existing trans_id=%s", trans.Id)
						resp.TrxID = trans.Id
						if afterAmount, parseErr := decimal.NewFromString(strings.TrimSpace(trans.AfterAmount)); parseErr == nil {
							resp.Balance = afterAmount
						}
						return resp
					}
					utils.ReqErrorF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "duplicate credit map but query existing trans failed")
					return resp
				}
				utils.ReqErrorF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "transaction add failed: %v", err)
				resp.ErrorMessage = "transaction failed"
				return resp
			}
			resp.TrxID = reqID
		}

		// 计算netAmount（净赢/净输）= 派彩金额 - 投注金额
		netAmount := amount
		if betTrans, betErr := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, reserveID, "", "", 2); betErr == nil {
			if betAmt, parseErr := decimal.NewFromString(strings.TrimSpace(betTrans.Amount)); parseErr == nil {
				netAmount = amount.Sub(betAmt.Abs())
			}
		}

		//重新查询余额
		balance, err = utils.MemberBalance(mb.Uid)
		if err != nil {
			utils.ReqErrorF(ctx, "bti", method, btiCreditCustomerLogArgs(custID, reqID, uid, purchaseID, amountRaw, string(xReqRaw), string(qReqRaw), actionType), "query balance after credit failed: %v", err)
		} else {
			resp.Balance = balance
		}

		gmState := 0
		fmt.Printf("btiProduceBetOrder hasNonOpenedLine: %v\n", hasNonOpenedLine)
		if !hasNonOpenedLine {
			gmState = 1
		}

		if gmState == 0 {
			resp.Balance = balance
			resp.ErrorMessage = "No Error"
			resp.ErrorCode = BTIErrorCodeSuccess
			return resp
		}

		// Commit 前按流程表汇总计算未使用 Reserve 金额
		processSummary, summaryErr := utils.BTIReserveRecordGetProcessSummary(mb.Uid, reserveID)
		if summaryErr != nil {
			utils.ReqErrorF(ctx, "bti", method, btiLogArgs(custID, reserveID, mb.Uid, "", purchaseID, "", string(xReqRaw), string(qReqRaw)), "get process summary failed: %v", summaryErr)
			if errors.Is(summaryErr, sql.ErrNoRows) {
				resp.ErrorMessage = "ReserveID Not Exists"
			} else {
				resp.ErrorMessage = "general error"
			}
			return resp
		}

		// 推送游戏记录
		gm := modules.GameRecord{
			BillNoHash:     utils.Xxhash(reserveID, 0),
			BillNo:         reserveID,
			PlatformBillNo: reserveID,
			PlatformId:     game.PlatformId,
			Uid:            mb.Uid,
			State:          gmState,
			NetAmount:      netAmount.String(),
			ValidBetAmount: "0",
			SettleTime:     ts.UnixMilli(),
			UpdatedAt:      ts.UnixMilli(),
		}
		gm.ValidBetAmount = processSummary.DebitTotal.String()

		fmt.Printf("btiProduceBetOrder gm: %+v\n", gm)

		// 写入到数据库中
		_ = utils.ProduceBetOrder(gm)

		resp.Balance = balance
		resp.ErrorMessage = "No Error"
		resp.ErrorCode = BTIErrorCodeSuccess
	}
	return resp
}

// btiSportsReserveLinesFromBets 从 Bets 解析子单行。
// 优先从 Bet.Lines 提取；若 Lines 为空则从 Bet 自身属性提取（单注场景）。
func btiSportsReserveLinesFromBets(bets []BTIReserveXMLBet) []utils.SportsReserveLineInput {
	var out []utils.SportsReserveLineInput
	for _, bet := range bets {
		if len(bet.Lines) > 0 {
			for _, line := range bet.Lines {
				selID := strings.TrimSpace(line.NewLineID)
				if selID == "" {
					selID = strings.TrimSpace(line.LineID)
				}
				if selID == "" {
					continue
				}
				body, _ := json.Marshal(line)
				out = append(out, utils.SportsReserveLineInput{
					SelectionID:     selID,
					SelectionBody:   string(body),
					SelectionStatus: strings.TrimSpace(line.Status),
					Amount:          strings.TrimSpace(line.Stake),
				})
			}
		} else {
			selID := strings.TrimSpace(bet.NewLineID)
			if selID == "" {
				selID = strings.TrimSpace(bet.LineID)
			}
			if selID == "" {
				continue
			}
			body, _ := json.Marshal(bet)
			out = append(out, utils.SportsReserveLineInput{
				SelectionID:     selID,
				SelectionBody:   string(body),
				SelectionStatus: strings.TrimSpace(bet.Status),
				Amount:          strings.TrimSpace(bet.Stake),
			})
		}
	}
	return out
}

func btiSportsReserveLinesFromReserveXML(x BTIReserveXMLReq) []utils.SportsReserveLineInput {
	return btiSportsReserveLinesFromBets(x.Bets)
}

func btiSportsReserveLinesFromDebitXML(x BTIDebitReserveXMLReq) []utils.SportsReserveLineInput {
	return btiSportsReserveLinesFromBets(x.Bets)
}

func btiSportsReserveLinesFromDebitCustomerXML(step string, x BTIDebitCustomerXMLReq, qReq BTIDebitCustomerQueryReq) []utils.SportsReserveLineInput {
	var out []utils.SportsReserveLineInput
	for _, p := range x.Purchases {
		for _, sel := range p.Selections {
			selID := strings.TrimSpace(sel.NewLineID)
			if selID == "" {
				continue
			}
			status := ""
			if len(sel.Changes) > 0 {
				status = strings.TrimSpace(sel.Changes[len(sel.Changes)-1].NewStatus)
			}
			body, _ := json.Marshal(sel)
			info := utils.SportsReserveLineInput{
				SelectionID:     selID,
				SelectionBody:   string(body),
				SelectionStatus: status,
				SelectionSeq:    fmt.Sprintf("%v", p.SeqNum),
				Step:            step,
			}

			if step == utils.BTIReserveStepDebitCustomer {
				info.Amount = qReq.Amount
			} else {
				info.Amount = "0"
			}

			out = append(out, info)
		}
	}
	return out
}

func btiSportsReserveLinesFromCreditCustomerXML(step string, x BTICreditCustomerXMLReq, qReq BTICreditCustomerQueryReq) []utils.SportsReserveLineInput {
	var out []utils.SportsReserveLineInput
	for _, p := range x.Purchases {
		for _, sel := range p.Selections {
			selID := strings.TrimSpace(sel.NewLineID)
			if selID == "" {
				continue
			}
			status := ""
			if len(sel.Changes) > 0 {
				status = strings.TrimSpace(sel.Changes[len(sel.Changes)-1].NewStatus)
			}
			body, _ := json.Marshal(sel)
			info := utils.SportsReserveLineInput{
				SelectionID:     selID,
				SelectionBody:   string(body),
				SelectionStatus: status,
				SelectionSeq:    fmt.Sprintf("%v", p.SeqNum),
				Step:            step,
			}

			if step == utils.BTIReserveStepCreditCustomer {
				info.Amount = qReq.Amount
			} else {
				info.Amount = "0"
			}

			out = append(out, info)
		}
	}
	return out
}

func btiLogArgs(custID, reserveID, uid, reqID, purchaseID, amount, xmlReq, qReq string) map[string]string {
	return map[string]string{
		"cust_id":     strings.TrimSpace(custID),
		"reserve_id":  strings.TrimSpace(reserveID),
		"uid":         strings.TrimSpace(uid),
		"req_id":      strings.TrimSpace(reqID),
		"purchase_id": strings.TrimSpace(purchaseID),
		"amount":      strings.TrimSpace(amount),
		"xml_req":     strings.TrimSpace(xmlReq),
		"q_req":       strings.TrimSpace(qReq),
	}
}

// btiCreditCustomerActionTypeFromBets 从 CreditCustomer XML 的 Purchases/Selections/Changes/Bets 中取第一条非空 ActionType。
func btiCreditCustomerActionTypeFromBets(x BTICreditCustomerXMLReq) string {
	for _, p := range x.Purchases {
		for _, sel := range p.Selections {
			for _, ch := range sel.Changes {
				for _, bet := range ch.Bets {
					if s := strings.TrimSpace(bet.ActionType); s != "" {
						return s
					}
				}
			}
		}
	}
	return ""
}

// btiDebitCustomerActionTypeFromBets 从 DebitCustomer XML 的 Purchases/Selections/Changes/Bets 中取 ActionType（优先匹配 purchaseID）。
func btiDebitCustomerActionTypeFromBets(x BTIDebitCustomerXMLReq, purchaseID string) string {
	for _, p := range x.Purchases {
		for _, sel := range p.Selections {
			for _, ch := range sel.Changes {
				for _, bet := range ch.Bets {
					if s := strings.TrimSpace(bet.ActionType); s != "" {
						return s
					}
				}
			}
		}
	}
	return ""
}

func btiCreditCustomerLogArgs(custID, billNo, uid, operationNo, amount, xmlReq, qReq, actionType string) map[string]string {
	return btiCustomerLogArgsWithAction(custID, billNo, uid, operationNo, amount, xmlReq, qReq, actionType)
}

func btiCustomerLogArgs(custID, billNo, uid, operationNo, amount, xmlReq, qReq string) map[string]string {
	return map[string]string{
		"cust_id":      strings.TrimSpace(custID),
		"bill_no":      strings.TrimSpace(billNo),
		"uid":          strings.TrimSpace(uid),
		"operation_no": strings.TrimSpace(operationNo),
		"amount":       strings.TrimSpace(amount),
		"xml_req":      strings.TrimSpace(xmlReq),
		"q_req":        strings.TrimSpace(qReq),
	}
}

func btiCustomerLogArgsWithAction(custID, billNo, uid, operationNo, amount, xmlReq, qReq, actionType string) map[string]string {
	m := btiCustomerLogArgs(custID, billNo, uid, operationNo, amount, xmlReq, qReq)
	if strings.TrimSpace(actionType) != "" {
		m["action_type"] = strings.TrimSpace(actionType)
	}
	return m
}

func btiNormalizeBTIAccount(s string, maxLen int) string {
	if maxLen <= 0 {
		maxLen = 50
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			b.WriteRune(r)
			continue
		}
		b.WriteByte('_')
	}
	out := strings.Trim(b.String(), "_")
	if out == "" {
		out = "guest_0"
	}
	if len(out) > maxLen {
		out = out[:maxLen]
	}
	return out
}

func btiParseQueryAndXML[T any](ctx *fasthttp.RequestCtx) (T, error) {
	queryReq, err := btiParseQuery[T](ctx)
	if err != nil {
		return queryReq, err
	}

	xmlReq, err := btiParseXML[T](ctx)
	if err != nil {
		return queryReq, err
	}

	return btiMergePreferPrimary(queryReq, xmlReq), nil
}

func btiParseQuery[T any](ctx *fasthttp.RequestCtx) (T, error) {
	var out T
	params := map[string]string{}
	ctx.QueryArgs().VisitAll(func(k, v []byte) {
		key := btiNormalizeKey(string(k))
		if _, ok := params[key]; !ok {
			params[key] = strings.TrimSpace(string(v))
		}
	})

	raw, err := json.Marshal(params)
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, err
	}
	return out, nil
}

func btiParseXML[T any](ctx *fasthttp.RequestCtx) (T, error) {
	var out T
	body := bytes.TrimSpace(ctx.PostBody())
	if len(body) == 0 || body[0] != '<' {
		return out, nil
	}

	if err := xml.Unmarshal(body, &out); err != nil {
		return out, err
	}
	return out, nil
}

func btiMergePreferPrimary[T any](primary, secondary T) T {
	out := primary
	pv := reflect.ValueOf(&out).Elem()
	sv := reflect.ValueOf(secondary)

	if pv.Kind() != reflect.Struct || sv.Kind() != reflect.Struct {
		return out
	}

	for i := 0; i < pv.NumField(); i++ {
		pf := pv.Field(i)
		sf := sv.Field(i)
		if !pf.CanSet() {
			continue
		}
		if pf.IsZero() && !sf.IsZero() {
			pf.Set(sf)
		}
	}
	return out
}

func btiNormalizeKey(key string) string {
	key = strings.TrimSpace(strings.ToLower(key))
	key = strings.ReplaceAll(key, "-", "_")
	return key
}

func btiFirstNonEmptyValues(values ...string) string {
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v != "" {
			return v
		}
	}
	return ""
}

func btiCountryCode(mb modules.Member) string {
	if iso2, ok := btiDialCodeToISO2[btiNormalizeDialCode(mb.CountryCode)]; ok {
		return iso2
	}

	return ""
}

func btiNormalizeDialCode(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range raw {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	code := strings.TrimLeft(b.String(), "0")
	// keep a single zero if code is all zeros
	if code == "" && b.Len() > 0 {
		code = "0"
	}
	return code
}
