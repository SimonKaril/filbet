package utils

import (
	"fmt"
	"game/modules"
	"time"

	b "github.com/levi380/contrib/borm"
	"github.com/shopspring/decimal"
)

type CalOrderValidBetAmountArg struct {
	VenueTag    string
	GameClass   string
	ValidAmount decimal.Decimal
	NetAmount   decimal.Decimal
}

func CalOrderValidBetAmount(arg CalOrderValidBetAmountArg) decimal.Decimal {

	if arg.GameClass != modules.GameTypeCasino && arg.GameClass != modules.GameTypeTable {
		return arg.ValidAmount
	}

	if arg.ValidAmount.IsZero() {
		return arg.ValidAmount
	}

	//Live、Table注单有效流水逻辑
	//當 | GGR <= 投注金額 |，有效投注 = | GGR |
	//當 | GGR > 投注金額 |，有效投注額 = 投注金額
	//當 GGR = 0 時,有效投注額 = 0

	if arg.NetAmount.IsZero() {
		return decimal.Zero
	}

	netAmountAbs := arg.NetAmount.Abs()
	if arg.ValidAmount.GreaterThan(netAmountAbs) {
		return netAmountAbs
	}

	return arg.ValidAmount
}

func GameRecordDecreaseNetAmountByBillNoHash(billNoHash uint64, amount decimal.Decimal) (int, error) {

	if amount.IsZero() {
		return 0, nil
	}

	mag := amount.Abs()
	record := b.V{
		"net_amount": b.U(fmt.Sprintf("net_amount - %s", mag.String())),
		"updated_at": time.Now().UnixMilli(),
	}
	return b.Table(OrderDB, "tbl_game_record").Debug().Where(
		b.Eq("bill_no_hash", billNoHash),
	).Update(record)
}
