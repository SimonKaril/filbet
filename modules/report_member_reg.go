package modules

// ReportMemberRegDb 新增用户报表
type ReportMemberRegDb struct {
	ID                    string `json:"id" borm:"id"`                                             // ID
	Day                   int64  `json:"day" borm:"day"`                                           // 年月日
	RegTotal              int64  `json:"reg_total" borm:"reg_total"`                               // 累计会员数量
	Reg                   int64  `json:"reg" borm:"reg"`                                           // 新增注册数
	RegDetail             string `json:"reg_detail" borm:"reg_detail"`                             // 注册明细
	RegFirstDeposit       int64  `json:"reg_first_deposit" borm:"reg_first_deposit"`               // 转化首存数
	RegFirstDepositDetail string `json:"reg_first_deposit_detail" borm:"reg_first_deposit_detail"` // 注册首存明细
	ReportType            int    `json:"report_type" borm:"report_type"`                           // 报表类型
	FirstDeposit          int64  `json:"first_deposit" borm:"first_deposit"`                       // 新增首存数
	FirstDepositAmount    string `json:"first_deposit_amount" borm:"first_deposit_amount"`         // 首存金额
	FirstDepositDetail    string `json:"first_deposit_detail" borm:"first_deposit_detail"`         // 首存明细
	SecondDeposit         int64  `json:"second_deposit" borm:"second_deposit"`                     // 二存数
	SecondDepositAmount   string `json:"second_deposit_amount" borm:"second_deposit_amount"`       // 二存金额
	ThirdDeposit          int64  `json:"third_deposit" borm:"third_deposit"`                       // 三存数
	ThirdDepositAmount    string `json:"third_deposit_amount" borm:"third_deposit_amount"`         // 三存金额
	Bonus                 string `json:"bonus" borm:"bonus"`                                       // 当日礼金
	BonusDetail           string `json:"bonus_detail" borm:"bonus_detail"`                         // 礼金明细
	CreatedAt             int64  `json:"created_at" borm:"created_at"`                             // 创建时间
}
