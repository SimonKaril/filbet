package modules

type Domain struct {
	DomainId    string `json:"domain_id" borm:"domain_id"`   // 域名ID
	Domain      string `json:"domain" borm:"domain"`         // 域名
	Desc        string `json:"desc" borm:"desc"`             // 域名描述
	State       int    `json:"state" borm:"state"`           // 状态 1启用 2禁用
	CreatedAt   int64  `json:"created_at" borm:"created_at"` // 创建时间
	CreateName  string `json:"create_name" borm:"create_name"`
	CreatedUid  string `json:"created_uid" borm:"created_uid"`
	UpdatedAt   int64  `json:"updated_at" borm:"updated_at"`     // 修改时间
	UpdatedUid  string `json:"updated_uid" borm:"updated_uid"`   // 修改人ID
	UpdatedName string `json:"updated_name" borm:"updated_name"` // 修改人
	ChannelTy   string `json:"channel_ty" borm:"channel_ty"`
	StoreTy     string `json:"store_ty" borm:"store_ty"`
	AgentTy     string `json:"agent_ty" borm:"agent_ty"`
}

type AgencyDomain struct {
	Id          string `json:"id" borm:"id"`
	Ty          int    `json:"ty" borm:"ty"`
	Domain      string `json:"domain" borm:"domain"`
	Uid         string `json:"uid" borm:"uid"`
	Username    string `json:"username" borm:"username"`
	Remark      string `json:"remark" borm:"remark"`
	State       int    `json:"state" borm:"state"`
	CreatedAt   int64  `json:"created_at" borm:"created_at"`
	CreatedName string `json:"created_name" borm:"created_name"`
	UpdateAt    int64  `json:"update_at" borm:"update_at"`
	UpdatedName string `json:"updated_name" borm:"updated_name"`
}
