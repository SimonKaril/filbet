package platform

import (
	"database/sql"
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"net/url"
	"strings"

	"github.com/levi380/contrib/helper"
	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
	"github.com/valyala/fastjson"
)

type single_sexy_t struct{}

// 试玩游戏启动
func (single_sexy_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_sexy_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {

	var p fastjson.Parser

	config, curNode := utils.GetPlatConfig(args["uid"], "sexy", args["gamecode"])
	playerID := utils.GenSpecialVenuePlayerId(curNode, "A", args["phone"])

	//请求格式
	params := url.Values{}
	params.Set("cert", config.Sexy.Cert)
	params.Set("agentId", config.Sexy.Merchant)
	params.Set("userId", playerID)
	params.Set("currency", "PHP")
	params.Set("language", "en")
	params.Set("betLimit", fmt.Sprintf(`{"SEXYBCRT":{"LIVE":{"limitId":[%s]}}}`, config.Sexy.BetLimit))

	header := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
	requestURI := fmt.Sprintf("%s/wallet/createMember", config.Sexy.API)
	requestBody := []byte(params.Encode())
	statusCode, body, err := utils.HttpPostWithPushLog(requestBody, args["username"], "Sexy", requestURI, header)
	ctx.Logger().Printf("sexy.Reg.curNode=%d, requestURI=%v,body=%v, statusCode=%v, res=%v, err=%v\n",
		curNode, requestURI, string(requestBody), statusCode, string(body), err)
	if err != nil {
		return errors.New("platform reg error")
	}

	if statusCode != fasthttp.StatusOK {
		return fmt.Errorf("Reg.statusCode=%d, %v", statusCode, string(body))
	}

	v, err := p.ParseBytes(body)
	if err != nil {
		return errors.New("platform reg error")
	}

	if string(v.GetStringBytes("status")) == "0000" || string(v.GetStringBytes("status")) == "1001" {
		return nil
	}

	return errors.New("platform reg error")
}

func (single_sexy_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	var p fastjson.Parser

	gameCode := args["gamecode"]
	config, curNode := utils.GetPlatConfig(args["uid"], "sexy", gameCode)
	playerID := utils.GenSpecialVenuePlayerId(curNode, "A", args["phone"])

	isMobileLogin := "true"
	if args["deviceType"] == "1" {
		isMobileLogin = "false"
	}

	params := url.Values{}
	params.Set("cert", config.Sexy.Cert)
	params.Set("agentId", config.Sexy.Merchant)
	params.Set("userId", playerID)
	params.Set("isMobileLogin", isMobileLogin)
	params.Set("language", "en")
	params.Set("platform", "SEXYBCRT")
	params.Set("gameType", "LIVE")
	params.Set("hall", "SEXY")
	params.Set("gameCode", gameCode)
	params.Set("betLimit", fmt.Sprintf(`{"SEXYBCRT":{"LIVE":{"limitId":[%s]}}}`, config.Sexy.BetLimit))

	//fmt.Println(params)
	header := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
	requestURI := fmt.Sprintf("%s/wallet/doLoginAndLaunchGame", config.Sexy.API)
	requestBody := []byte(params.Encode())
	statusCode, body, err := utils.HttpPostWithPushLog(requestBody, args["username"], "Sexy", requestURI, header)
	ctx.Logger().Printf("sexy.Launch.curNode=%d, requestURI=%v, body=%v, statusCode=%v, res=%v, err=%v\n",
		curNode, requestURI, string(requestBody), statusCode, string(body), err)
	if err != nil {
		return "", errors.New("platform login error")
	}

	if statusCode != fasthttp.StatusOK {
		return "", fmt.Errorf("Launch.statusCode=%d, res=%s", statusCode, string(body))
	}

	v, err := p.ParseBytes(body)
	if err != nil {
		return "", errors.New("platform login error")
	}

	if string(v.GetStringBytes("status")) == "0000" {
		loginUrl := string(v.GetStringBytes("url"))
		extension := v.GetArray("extension")
		if extension == nil || len(extension) == 0 {
			return loginUrl, nil
		}
		for _, val := range extension {
			exUrl, err := val.StringBytes()
			if err == nil {
				loginUrl = fmt.Sprintf("%s,%s", loginUrl, string(exUrl))
			}
		}
		return loginUrl, nil
	}

	return "", errors.New("platform login error")
}

// AECheck 验签
func AECheck(ctx *fasthttp.RequestCtx, date, signStr string) SexyResult {

	res := SexyResult{
		Status:    "1028",
		UserId:    "",
		Balance:   0.000,
		BalanceTs: date,
	}
	if signStr == utils.SubPlatConfig.Sexy.Cert ||
		signStr == utils.PlatConfig.Sexy.Cert {
		res.Status = "0000"
		return res
	}

	res.Status = "1027"
	return res
}

// AEZRBalance 查询余额
func AEZRBalance(date string, data []byte) SexyResult {

	res := SexyResult{
		Status:    "0000",
		UserId:    "Success",
		Balance:   0.000,
		BalanceTs: date,
	}

	var p fastjson.Parser
	v, err := p.ParseBytes(data)
	if err != nil {
		res.Status = "1036"
		res.Desc = "Invalid parameters."
		return res
	}

	userId := string(v.GetStringBytes("userId"))
	res.UserId = userId

	playerID := utils.ParseSpecialPlayerId(userId, "A")
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		res.Status = "1002"
		res.Desc = "Account is not exists"
		return res
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		res.Status = "1045"
		res.Desc = "Add account statement failed."
		return res
	}

	res.Balance, _ = balance.Truncate(3).Float64()
	return res
}

