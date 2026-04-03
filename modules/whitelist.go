package modules

// FbWhitelist  IP白名单
type WhitelistDb struct {
	ID          string `borm:"id" json:"id"`                     //  id
	Ip          string `borm:"ip" json:"ip"`                     //  ip地址
	Vest        string `borm:"vest" json:"vest"`                 //  ip归属
	Flags       int64  `borm:"flags" json:"flags"`               //  [1,2,3] 管理后台 客户端 导航站
	Note        string `borm:"note" json:"note"`                 //  备注
	UpdatedName string `borm:"updated_name" json:"updated_name"` //  操作人员
	UpdatedAt   int64  `borm:"updated_at" json:"updated_at"`     //  更新时间
	State       int64  `borm:"state" json:"state"`               //  1正常2删除
}
