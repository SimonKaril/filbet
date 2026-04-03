package modules

type AdminGroupDb struct {
	Gid              string `json:"gid" borm:"gid"`
	Name             string `json:"name" borm:"name"`                           //组名
	Permission       string `json:"permission" borm:"permission"`               //权限模块ID
	ButtonPermission string `json:"button_permission" borm:"button_permission"` //按钮权限模块ID
	Noted            string `json:"noted" borm:"noted"`                         //备注信息
	Pid              string `json:"pid" borm:"pid"`                             //父节点ID
	Pname            string `json:"pname" borm:"pname"`                         //父节点名
	State            int    `json:"state" borm:"state"`                         //1:开启2:关闭3:删除
	Sortlevel        string `json:"sortlevel" borm:"sortlevel"`
	Total            int    `json:"total" borm:"total"`
	UpdatedName      string `json:"update_name" borm:"update_name"` // 修改人
	UpdateAt         uint32 `json:"update_at" borm:"update_at"`     //更新时间
	CreateAt         uint32 `json:"create_at" borm:"create_at"`     //创建时间
	Cmpl             int64  `json:"cmpl" borm:"cmpl"`               // cmpl 1 合规后台 2管理后台
}
