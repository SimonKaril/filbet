package modules

// EmailRecordDb email_record表
type EmailRecordDb struct {
	ID         string `json:"id" borm:"id"`
	Email      string `json:"email" borm:"email"`           // email
	Code       string `json:"code" borm:"code"`             // code
	Reason     string `json:"reason" borm:"reason"`         // reason
	State      int64  `json:"state" borm:"state"`           // 会员状态，0=正常 1=停用
	CreatedAt  int64  `json:"created_at" borm:"created_at"` // 创建时间
	UpdatedAt  int64  `json:"updated_at" borm:"updated_at"`
	ExpireAt   int64  `json:"expire_at" borm:"expire_at"`
	ConsumedAt int64  `json:"consumed_at" borm:"consumed_at"`
}
