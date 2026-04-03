package modules

type MemberExtra struct {
	Uid                 string `json:"uid,omitempty" borm:"uid"`
	DisabledAt          int64  `json:"disabled_at,omitempty" borm:"disabled_at"`                       // 账号关闭时间
	GoogleUserId        string `borm:"google_user_id" db:"google_user_id" json:"google_user_id"`       // 谷歌用户ID
	GoogleEmail         string `borm:"google_email" db:"google_email" json:"google_email"`             // 谷歌邮箱
	FacebookUserId      string `borm:"facebook_user_id" db:"facebook_user_id" json:"facebook_user_id"` // facebook 用户id
	WalletPassword      string `borm:"wallet_password" db:"wallet_password" json:"wallet_password"`
	Skin                int64  `borm:"skin" db:"skin" json:"skin"`
	PhotoFrame          int64  `borm:"photo_frame" db:"photo_frame" json:"photo_frame"`
	DepositMultipleType int    `borm:"deposit_multiple_type" db:"deposit_multiple_type" json:"deposit_multiple_type"` //用户充值倍率类型 1平台配置 2用户配置
	DepositMultiple     string `borm:"deposit_multiple" db:"deposit_multiple" json:"deposit_multiple"`                //用户充值倍率
	//BlockState      int    `borm:"block_state" db:"block_state" json:"block_state"`
	BlockValidityAt int64 `borm:"block_validity_at" db:"block_validity_at" json:"block_validity_at"`
}