// AEBet 投注
func AEBet(ctx *fasthttp.RequestCtx, date string, data []byte) SexyResult {

	res := SexyResult{
		Status:    "0000",
		Balance:   0.000,
		BalanceTs: date,
		Desc:      "Success.",
	}

	req := SexyBetReqData{}
	err := helper.JsonUnmarshal(data, &req)
	if err != nil {
		res.Status = "1036"
		res.Desc = "Invalid parameters."
		return res
	}

	if len(req.Txns) == 0 {
		res.Status = "1036"
		res.Desc = "Invalid parameters."
		return res
	}

	playerID := utils.ParseSpecialPlayerId(req.Txns[0].UserId, "A")
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		res.Status = "1002"
		res.Desc = "Account is not exists"
		return res
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		res.Status = "1045"
		res.Desc = "Add account statement failed."
		return res
	}

	for _, v := range req.Txns {

		betAmount := decimal.NewFromFloat(v.BetAmount)
		if betAmount.GreaterThan(balance) {
			res.Balance, _ = balance.Truncate(3).Float64()
			res.Status = "1018"
			res.Desc = "Not Enough Balance"
			return res
		}

		//trans, err := utils.BetTransactionFindOne(v.PlatformTxId, v.RoundId)
		trans, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, v.PlatformTxId, v.RoundId, "", 1)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		} else if err == nil {
			if trans.State == utils.OrderStateRunning {
				res.Status = "1016"
				res.Desc = "TxCode already operation!"
				return res
			} else if trans.State == utils.OrderStateCancelled {
				res.Status = "1043"
				res.Desc = "Bet has canceled."
				return res
			} else if trans.State == utils.OrderStateSettled {
				res.Status = "1044"
				res.Desc = "Invalid bet."
				return res
			}
		}

		ts := utils.UTCUnixMilli(ctx)
		curGame, _ := utils.CacheGameFindOne("sexy", v.GameCode)
		transArg := utils.TransactionArg{
			BillNo:      v.PlatformTxId,
			OperationNo: v.RoundId,
			PlatformID:  curGame.PlatformId,
			Amount:      betAmount,
			CreatedAt:   ts,
			GenType:     1,
			IsCmpl:      utils.GameIsCompliance(curGame),
			Provider:    "sexy",
			CashType:    modules.TransactionBet,
		}
		_, err = utils.TransactionSub(mb, transArg)
		//_, err = utils.TransactionBetExecWithMap(mb, v.PlatformTxId, v.RoundId, "", pid, balance, betAmount, ts, 1)
		if err != nil {
			res.Balance, _ = balance.Truncate(3).Float64()
			if strings.HasPrefix(err.Error(), "Error 1062") {
				res.Status = "1038"
				res.Desc = "Duplicate transaction."
				return res
			}

			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		}

		balance, _ = utils.MemberBalance(mb.Uid)
	}

	res.Balance, _ = balance.Truncate(3).Float64()
	return res
}

