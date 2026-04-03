package modules

type MemberPlatform struct {
	ID        string `borm:"id" json:"id" db:"id"`
	Node      int    `borm:"node" json:"node" db:"node"`                   //游戏线路
	Phone     string `borm:"phone" json:"phone" db:"phone"`                //手机号
	Pid       string `borm:"pid" json:"pid" db:"pid"`                      //场馆ID
	Password  string `borm:"password" json:"password" db:"password"`       //平台密码
	State     int    `borm:"state" json:"state" db:"state"`                //状态:1=正常,2=锁定
	CreatedAt string `borm:"created_at" json:"created_at" db:"created_at"` //创建时间
}

type Platform struct {
	Id           string `json:"id" borm:"id"`
	VenueId      string `json:"venue_id" borm:"venue_id"`
	Name         string `json:"name" borm:"name"`
	EnName       string `json:"en_name" borm:"en_name"`
	ZhName       string `json:"zh_name" borm:"zh_name"`
	TwName       string `json:"tw_name" borm:"tw_name"`
	GameType     string `json:"game_type" borm:"game_type"`
	State        string `json:"state" borm:"state"`
	Maintained   string `json:"maintained" borm:"maintained"`
	Seq          int    `json:"seq" borm:"seq"`
	Logo         string `json:"logo" borm:"logo"`
	CreatedAt    int64  `json:"created_at" borm:"created_at"`
	UpdatedAt    int64  `json:"updated_at" borm:"updated_at"`
	UpdatedUid   string `json:"updated_uid" borm:"updated_uid"`
	UpdatedName  string `json:"updated_name" borm:"updated_name"`
	MaintainedSt int64  `json:"maintained_st" borm:"maintained_st"`
	MaintainedEt int64  `json:"maintained_et" borm:"maintained_et"`
}
