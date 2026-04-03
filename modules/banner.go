package modules

type BannerData struct {
	D []Banner `json:"d" cbor:"d"`
	T int64    `json:"t" cbor:"t"`
	S int64    `json:"s" cbor:"s"`
}

type Banner struct {
	Id          string `json:"id" borm:"id"`
	Type        int    `json:"type" borm:"type"`
	Tags        string `json:"tags" borm:"tags"`
	Url         string `json:"url" borm:"url"`
	LinkPc      string `json:"link_pc" borm:"link_pc"`
	LinkH5      string `json:"link_h5" borm:"link_h5"`
	LinkApp     string `json:"link_app" borm:"link_app"`
	BackColor   string `json:"back_color" borm:"back_color"`
	State       int    `json:"state" borm:"state"`
	IsDelete    int    `json:"is_delete" borm:"is_delete"`
	Seq         int    `json:"seq" borm:"seq"`
	CreatedAt   int64  `json:"created_at" borm:"created_at"`
	UpdatedAt   int64  `json:"updated_at" borm:"updated_at"`
	UpdatedUid  string `json:"updated_uid" borm:"updated_uid"`
	UpdatedName string `json:"updated_name" borm:"updated_name"`
}

type BannerDataNew struct {
	D []BannerNew `json:"d" cbor:"d"`
	T int64       `json:"t" cbor:"t"`
	S int64       `json:"s" cbor:"s"`
}

type BannerNew struct {
	Id           string `json:"id" borm:"id"`
	Url          string `json:"url" borm:"url"`
	LinkType     int    `json:"link_type" borm:"link_type"`
	LinkH5       string `json:"link_h5" borm:"link_h5"`
	LinkApp      string `json:"link_app" borm:"link_app"`
	BackColor    string `json:"back_color" borm:"back_color"`
	StartTime    int64  `json:"start_time" borm:"start_time"`
	EndTime      int64  `json:"end_time" borm:"end_time"`
	State        int    `json:"state" borm:"state"`
	IsDelete     int    `json:"is_delete" borm:"is_delete"`
	Seq          int    `json:"seq" borm:"seq"`
	Ty           string `json:"ty" borm:"ty"`
	Category     string `json:"category" borm:"category"`
	Content      string `json:"content" borm:"content"`
	Remark       string `json:"remark" borm:"remark"`
	CreatedAt    int64  `json:"created_at" borm:"created_at"`
	CreatedUid   string `json:"created_uid" borm:"created_uid"`
	CreatedName  string `json:"created_name" borm:"created_name"`
	UpdatedAt    int64  `json:"updated_at" borm:"updated_at"`
	UpdatedUid   string `json:"updated_uid" borm:"updated_uid"`
	UpdatedName  string `json:"updated_name" borm:"updated_name"`
	GoogleCode   int    `json:"google_code"`
	Frequency    int64  `json:"frequency" borm:"frequency"`         // 弹窗出现频率(1-每天一次,2-每次登录弹一次)
	VisibleType  int64  `json:"visible_type" borm:"visible_type"`   // 可见范围(1-全部会员,2-指定等级,3-指定名单)
	LevelList    string `json:"level_list" borm:"level_list"`       // 指定会员等级(逗号分隔)
	PicType      int    `json:"pic_type" borm:"pic_type"`           // 1newcomer2daily
	ActivityId   string `json:"activity_id" borm:"activity_id"`     // 1newcomer2daily
	ActivityTy   string `json:"activity_ty" borm:"activity_ty"`     // 1newcomer2daily
	ActivityName string `json:"activity_name" borm:"activity_name"` // 活动名称
	Title        string `json:"title" borm:"title"`
}