// AESettle 结算派彩
func AESettle(ctx *fasthttp.RequestCtx, date string, data []byte) SexyResult {

	res := SexyResult{
		Status:    "0000",
		Desc:      "Success",
		BalanceTs: date,
	}

	req := SexySettleReqData{}
	err := helper.JsonUnmarshal(data, &req)
	if err != nil {
		res.Status = "1036"
		res.Desc = "Invalid parameters."
		return res
	}

	if len(req.Txns) == 0 {
		res.Status = "1036"
		res.Desc = "Invalid parameters."
		return res
	}

	balance := decimal.NewFromFloat(0)
	for _, v := range req.Txns {

		//gameType := SexyGameType[v.Platform]
		//pid := SexyPlatformPID[v.Platform]
		//platformName := SexyAPIName[v.Platform]

		playerID := utils.ParseSpecialPlayerId(v.UserId, "A")
		mb, err := utils.MemberFindOne(playerID)
		if err != nil || mb.State != 0 {
			res.Status = "1002"
			res.Desc = "Account is not exists"
			return res
		}

		balance, err = utils.MemberBalance(mb.Uid)
		if err != nil {
			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		}

		// 投注额
		betAmount := decimal.NewFromFloat(v.BetAmount)
		// 返还金额 (包含下注金额)
		winAmount := decimal.NewFromFloat(v.WinAmount)
		// 输赢
		netAmount := winAmount.Sub(betAmount)
		//err = utils.BetTransactionExists(v.PlatformTxId, v.RoundId)
		_, err = utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, v.PlatformTxId, v.RoundId, "", 1)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		}

		if errors.Is(err, sql.ErrNoRows) {
			res.Status = "1017"
			res.Desc = "TxCode is not exist"
			return res
		}

		//err = utils.PayoutTransactionExists(v.PlatformTxId, v.RoundId)
		_, err = utils.TransactionFindOneByMap(modules.TransactionPayout, mb.Uid, v.PlatformTxId, v.RoundId, "", 1)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		}

		// 重复发送，直接返回
		if err == nil {
			res.Balance, _ = balance.Truncate(3).Float64()
			return res
		}

		ts := utils.UTCUnixMilli(ctx)
		curGame, _ := utils.CacheGameFindOne("sexy", v.GameCode)
		transArg := utils.TransactionArg{
			BillNo:      v.PlatformTxId,
			OperationNo: v.RoundId,
			PlatformID:  curGame.PlatformId,
			Amount:      winAmount,
			CreatedAt:   ts,
			GenType:     1,
			IsCmpl:      utils.GameIsCompliance(curGame),
			Provider:    "sexy",
			CashType:    modules.TransactionPayout,
		}
		_, err = utils.TransactionAdd(mb, transArg)
		//_, err = utils.TransactionSettleExecWithMap(mb, v.PlatformTxId, v.RoundId, "", pid, balance, winAmount, ts, 1)
		if err != nil {
			if strings.HasPrefix(err.Error(), "Error 1062") {
				continue
			}

			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		}

		balance, _ = utils.MemberBalance(mb.Uid)
		domain, _ := utils.GetLoginDomain(mb.Uid)
		validBet := decimal.NewFromFloat(v.Turnover)
		//写入注单
		gm := modules.GameRecord{
			Id:             helper.GenId(),
			BillNoHash:     utils.Xxhash(v.PlatformTxId, 0),
			BillNo:         v.PlatformTxId,
			RoundId:        v.RoundId,
			PlatformBillNo: v.PlatformTxId,
			PlatformId:     curGame.PlatformId,
			PlatformName:   curGame.PlatformName,
			PlayerName:     v.UserId,
			Detail:         fmt.Sprintf(`["%s-%s"]`, v.GameName, v.BetType),
			GameName:       curGame.EnName,
			GameCode:       v.GameCode,
			ParentName:     mb.ParentName,
			ParentUid:      mb.ParentUid,
			Uid:            mb.Uid,
			Username:       mb.Username,
			Phone:          mb.Phone,
			Prefix:         utils.Prefix,
			CreatedAt:      ts,
			UpdatedAt:      ts,
			GameClass:      curGame.GameType,
			BetAmount:      betAmount.Abs().String(),
			ValidBetAmount: validBet.String(),
			NetAmount:      netAmount.String(),
			Tester:         mb.Tester,
			State:          1,
			BetTime:        ts,
			SettleTime:     ts,
			Domain:         domain,
			ShopId:         uint64(mb.Sid),
			Node:           utils.GetOrderGameNode(curGame.PlatformName, mb.Uid, v.GameCode),
		}

		if bts, ok := SexyBetTypes[v.GameName]; ok {
			if detail, ok := bts.Bts[v.BetType]; ok {
				gm.Detail = fmt.Sprintf(`["%s-%s"]`, bts.GameName, detail)
			}
		}

		calArg := utils.CalOrderValidBetAmountArg{
			VenueTag:    "sexy",
			GameClass:   curGame.GameType,
			ValidAmount: validBet,
			NetAmount:   netAmount,
		}
		//计算有效投注
		validAmount := utils.CalOrderValidBetAmount(calArg)
		gm.ValidBetAmount = validAmount.String()

		// 写入到数据库中
		_ = utils.ProduceBetOrder(gm)
	}

	return res
}

