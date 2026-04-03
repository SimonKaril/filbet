package modules

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	b "github.com/levi380/contrib/borm"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
)

// MemberTransaction 中心钱包账变表
type MemberTransaction struct {
	Id           string `json:"id" borm:"id" db:"id"`
	BillNo       string `json:"bill_no" borm:"bill_no" db:"bill_no"`                   //转账|充值|提现｜场馆ID
	Uid          string `json:"uid" borm:"uid" db:"uid"`                               //用户ID
	Username     string `json:"username" borm:"username" db:"username"`                //用户名
	PlayerName   string `json:"player_name" borm:"player_name" db:"player_name"`       //游戏帐号(仅场馆使用)
	PlatformId   string `json:"platform_id" borm:"platform_id" db:"platform_id"`       //场馆id
	OperationNo  string `json:"operation_no" borm:"operation_no" db:"operation_no"`    //操作号(仅场馆使用)
	CashType     int    `json:"cash_type" borm:"cash_type" db:"cash_type"`             //帐变类型
	BusinessType int    `json:"business_type" borm:"business_type" db:"business_type"` //业务类型
	Amount       string `json:"amount" borm:"amount" db:"amount"`                      //金额
	BeforeAmount string `json:"before_amount" borm:"before_amount" db:"before_amount"` //帐变前金额
	AfterAmount  string `json:"after_amount" borm:"after_amount" db:"after_amount"`    //帐变后金额
	CreatedAt    int64  `json:"created_at" borm:"created_at" db:"created_at"`          //帐变时间
	State        int    `json:"state" borm:"state" db:"state"`                         //状态(仅场馆业务类型使用) 1待结算 2已结算 3已取消 4重新结算
	Tester       int64  `json:"tester" borm:"tester" db:"tester"`                      //是否为测试帐号
	Remark       string `json:"remark" borm:"remark" db:"remark"`                      //备注
	OperatorUid  string `json:"operator_uid" borm:"operator_uid" db:"operator_uid"`    //操作人id
	OperatorName string `json:"operator_name" borm:"operator_name" db:"operator_name"` //操作人名
	Device       string `json:"device" borm:"device" db:"device"`                      // 操作终端
	Phone        string `json:"phone" borm:"phone" db:"phone"`                         //手机号
	NickName     string `json:"nick_name" borm:"nick_name" db:"nick_name"`             //昵称
	Vip          int64  `json:"vip" borm:"vip" db:"vip"`                               //vip等级
	CashTypeFmt  string `json:"cash_type_fmt"`
}

// TransactionMap 账变映射表
type TransactionMap struct {
	Id            string `json:"id" borm:"id"`
	TransactionId string `json:"transaction_id" borm:"transaction_id"`
	BillNo        string `json:"bill_no" borm:"bill_no"`           //转账|充值|提现｜场馆ID
	Uid           string `json:"uid" borm:"uid"`                   //用户ID
	PlatformId    string `json:"platform_id" borm:"platform_id"`   //场馆id
	OperationNo   string `json:"operation_no" borm:"operation_no"` //操作号(仅场馆使用)
	CashType      int    `json:"cash_type" borm:"cash_type"`       //帐变类型
	CreatedAt     int64  `json:"created_at" borm:"created_at"`     //帐变时间
}

type TransactionSavePayload struct {
	ID           string
	Amount       decimal.Decimal
	BeforeAmount decimal.Decimal
	AfterAmount  decimal.Decimal
	SaveAt       int64
	CashType     int
	BizType      int
	Ty           int // 1=总钱包 2=合规钱包 3=隐私钱包
	BillNo       string
	Remark       string
	PlatformId   string
	OperationNo  string
}

type TransactionArg struct {
	Db       *sql.DB
	Tx       *sql.Tx
	Rdb      *redis.ClusterClient
	CashType int
	BillNo   string
	Amount   decimal.Decimal
	Remark   string
}

