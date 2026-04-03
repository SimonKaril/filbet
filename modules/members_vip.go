package modules

// MembersVipDb 会员vip表
type MembersVipDb struct {
	Level       int64  `json:"level" borm:"level"`               // 等级
	Ty          string `json:"ty" borm:"ty"`                     // 等级区间名称
	Xp          string `json:"xp" borm:"xp"`                     // 经验
	Upgrade     string `json:"upgrade" borm:"upgrade"`           // 升级奖金
	Birthday    string `json:"birthday" borm:"birthday"`         // 生日奖金
	Multiple    string `json:"multiple" borm:"multiple"`         // 打码倍数
	Img         string `json:"img" borm:"img"`                   // 等级区间图标
	CreatedAt   int64  `json:"created_at" borm:"created_at"`     // 创建时间
	UpdatedAt   int64  `json:"updated_at" borm:"updated_at"`     // 更新时间
	UpdatedUid  int64  `json:"updated_uid" borm:"updated_uid"`   // 维护人ID
	UpdatedName string `json:"updated_name" borm:"updated_name"` // 维护人名称
}