// AEResettle 重新结算
func AEResettle(ctx *fasthttp.RequestCtx, date string, data []byte) SexyResult {

	res := SexyResult{
		Status:    "0000",
		Desc:      "Success",
		BalanceTs: date,
	}
	req := SexySettleReqData{}
	err := helper.JsonUnmarshal(data, &req)
	if err != nil {
		res.Status = "1036"
		res.Desc = "Invalid parameters."
		return res
	}

	if len(req.Txns) == 0 {
		res.Status = "1036"
		res.Desc = "Invalid parameters."
		return res
	}

	balance := decimal.NewFromFloat(0)
	for _, v := range req.Txns {

		//gameType := SexyGameType[v.Platform]
		//pid := SexyPlatformPID[v.Platform]
		//platformName := SexyAPIName[v.Platform]

		playerID := utils.ParseSpecialPlayerId(v.UserId, "A")
		mb, err := utils.MemberFindOne(playerID)
		if err != nil || mb.State != 0 {
			res.Status = "1002"
			res.Desc = "Account is not exists"
			return res
		}

		balance, err = utils.MemberBalance(mb.Uid)
		if err != nil {
			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		}

		// 投注额
		betAmount := decimal.NewFromFloat(v.BetAmount)
		// 返还金额 (包含下注金额)
		winAmount := decimal.NewFromFloat(v.WinAmount)
		// 有效投注
		netAmount := winAmount.Sub(betAmount)
		//bTrx, err := utils.BetTransactionFindOne(v.PlatformTxId, v.RoundId)
		bTrx, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, v.PlatformTxId, v.RoundId, "", 1)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		}

		if errors.Is(err, sql.ErrNoRows) {
			res.Status = "1017"
			res.Desc = "TxCode is not exist"
			return res
		}

		//sTrx, err := utils.PayoutTransactionFindOne(v.PlatformTxId, v.RoundId)
		sTrx, err := utils.TransactionFindOneByMap(modules.TransactionPayout, mb.Uid, v.PlatformTxId, v.RoundId, "", 1)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		}

		payoutAmount, _ := decimal.NewFromString(sTrx.Amount)
		amount := winAmount.Sub(payoutAmount)

		ts := utils.UTCUnixMilli(ctx)
		curGame, _ := utils.CacheGameFindOne("sexy", v.GameCode)
		// 没有结算记录
		if errors.Is(err, sql.ErrNoRows) && bTrx.State == utils.OrderStateRunning {
			//重新结算为输
			if winAmount.IsNegative() {
				res.Status = "1039"
				res.Desc = "Transaction not found."
				return res
			}

			transArg := utils.TransactionArg{
				BillNo:      v.PlatformTxId,
				OperationNo: v.RoundId,
				PlatformID:  curGame.PlatformId,
				Amount:      amount,
				CreatedAt:   ts,
				GenType:     1,
				IsCmpl:      utils.GameIsCompliance(curGame),
				Provider:    "sexy",
				CashType:    modules.TransactionPayout,
			}
			_, err = utils.TransactionAdd(mb, transArg)
			//_, err = utils.TransactionSettleExecWithMap(mb, v.PlatformTxId, v.RoundId, "", pid, balance, amount, ts, 1)
			if err != nil {
				res.Balance, _ = balance.Truncate(3).Float64()
				if strings.HasPrefix(err.Error(), "Error 1062") {
					continue
				}

				res.Status = "1045"
				res.Desc = "Add account statement failed."
				return res
			}
			// 重新结算为赢，帐变类型为派彩
		} else {
			transArg := utils.TransactionArg{
				BillNo:      v.PlatformTxId,
				OperationNo: v.RoundId,
				PlatformID:  curGame.PlatformId,
				Amount:      amount.Abs(),
				CreatedAt:   ts,
				GenType:     1,
				IsCmpl:      utils.GameIsCompliance(curGame),
				Provider:    "sexy",
				CashType:    modules.TransactionResettleDeduction,
			}

			if amount.IsNegative() {
				_, err = utils.TransactionSub(mb, transArg)
			} else {
				transArg.CashType = modules.TransactionResettlePlus
				_, err = utils.TransactionAdd(mb, transArg)
			}
			//_, err = utils.TransactionResettleExecWithMap(mb, v.PlatformTxId, v.RoundId, pid, balance, amount, cashType, ts, 1)
			if err != nil {
				res.Balance, _ = balance.Truncate(3).Float64()
				if strings.HasPrefix(err.Error(), "Error 1062") {
					continue
				}

				res.Status = "1045"
				res.Desc = "Add account statement failed."
				return res
			}
		}

		balance, _ = utils.MemberBalance(mb.Uid)
		domain, _ := utils.GetLoginDomain(mb.Uid)
		validBet := decimal.NewFromFloat(v.Turnover)
		//写入注单
		gm := modules.GameRecord{
			Id:             helper.GenId(),
			BillNoHash:     utils.Xxhash(v.PlatformTxId, 0),
			BillNo:         v.PlatformTxId,
			RoundId:        v.RoundId,
			PlatformBillNo: v.PlatformTxId,
			PlatformId:     curGame.PlatformId,
			PlatformName:   curGame.PlatformName,
			PlayerName:     v.UserId,
			Detail:         fmt.Sprintf(`["%s-%s"]`, v.GameName, v.BetType),
			GameName:       curGame.EnName,
			GameCode:       v.GameCode,
			ParentName:     mb.ParentName,
			ParentUid:      mb.ParentUid,
			Uid:            mb.Uid,
			Username:       mb.Username,
			Phone:          mb.Phone,
			Prefix:         utils.Prefix,
			CreatedAt:      ts,
			UpdatedAt:      ts,
			GameClass:      curGame.GameType,
			BetAmount:      betAmount.Abs().String(),
			ValidBetAmount: validBet.String(),
			NetAmount:      netAmount.String(),
			Tester:         mb.Tester,
			State:          1,
			BetTime:        ts,
			SettleTime:     ts,
			Domain:         domain,
			ShopId:         uint64(mb.Sid),
			Node:           utils.GetOrderGameNode(curGame.PlatformName, mb.Uid, v.GameCode),
		}

		if bts, ok := SexyBetTypes[v.GameName]; ok {
			if detail, ok := bts.Bts[v.BetType]; ok {
				gm.Detail = fmt.Sprintf(`["%s-%s"]`, bts.GameName, detail)
			}
		}

		calArg := utils.CalOrderValidBetAmountArg{
			VenueTag:    "sexy",
			GameClass:   curGame.GameType,
			ValidAmount: validBet,
			NetAmount:   netAmount,
		}
		//计算有效投注
		validAmount := utils.CalOrderValidBetAmount(calArg)
		gm.ValidBetAmount = validAmount.String()

		// 写入到数据库中
		_ = utils.ProduceBetOrder(gm)
	}

	return res
}

