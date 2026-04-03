package modules

type ChannelExchangeRate struct {
	ID          string `json:"id" borm:"id"`
	Day         int64  `json:"day" borm:"day"`                   // yyyymmdd
	Rate        string `json:"rate" borm:"rate"`                 // 汇率
	CreatorName string `json:"creator_name" borm:"creator_name"` // 创建人
	CreatorUid  string `json:"creator_uid" borm:"creator_uid"`   // 创建人ID
	CreatedAt   int64  `json:"created_at" borm:"created_at"`     // 创建时间
	UpdatedName string `json:"updated_name" borm:"updated_name"` // 修改人
	UpdatedUid  string `json:"updated_uid" borm:"updated_uid"`   // 修改人ID
	UpdatedAt   int64  `json:"updated_at" borm:"updated_at"`     // 修改时间
}
