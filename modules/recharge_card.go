package modules

type RechargeCard struct {
	Id          string `json:"id" borm:"id"`                     // id
	Name        string `json:"name" borm:"name"`                 // 充值卡名称
	Amount      string `json:"amount" borm:"amount"`             // 充值金额
	Multiple    string `json:"multiple" borm:"multiple"`         // 打码倍数
	CreatedAt   int64  `json:"created_at" borm:"created_at"`     // 创建时间
	UpdatedAt   int64  `json:"updated_at" borm:"updated_at"`     // 更新时间
	UpdatedName string `json:"updated_name" borm:"updated_name"` // 更新人
	UpdatedUid  string `json:"updated_uid" borm:"updated_uid"`   // 更新人uid
}