// AECancelBet 取消投注
func AECancelBet(ctx *fasthttp.RequestCtx, date string, data []byte) SexyResult {

	res := SexyResult{
		Status:    "0000",
		Desc:      "Success",
		BalanceTs: date,
	}

	req := SexyCancelBetReqData{}
	err := helper.JsonUnmarshal(data, &req)
	if err != nil {
		res.Status = "1036"
		res.Desc = "Invalid parameters."
		return res
	}

	if len(req.Txns) == 0 {
		res.Status = "1036"
		res.Desc = "Invalid parameters."
		return res
	}

	playerID := utils.ParseSpecialPlayerId(req.Txns[0].UserId, "A")
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		res.Status = "1002"
		res.Desc = "Account is not exists"
		return res
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		res.Status = "1045"
		res.Desc = "Add account statement failed."
		return res
	}

	for _, v := range req.Txns {
		//trans, err := utils.BetTransactionFindOne(v.PlatformTxId, v.RoundId)
		trans, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, v.PlatformTxId, v.RoundId, "", 1)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		}

		//投注
		ts := utils.UTCUnixMilli(ctx)
		betAmount, _ := decimal.NewFromString(trans.Amount)
		curGame, _ := utils.CacheGameFindOne("sexy", v.GameCode)
		if err == nil {
			if trans.State == utils.OrderStateCancelled {
				continue
			}

			transArg := utils.TransactionArg{
				BillNo:      v.PlatformTxId,
				OperationNo: v.RoundId,
				PlatformID:  modules.Sexy,
				Amount:      betAmount.Abs(),
				CreatedAt:   ts,
				GenType:     1,
				IsCmpl:      utils.GameIsCompliance(curGame),
				Provider:    "sexy",
				CashType:    modules.TransactionBetCancel,
			}
			_, err = utils.TransactionAdd(mb, transArg)
			//_, err = utils.TransactionCancelExecWithMap(mb, v.PlatformTxId, v.RoundId, modules.Sexy, balance, betAmount.Abs(), ts, 1)
		} else { //提前收到取消
			transArg := utils.TransactionArg{
				BillNo:      v.PlatformTxId,
				OperationNo: v.PlatformTxId,
				PlatformID:  modules.Sexy,
				Remark:      "advance_cancel:" + v.PlatformTxId,
				Amount:      betAmount.Abs(),
				CreatedAt:   ts,
				GenType:     1,
				IsCmpl:      utils.GameIsCompliance(curGame),
				Provider:    "sexy",
			}
			err = utils.TransactionAdvanceCancel(mb, transArg)
			//err = utils.TransactionAdvanceCancelExecWithMap(mb, v.PlatformTxId, v.PlatformTxId, v.PlatformTxId, balance, decimal.Zero, ts, 1)
		}
		if err != nil {
			res.Balance, _ = balance.Truncate(3).Float64()
			if strings.HasPrefix(err.Error(), "Error 1062") {
				res.Status = "1038"
				res.Desc = "Duplicate transaction."
				return res
			}

			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		}

		balance, _ = utils.MemberBalance(mb.Uid)
		//record := map[string]interface{}{
		//	"bill_no_hash":     utils.Xxhash(v.PlatformTxId, 0),
		//	"bill_no":          v.PlatformTxId,
		//	"state":            2,
		//	"valid_bet_amount": "0",
		//	"net_amount":       "0",
		//	"updated_at":       ts,
		//}
		gm := modules.GameRecord{
			BillNoHash:     utils.Xxhash(v.PlatformTxId, 0),
			BillNo:         v.PlatformTxId,
			State:          2,
			ValidBetAmount: "0",
			NetAmount:      "0",
			UpdatedAt:      ts,
			Prefix:         utils.Prefix,
		}

		// 写入到数据库中
		_ = utils.ProduceBetOrder(gm)
	}

	res.Balance, _ = balance.Truncate(3).Float64()
	return res
}

