package modules

type BannerUsers struct {
	Id       string `json:"id" borm:"id"`               // 主键ID
	BannerId string `json:"banner_id" borm:"banner_id"` // 弹窗ID
	Uid      string `json:"uid" borm:"uid"`             // 会员ID
	Username string `json:"username" borm:"username"`   // 用户名
}
