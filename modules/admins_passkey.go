package modules

type AdminPasskeyDb struct {
	ID       string `json:"id" borm:"id"`
	Username string `json:"username" borm:"username"` // username
	Cmpl     int64  `json:"cmpl" borm:"cmpl"`         // cmpl 1 合规后台 2管理后台 3游戏集成后台 4 代理管理后台
	Passkey  string `json:"passkey" borm:"passkey"`   // passkey
}