// 取消派彩
func AEUnsettle(ctx *fasthttp.RequestCtx, date string, data []byte) SexyResult {

	res := SexyResult{
		Status:    "0000",
		Desc:      "Success",
		BalanceTs: date,
	}

	req := SexyUnsettleReqData{}
	err := helper.JsonUnmarshal(data, &req)
	if err != nil {
		res.Status = "1036"
		res.Desc = "Invalid parameters."
		return res
	}

	if len(req.Txns) == 0 {
		res.Status = "1036"
		res.Desc = "Invalid parameters."
		return res
	}

	//balance := decimal.NewFromFloat(0)
	for _, v := range req.Txns {
		playerID := utils.ParseSpecialPlayerId(v.UserId, "A")
		mb, err := utils.MemberFindOne(playerID)
		if err != nil || mb.State != 0 {
			res.Status = "1002"
			res.Desc = "Account is not exists"
			return res
		}

		//balance, err = utils.MemberBalance(mb.Uid)
		//if err != nil {
		//	res.Status = "1045"
		//	res.Desc = "Add account statement failed."
		//	return res
		//}

		//bTrx, err := utils.BetTransactionFindOne(v.PlatformTxId, v.RoundId)
		bTrx, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, v.PlatformTxId, v.RoundId, "", 1)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		} else if errors.Is(err, sql.ErrNoRows) {
			res.Status = "1039"
			res.Desc = "Transaction not found."
			return res
		}

		if bTrx.State == utils.OrderStateRunning {
			return res
		}

		if bTrx.State != utils.OrderStateSettled {
			res.Status = "1044"
			res.Desc = "Invalid bet."
			return res
		}

		settleAmount := decimal.Zero
		//sTrx, err := utils.PayoutTransactionFindOne(v.PlatformTxId, v.RoundId)
		sTrx, err := utils.TransactionFindOneByMap(modules.TransactionPayout, mb.Uid, v.PlatformTxId, v.RoundId, "", 1)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		}

		// 结算为赢
		if err == nil {
			settleAmount, _ = decimal.NewFromString(sTrx.Amount)
		}

		//投注
		ts := utils.UTCUnixMilli(ctx)
		curGame, _ := utils.CacheGameFindOne("sexy", v.GameCode)
		transArg := utils.TransactionArg{
			BillNo:      v.PlatformTxId,
			OperationNo: v.RoundId,
			PlatformID:  curGame.PlatformId,
			Amount:      settleAmount.Abs(),
			CreatedAt:   ts,
			GenType:     1,
			IsCmpl:      utils.GameIsCompliance(curGame),
			Provider:    "sexy",
			CashType:    modules.TransactionBetCancel,
		}
		_, err = utils.TransactionAdd(mb, transArg)
		//_, err = utils.TransactionCancelExecWithMap(mb, v.PlatformTxId, v.RoundId, pid, balance, settleAmount.Abs(), ts, 1)
		if err != nil {
			if strings.HasPrefix(err.Error(), "Error 1062") {
				res.Status = "1038"
				res.Desc = "Duplicate transaction."
				return res
			}

			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		}

		//balance, _ = utils.MemberBalance(mb.Uid)
		//record := map[string]interface{}{
		//	"bill_no_hash":     utils.Xxhash(v.PlatformTxId, 0),
		//	"bill_no":          v.PlatformTxId,
		//	"state":            0,
		//	"valid_bet_amount": "0",
		//	"net_amount":       "0",
		//	"updated_at":       ts,
		//}
		gm := modules.GameRecord{
			BillNoHash:     utils.Xxhash(v.PlatformTxId, 0),
			BillNo:         v.PlatformTxId,
			State:          2,
			ValidBetAmount: "0",
			NetAmount:      "0",
			UpdatedAt:      ts,
			Prefix:         utils.Prefix,
		}

		// 写入到数据库中
		_ = utils.ProduceBetOrder(gm)
	}

	return res
}

// AEVoidBet 无效单
func AEVoidBet(ctx *fasthttp.RequestCtx, date string, data []byte) SexyResult {

	res := SexyResult{
		Status:    "0000",
		Desc:      "Success",
		BalanceTs: date,
	}

	req := SexyVoidBetReqData{}
	err := helper.JsonUnmarshal(data, &req)
	if err != nil {
		res.Status = "1036"
		res.Desc = "Invalid parameters."
		return res
	}

	if len(req.Txns) == 0 {
		res.Status = "1036"
		res.Desc = "Invalid parameters."
		return res
	}

	for _, v := range req.Txns {
		playerID := utils.ParseSpecialPlayerId(v.UserId, "A")
		mb, err := utils.MemberFindOne(playerID)
		if err != nil || mb.State != 0 {
			res.Status = "1002"
			res.Desc = "Account is not exists"
			return res
		}

		//balance, err = utils.MemberBalance(mb.Uid)
		//if err != nil {
		//	res.Status = "1045"
		//	res.Desc = "Add account statement failed."
		//	return res
		//}

		//trans, err := utils.BetTransactionFindOne(v.PlatformTxId, v.RoundId)
		trans, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, v.PlatformTxId, v.RoundId, "", 1)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		} else if errors.Is(err, sql.ErrNoRows) {
			res.Status = "1017"
			res.Desc = "TxCode is not exist"
			return res
		}

		if trans.State == utils.OrderStateCancelled {
			continue
		}

		//投注
		ts := utils.UTCUnixMilli(ctx)
		betAmount, _ := decimal.NewFromString(trans.Amount)
		curGame, _ := utils.CacheGameFindOne("sexy", v.GameCode)
		transArg := utils.TransactionArg{
			BillNo:      v.PlatformTxId,
			OperationNo: v.RoundId,
			PlatformID:  modules.Sexy,
			Amount:      betAmount.Abs(),
			CreatedAt:   ts,
			GenType:     1,
			IsCmpl:      utils.GameIsCompliance(curGame),
			Provider:    "sexy",
			CashType:    modules.TransactionBetCancel,
		}
		_, err = utils.TransactionAdd(mb, transArg)
		//_, err = utils.TransactionCancelExecWithMap(mb, v.PlatformTxId, v.RoundId, modules.Sexy, balance, betAmount.Abs(), ts, 1)
		if err != nil {
			if strings.HasPrefix(err.Error(), "Error 1062") {
				continue
			}

			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		}

		//record := map[string]interface{}{
		//	"bill_no_hash":     utils.Xxhash(v.PlatformTxId, 0),
		//	"bill_no":          v.PlatformTxId,
		//	"state":            2,
		//	"valid_bet_amount": "0",
		//	"net_amount":       "0",
		//	"updated_at":       ts,
		//}
		gm := modules.GameRecord{
			BillNoHash:     utils.Xxhash(v.PlatformTxId, 0),
			BillNo:         v.PlatformTxId,
			State:          2,
			ValidBetAmount: "0",
			NetAmount:      "0",
			UpdatedAt:      ts,
			Prefix:         utils.Prefix,
		}

		// 写入到数据库中
		_ = utils.ProduceBetOrder(gm)
	}

	return res
}