func TransactionSub(mb Member, arg TransactionArg) error {

	lockKey := fmt.Sprintf("trx:sub:%s", mb.Uid)
	err := Lock(arg.Rdb, lockKey)
	if err != nil {
		return errors.New("lock")
	}

	defer LockRelease(arg.Rdb, lockKey)

	//检查uid
	uid, _ := strconv.ParseInt(mb.Uid, 10, 64)
	if uid == 0 {
		fmt.Println("TransactionSub.ParseUid.Failed", mb.Uid, arg.BillNo, arg.CashType)
		return errors.New("invalid uid")
	}

	//获取钱包
	wallet, err := MemberWalletGet(arg.Db, mb.Uid, false)
	if err != nil {
		fmt.Println("TransactionSub.Wallet.ERR", mb.Uid, err)
		return err
	}

	//检查总余额是否足够
	if arg.Amount.GreaterThan(wallet.TotalBalance) {
		return errors.New("insufficient balance")
	}

	transMap, err := TransactionMapFindOne(arg.Db, arg.CashType, mb.Uid, arg.BillNo)
	if err != nil {
		fmt.Println("TransactionSub.FindMap.ERR", mb.Uid, arg.BillNo, arg.CashType, err)
		return err
	}

	//幂等检查
	if transMap.TransactionId != "" {
		//此处表示账变已存在，直接退出
		fmt.Println("TransactionSub.Exist", mb.Uid, arg.BillNo, arg.CashType)
		return nil
	}

	//执行组装数据
	payloads, depData, totalPayloadId, diff, err := setupTransSubPayloads(mb, wallet, arg)
	if err != nil {
		fmt.Println("TransactionSub.setupPayloads.ERR", mb.Uid, arg.BillNo, arg.CashType, err)
		return errors.New("System error")
	}

	if depData.Id != "" {
		if _, err = b.Table(arg.Tx, "fb_deposits").Insert(&depData); err != nil {
			fmt.Println("TransactionSub.SaveDeposit.ERR", mb.Uid, arg.BillNo, arg.CashType, err)
			return err
		}
	}

	if err = BatchSaveTransaction(arg.Tx, mb, payloads...); err != nil {
		fmt.Println("TransactionSub.SaveTrans.ERR", mb.Uid, arg.BillNo, arg.CashType, err)
		return err
	}

	//保存 transaction map
	if err = saveTransactionMap(arg.Tx, arg.CashType, mb.Uid, totalPayloadId, arg.BillNo); err != nil {
		fmt.Println("TransactionSub.SaveMap.ERR", mb.Uid, arg.BillNo, arg.CashType, err)
		return err
	}

	//记录钱包转账记录
	record := b.V{
		"balance":     b.U(fmt.Sprintf("balance+%s-%s", diff.String(), arg.Amount.String())),
		"pri_balance": b.U(fmt.Sprintf("pri_balance-%s", diff.String())),
		"updated_at":  time.Now().UnixMilli(),
	}

	_, err = b.Table(arg.Tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
	if err != nil {
		fmt.Println("TransactionSub.UpdateBalance.ERR", mb.Uid, arg.BillNo, arg.CashType, err)
		return err
	}

	return nil
}

func TransactionAdd(mb Member, arg TransactionArg) error {

	lockKey := fmt.Sprintf("trx:add:%s", mb.Uid)
	err := Lock(arg.Rdb, lockKey)
	if err != nil {
		fmt.Println("TransactionAdd.Lock.ERR", mb.Uid, err)
		return errors.New("lock")
	}

	defer LockRelease(arg.Rdb, lockKey)

	//检查uid
	uid, err := strconv.ParseInt(mb.Uid, 10, 64)
	if err != nil || uid == 0 {
		fmt.Println("TransactionAdd.ParseUid.Failed", mb.Uid, arg.BillNo, arg.CashType, err)
		return errors.New("invalid uid")
	}

	//获得biz type
	bizType, err := GenBizTypeByCashType(arg.CashType)
	if err != nil {
		fmt.Println("TransactionAdd.BizType.ERR", mb.Uid, arg.BillNo, arg.CashType, err)
		return err
	}

	//获取钱包余额
	wallet, err := MemberWalletGet(arg.Db, mb.Uid, false)
	if err != nil {
		fmt.Println("TransactionAdd.Wallet.ERR", mb.Uid, err)
		return err
	}

	//幂等校验
	transMap, err := TransactionMapFindOne(arg.Db, arg.CashType, mb.Uid, arg.BillNo)
	if err != nil {
		fmt.Println("TransactionAdd.FindMap.ERR", mb.Uid, arg.BillNo, arg.CashType, err)
		return err
	}

	if transMap.TransactionId != "" {
		//此处表示账变已存在，直接退出
		fmt.Println("TransactionAdd.Exist", mb.Uid, arg.BillNo, arg.CashType)
		return nil
	}

	totalTransId, err := GenTransactionId(TotalWallet)
	if err != nil {
		fmt.Println("TransactionAdd.TotalWallet.ERR", mb.Uid, arg.BillNo, arg.CashType, err)
		return errors.New("System error")
	}
	//开始保存账变记录
	saveAt := time.Now().UnixMilli()
	totalPayload := TransactionSavePayload{
		ID:           totalTransId,
		Amount:       arg.Amount.Abs(),
		BeforeAmount: wallet.TotalBalance,
		AfterAmount:  wallet.TotalBalance.Add(arg.Amount.Abs()),
		SaveAt:       saveAt,
		CashType:     arg.CashType,
		BizType:      bizType,
		Ty:           TotalWallet,
		BillNo:       arg.BillNo,
		Remark:       arg.Remark,
	}

	cmplTransId, err := GenTransactionId(CompliantWallet)
	if err != nil {
		fmt.Println("TransactionAdd.CompliantWallet.ERR", mb.Uid, arg.BillNo, arg.CashType, err)
		return errors.New("System error")
	}

	cmplPayload := TransactionSavePayload{
		ID:           cmplTransId,
		Amount:       arg.Amount.Abs(),
		BeforeAmount: wallet.Balance,
		AfterAmount:  wallet.Balance.Add(arg.Amount.Abs()),
		SaveAt:       saveAt,
		CashType:     arg.CashType,
		BizType:      bizType,
		Ty:           CompliantWallet,
		BillNo:       arg.BillNo,
		Remark:       arg.Remark,
	}
	err = BatchSaveTransaction(arg.Tx, mb, totalPayload, cmplPayload)
	if err != nil {
		fmt.Println("TransactionAdd.Save.ERR", mb.Uid, arg.BillNo, arg.CashType, err)
		return err
	}

	//保存 transaction map
	err = saveTransactionMap(arg.Tx, arg.CashType, mb.Uid, totalTransId, arg.BillNo)
	if err != nil {
		fmt.Println("TransactionAdd.SaveMap.ERR", mb.Uid, arg.BillNo, arg.CashType, err)
		return err
	}

	//操作余额
	record := b.V{
		"balance":    b.U(fmt.Sprintf("balance+%s", arg.Amount.Abs().String())),
		"updated_at": saveAt,
	}

	_, err = b.Table(arg.Tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
	if err != nil {
		fmt.Println("TransactionAdd.UpdateBalance.ERR", mb.Uid, arg.BillNo, arg.CashType, err)
		return err
	}

	return nil
}

func TransactionMapFindOne(db *sql.DB, cashType int, uid, billNo string) (TransactionMap, error) {

	var transMap TransactionMap

	id := genTransMapId(cashType, uid, billNo)
	t := b.Table(db, "fb_bet_transaction_map").Debug()
	_, err := t.Fields("transaction_id").Where(b.Eq("id", id)).Limit(1).MasterSelect(&transMap)
	if err != nil {
		return transMap, err
	}

	return transMap, nil
}

func TransactionFindOneByMap(db *sql.DB, cashType int, uid, billNo string) (MemberTransaction, error) {

	var trans MemberTransaction
	transMap, err := TransactionMapFindOne(db, cashType, uid, billNo)
	if err != nil {
		return trans, err
	}

	if transMap.TransactionId == "" {
		return trans, nil
	}

	t := b.Table(db, "fb_balance_transaction").Debug()
	_, err = t.Where(b.Eq("id", transMap.TransactionId)).Limit(1).MasterSelect(&trans)
	if err != nil {
		return trans, err
	}

	return trans, nil
}

func CashTypeIsDeduct(cashType int) bool {

	deductions := map[int]bool{
		TransactionBet:               true,
		TransactionVenueTransferIn:   true,
		TransactionWithdraw:          true,
		TransactionAdjustmentSub:     true,
		TransactionResettleDeduction: true,
	}

	_, ok := deductions[cashType]
	return ok
}

// genTransMapId
func genTransMapId(cashType int, uid, billNo string) string {

	var buf bytes.Buffer

	buf.WriteString(uid)
	buf.WriteString(fmt.Sprintf("%d", cashType))
	buf.WriteString(billNo)

	return buf.String()
}

// GenBizTypeByCashType 获取biz type
func GenBizTypeByCashType(cashType int) (int, error) {

	rules := map[int]bool{
		TransactionMemberClass:  true,
		TransactionFinanceClass: true,
		TransactionGameClass:    true,
		TransactionPromoClass:   true,
	}

	key := (cashType / 1000) * 1000
	if rules[key] {
		return key, nil
	}

	return 0, fmt.Errorf("cash type [%d] undefined business type", cashType)
}

// saveTransaction 保存账变记录
func saveTransaction(tx *sql.Tx, mb Member, payload TransactionSavePayload) error {

	if tx == nil {
		return errors.New("save transaction err=tx is nil")
	}

	tab, err := GetTransTabByTy(payload.Ty)
	if err != nil {
		fmt.Println("saveTransaction.Ty.ERR", err)
		return err
	}

	id, err := GenId(tab)
	if err != nil {
		fmt.Println("saveTransaction.GenID.ERR", err)
		return err
	}

	trans := MemberTransaction{
		Id:           id,
		Device:       "0",
		Uid:          mb.Uid,
		Username:     mb.Username,
		Tester:       mb.Tester,
		Phone:        mb.Phone,
		NickName:     mb.NickName,
		Vip:          mb.Vip,
		BillNo:       payload.BillNo,
		CashType:     payload.CashType,
		BusinessType: payload.BizType,
		Amount:       payload.Amount.String(),
		BeforeAmount: payload.BeforeAmount.String(),
		AfterAmount:  payload.AfterAmount.String(),
		State:        2,
		Remark:       payload.Remark,
		OperationNo:  "",
		OperatorUid:  "0",
		PlatformId:   "0",
		CreatedAt:    payload.SaveAt,
	}

	if _, err = b.Table(tx, tab).Debug().Insert(&trans); err != nil {
		fmt.Println("saveTransaction.ERR", mb.Uid, payload.BillNo, payload.CashType, payload.Ty, err)
		return err
	}

	return nil
}

// BatchSaveTransaction 批量保存账变记录
func BatchSaveTransaction(tx *sql.Tx, mb Member, payloads ...TransactionSavePayload) error {

	var err error

	if len(payloads) == 0 {
		return nil
	}

	if tx == nil {
		return errors.New("batch save transaction err=tx is nil")
	}

	tabTrans := make(map[string][]MemberTransaction, 0)
	for _, payload := range payloads {

		if payload.ID == "" {
			continue
		}

		tab, err := GetTransTabByTy(payload.Ty)
		if err != nil {
			fmt.Println("BatchSaveTransaction.Ty.ERR", err)
			continue
		}

		if payload.PlatformId == "" {
			payload.PlatformId = "0"
		}

		data := MemberTransaction{
			Id:           payload.ID,
			Device:       "0",
			Uid:          mb.Uid,
			Username:     mb.Username,
			Tester:       mb.Tester,
			Phone:        mb.Phone,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			BillNo:       payload.BillNo,
			CashType:     payload.CashType,
			BusinessType: payload.BizType,
			Amount:       payload.Amount.String(),
			BeforeAmount: payload.BeforeAmount.String(),
			AfterAmount:  payload.AfterAmount.String(),
			State:        2,
			Remark:       payload.Remark,
			OperationNo:  payload.OperationNo,
			OperatorUid:  "0",
			PlatformId:   payload.PlatformId,
			CreatedAt:    payload.SaveAt,
		}

		tabTran, ok := tabTrans[tab]
		if !ok {
			tabTran = []MemberTransaction{data}
		} else {
			tabTran = append(tabTran, data)
		}
		tabTrans[tab] = tabTran
	}

	for tab, trans := range tabTrans {
		_, err = b.Table(tx, tab).Insert(&trans)
		if err != nil {
			return err
		}
	}

	return nil
}

// setupTransSubPayloads 余额扣减组装
func setupTransSubPayloads(mb Member, wallet MemberWallet, arg TransactionArg) (
	[]TransactionSavePayload, DepositDb, string, decimal.Decimal, error) {

	var (
		dep           DepositDb //补充的充值记录
		totalTransId  string
		transPayloads []TransactionSavePayload
	)

	//取得biz type
	bizType, err := GenBizTypeByCashType(arg.CashType)
	if err != nil {
		return transPayloads, dep, totalTransId, decimal.Zero, err
	}

	//开始组装
	ts := time.Now()
	saveAt := ts.UnixMilli()

	totalTransId, err = GenTransactionId(TotalWallet)
	if err != nil {
		return transPayloads, dep, totalTransId, decimal.Zero, err
	}

	transPayloads = append(transPayloads, TransactionSavePayload{
		ID:           totalTransId,
		Amount:       arg.Amount,
		BeforeAmount: wallet.TotalBalance,
		AfterAmount:  wallet.TotalBalance.Sub(arg.Amount),
		SaveAt:       saveAt,
		CashType:     arg.CashType,
		BizType:      bizType,
		Ty:           TotalWallet,
		BillNo:       arg.BillNo,
		Remark:       arg.Remark,
	})

	diff := wallet.Balance.Sub(arg.Amount)
	if diff.IsNegative() {

		priTransId, err := GenTransactionId(PrivacyWallet)
		if err != nil {
			return transPayloads, dep, totalTransId, decimal.Zero, err
		}

		depositAmount := wallet.PriBalance
		//合规钱包不足，此时需要隐私钱包转入
		transPayloads = append(transPayloads, TransactionSavePayload{
			ID:           priTransId,
			Amount:       depositAmount,
			BeforeAmount: wallet.PriBalance,
			AfterAmount:  wallet.PriBalance.Sub(depositAmount),
			SaveAt:       saveAt,
			CashType:     TransactionWalletTransferOut,
			BizType:      TransactionFinanceClass,
			Ty:           PrivacyWallet,
			BillNo:       arg.BillNo,
			Remark:       arg.Remark,
		})

		pri2CmplBizId, err := GenTransactionId(CompliantWallet)
		if err != nil {
			return transPayloads, dep, totalTransId, decimal.Zero, err
		}

		transPayloads = append(transPayloads, TransactionSavePayload{
			ID:           pri2CmplBizId,
			Amount:       depositAmount,
			BeforeAmount: wallet.Balance,
			AfterAmount:  wallet.Balance.Add(depositAmount),
			SaveAt:       saveAt,
			CashType:     TransactionDeposit,
			BizType:      TransactionFinanceClass,
			Ty:           CompliantWallet,
			BillNo:       arg.BillNo,
			Remark:       arg.Remark,
		})

		compliantBizId, err := GenTransactionId(CompliantWallet)
		if err != nil {
			return transPayloads, dep, totalTransId, decimal.Zero, err
		}

		transPayloads = append(transPayloads, TransactionSavePayload{
			ID:           compliantBizId,
			Amount:       arg.Amount.Abs(),
			BeforeAmount: wallet.Balance.Add(depositAmount),
			AfterAmount:  wallet.Balance.Add(depositAmount).Sub(arg.Amount),
			SaveAt:       saveAt + 1,
			CashType:     arg.CashType,
			BizType:      bizType,
			Ty:           CompliantWallet,
			BillNo:       arg.BillNo,
			Remark:       arg.Remark,
		})

		dep = SetupCompletedDeposit(arg.Rdb, mb, depositAmount, ts.Add(-2*time.Minute).UnixMilli(), saveAt)
		return transPayloads, dep, totalTransId, depositAmount, nil
	}

	compliantBizId, err := GenTransactionId(CompliantWallet)
	if err != nil {
		return transPayloads, dep, totalTransId, decimal.Zero, err
	}

	transPayloads = append(transPayloads, TransactionSavePayload{
		ID:           compliantBizId,
		Amount:       arg.Amount.Abs(),
		BeforeAmount: wallet.Balance,
		AfterAmount:  wallet.Balance.Sub(arg.Amount),
		SaveAt:       saveAt,
		CashType:     arg.CashType,
		BizType:      bizType,
		Ty:           2,
		BillNo:       arg.BillNo,
		Remark:       arg.Remark,
	})

	return transPayloads, dep, totalTransId, decimal.Zero, nil
}

// saveTransactionMap 保存账变映射表数据
func saveTransactionMap(tx *sql.Tx, cashType int, uid, transId, billNo string) error {

	transMap := TransactionMap{
		Id:            genTransMapId(cashType, uid, billNo),
		TransactionId: transId,
		BillNo:        billNo,
		Uid:           uid,
		PlatformId:    "0",
		OperationNo:   "",
		CashType:      cashType,
		CreatedAt:     time.Now().UnixMilli() / 1000,
	}

	_, err := b.Table(tx, "fb_bet_transaction_map").Insert(&transMap)
	return err
}

// getTransTab ty 1=总钱包 2=合规钱包 3=隐私钱包
func GetTransTabByTy(ty int) (string, error) {

	var tab string

	switch ty {
	case 1:
		tab = "fb_balance_transaction"
	case 2:
		tab = "fb_balance_transaction_cmpl"
	case 3:
		tab = "fb_balance_transaction_pri"
	default:
		return tab, fmt.Errorf("unknown ty:%d", ty)
	}

	return tab, nil
}
