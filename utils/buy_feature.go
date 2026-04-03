package utils

import (
	"fmt"
	"game/modules"
	"github.com/levi380/contrib/helper"
	"github.com/shopspring/decimal"
)

type BuyFeatureArgs struct {
	IsFirst          bool
	IsEndRound       bool
	ParentBillNoHash uint64
	TotalPayout      decimal.Decimal
	Game             modules.Game
	Member           modules.Member
	Record           modules.GameRecord
}

func ProduceBuyFeature(args BuyFeatureArgs) error {

	state := 1
	if args.IsEndRound {
		state = 2
	}

	curBillNo := args.Record.BillNoHash
	if args.IsFirst {
		//购买的时候强制父单号等子单号
		curBillNo = args.ParentBillNoHash
	}

	bf := modules.BuyFeature{
		Uid:           args.Member.Uid,
		Username:      args.Member.Username,
		Phone:         args.Member.Phone,
		ParentUid:     args.Member.ParentUid,
		ParentName:    args.Member.ParentName,
		Tester:        args.Member.Tester,
		ParentBillNo:  args.ParentBillNoHash,
		CurrentBillNo: curBillNo,
		VenueId:       args.Game.VenueId,
		VenueName:     args.Game.PlatformName,
		GameClass:     args.Game.GameType,
		GameId:        args.Game.Id,
		VenueGameId:   args.Game.GameId,
		State:         state,
		BetAmount:     args.Record.BetAmount,
		CurrNetAmount: args.Record.NetAmount,
	}

	payload, _ := helper.JsonMarshal(bf)
	_, err := modules.ProduceMessage(Prefix, modules.BetBuyFeatureQueue, payload)
	if err != nil {
		TgSend("ProduceBuyFeature.ERR %d %s %d %v", args.ParentBillNoHash, args.Game.PlatformName, args.Record.BillNoHash, err)
		fmt.Printf("ProduceBuyFeature.ERR %d %s %d %v\n", args.ParentBillNoHash, args.Game.PlatformName, args.Record.BillNoHash, err)
		return err
	}

	return nil
}