// AEVoidSettle 无效单
func AEVoidSettle(ctx *fasthttp.RequestCtx, date string, data []byte) SexyResult {

	res := SexyResult{
		Status:    "0000",
		Desc:      "Success",
		BalanceTs: date,
	}

	req := SexyVoidSettleReqData{}
	err := helper.JsonUnmarshal(data, &req)
	if err != nil {
		res.Status = "1036"
		res.Desc = "Invalid parameters."
		return res
	}

	if len(req.Txns) == 0 {
		res.Status = "1036"
		res.Desc = "Invalid parameters."
		return res
	}

	//balance := decimal.NewFromFloat(0)
	for _, v := range req.Txns {
		playerID := utils.ParseSpecialPlayerId(v.UserId, "A")
		mb, err := utils.MemberFindOne(playerID)
		if err != nil || mb.State != 0 {
			res.Status = "1002"
			res.Desc = "Account is not exists"
			return res
		}

		//balance, err = utils.MemberBalance(mb.Uid)
		//if err != nil {
		//	res.Status = "1045"
		//	res.Desc = "Add account statement failed."
		//	return res
		//}

		cashTypes := []int{
			modules.TransactionBet,
			modules.TransactionPayout,
		}
		trans, err := utils.BatchTransactionGetByMap(cashTypes, mb.Uid, v.PlatformTxId, "", "", 1)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		} else if errors.Is(err, sql.ErrNoRows) {
			res.Status = "1017"
			res.Desc = "TxCode is not exist"
			return res
		}

		betAmount, _ := decimal.NewFromString(trans[0].Amount)
		payAmount := decimal.Zero
		// 重复发送，直接返回
		if len(trans) == 0 {
			payAmount, _ = decimal.NewFromString(trans[1].Amount)
		}

		cancelCashTypes := []int{
			modules.TransactionCancelPayout,
			modules.TransactionBetCancel,
		}
		_, err = utils.BatchTransactionGetByMap(cancelCashTypes, mb.Uid, v.PlatformTxId, "", "", 1)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		}

		if err == nil {
			return res
		}

		amount := payAmount.Sub(betAmount)
		ts := utils.UTCUnixMilli(ctx)
		curGame, _ := utils.CacheGameFindOne("sexy", v.GameCode)
		transArg := utils.TransactionArg{
			BillNo:      v.PlatformTxId,
			OperationNo: "",
			PlatformID:  modules.Sexy,
			Amount:      amount.Abs(),
			CreatedAt:   ts,
			GenType:     1,
			IsCmpl:      utils.GameIsCompliance(curGame),
			Provider:    "sexy",
		}

		// 需要扣除的金额
		if amount.IsPositive() {
			transArg.CashType = modules.TransactionCancelPayout
			_, err = utils.TransactionSub(mb, transArg)
			//_, err = utils.TransactionCancelExecWithMap(mb, v.PlatformTxId, "", modules.Sexy, balance, amount.Abs(), ts, 1)
		} else {
			transArg.CashType = modules.TransactionBetCancel
			_, err = utils.TransactionAdd(mb, transArg)
			//_, err = utils.TransactionCancelExecWithMap(mb, v.PlatformTxId, "", modules.Sexy, balance, amount.Abs(), ts, 1)
		}

		if err != nil {
			if strings.HasPrefix(err.Error(), "Error 1062") {
				continue
			}

			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		}

		//balance, _ = utils.MemberBalance(mb.Uid)
		//record := map[string]interface{}{
		//	"bill_no_hash":       utils.Xxhash(v.PlatformTxId, 0),
		//	"bill_no":            v.PlatformTxId,
		//	"state":              2,
		//	"valid_bet_amount":   "0",
		//	"net_amount":         "0",
		//	"g_valid_bet_amount": "0",
		//	"g_net_amount":       "0",
		//	"rebate_amount":      "0",
		//	"updated_at":         ts,
		//}
		gm := modules.GameRecord{
			BillNoHash:     utils.Xxhash(v.PlatformTxId, 0),
			BillNo:         v.PlatformTxId,
			State:          2,
			ValidBetAmount: "0",
			NetAmount:      "0",
			UpdatedAt:      ts,
			Prefix:         utils.Prefix,
		}

		// 写入到数据库中
		_ = utils.ProduceBetOrder(gm)
	}

	return res
}

// AETip 打赏
func AETip(ctx *fasthttp.RequestCtx, date string, data []byte) SexyResult {

	res := SexyResult{
		Status:    "0000",
		Desc:      "Success",
		BalanceTs: date,
	}

	req := SexyTipReqData{}
	err := helper.JsonUnmarshal(data, &req)
	if err != nil {
		res.Status = "1036"
		res.Desc = "Invalid parameters."
		return res
	}

	if len(req.Txns) == 0 {
		res.Status = "1036"
		res.Desc = "Invalid parameters."
		return res
	}

	playerID := utils.ParseSpecialPlayerId(req.Txns[0].UserId, "A")
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		res.Status = "1002"
		res.Desc = "Account is not exists"
		return res
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		res.Status = "1045"
		res.Desc = "Add account statement failed."
		return res
	}

	for _, v := range req.Txns {
		tipAmount := decimal.NewFromFloat(v.Tip)
		if tipAmount.GreaterThan(balance) {
			res.Balance, _ = balance.Truncate(3).Float64()
			res.Status = "1018"
			res.Desc = "Not Enough Balance"
			return res
		}

		ts := utils.UTCUnixMilli(ctx)
		curGame, _ := utils.CacheGameFindOne("sexy", v.GameCode)
		transArg := utils.TransactionArg{
			BillNo:     v.PlatformTxId,
			PlatformID: modules.Sexy,
			Amount:     tipAmount.Abs(),
			CreatedAt:  ts,
			GenType:    1,
			IsCmpl:     utils.GameIsCompliance(curGame),
			Provider:   "sexy",
			CashType:   modules.TransactionBonusWin,
		}
		_, err = utils.TransactionAdd(mb, transArg)
		//_, err := utils.TransactionBonusWinExecWithMap(mb, v.PlatformTxId, "", modules.Sexy, balance, tipAmount.Abs(), ts, 1)
		if err != nil {
			res.Balance, _ = balance.Truncate(3).Float64()
			if strings.HasPrefix(err.Error(), "Error 1062") {
				res.Status = "1038"
				res.Desc = "Duplicate transaction."
				return res
			}

			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		}

		balance, _ = utils.MemberBalance(mb.Uid)
	}

	res.Balance, _ = balance.Truncate(3).Float64()
	return res
}

// AECancelTip 取消打赏
func AECancelTip(ctx *fasthttp.RequestCtx, date string, data []byte) SexyResult {

	res := SexyResult{
		Status:    "0000",
		Desc:      "Success",
		BalanceTs: date,
	}

	req := SexyCancelTipReqData{}
	err := helper.JsonUnmarshal(data, &req)
	if err != nil {
		res.Status = "1036"
		res.Desc = "Invalid parameters."
		return res
	}

	if len(req.Txns) == 0 {
		res.Status = "1036"
		res.Desc = "Invalid parameters."
		return res
	}

	playerID := utils.ParseSpecialPlayerId(req.Txns[0].UserId, "A")
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		res.Status = "1002"
		res.Desc = "Account is not exists"
		return res
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		res.Status = "1045"
		res.Desc = "Add account statement failed."
		return res
	}

	for _, v := range req.Txns {
		//trans, err := utils.TipTransactionFindOne(v.PlatformTxId, "")
		trans, err := utils.TransactionFindOneByMap(modules.TransactionBonusWin, mb.Uid, v.PlatformTxId, "", "", 1)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		}

		ts := utils.UTCUnixMilli(ctx)
		tipAmount, _ := decimal.NewFromString(trans.Amount)
		curGame, _ := utils.CacheGameFindOne("sexy", v.GameCode)
		// 提前收到取消小费
		if errors.Is(err, sql.ErrNoRows) {
			transArg := utils.TransactionArg{
				BillNo:      v.PlatformTxId,
				OperationNo: "",
				PlatformID:  modules.Sexy,
				Remark:      "advance_cancel:" + v.PlatformTxId,
				Amount:      tipAmount.Abs(),
				CreatedAt:   ts,
				GenType:     1,
				IsCmpl:      utils.GameIsCompliance(curGame),
				Provider:    "sexy",
			}
			err = utils.TransactionAdvanceCancel(mb, transArg)
			//err = utils.TransactionAdvanceCancelExecWithMap(mb, v.PlatformTxId, "", modules.Sexy, balance, decimal.Zero, ts, 1)
		} else {
			if trans.State == utils.OrderStateCancelled {
				continue
			}

			transArg := utils.TransactionArg{
				BillNo:      v.PlatformTxId,
				OperationNo: "",
				PlatformID:  modules.Sexy,
				Amount:      tipAmount.Abs(),
				CreatedAt:   ts,
				GenType:     1,
				IsCmpl:      utils.GameIsCompliance(curGame),
				Provider:    "sexy",
				CashType:    modules.TransactionBetCancel,
			}
			_, err = utils.TransactionAdd(mb, transArg)
			//_, err = utils.TransactionCancelExecWithMap(mb, v.PlatformTxId, "", modules.Sexy, balance, tipAmount.Abs(), ts, 1)
		}

		if err != nil {
			res.Balance, _ = balance.Truncate(3).Float64()
			if strings.HasPrefix(err.Error(), "Error 1062") {
				res.Status = "1038"
				res.Desc = "Duplicate transaction."
				return res
			}

			res.Status = "1045"
			res.Desc = "Add account statement failed."
			return res
		}

		balance, _ = utils.MemberBalance(mb.Uid)
	}

	res.Balance, _ = balance.Truncate(3).Float64()
	return res
}
