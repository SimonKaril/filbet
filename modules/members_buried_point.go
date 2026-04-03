package modules

type MembersBuriedPoint struct {
	Uid       string `json:"uid,omitempty" borm:"uid"`
	AdId      string `json:"ad_id,omitempty" borm:"ad_id"`           // 广告ID
	AdcId     string `json:"adc_id,omitempty" borm:"adc_id"`         // 广告三方客户ID
	GAdId     string `json:"gad_id,omitempty" borm:"gad_id"`         // 广告ID(全站埋点)
	GAdcId    string `json:"gadc_id,omitempty" borm:"gadc_id"`       // 广告三方客ID(全站埋点户)
	EUID      string `json:"euid,omitempty" borm:"euid"`             // EngageLab埋点EUID
	MaRId     string `json:"ma_rid,omitempty" borm:"ma_rid"`         // MA的registration_id
	Fbp       string `json:"fbp,omitempty" borm:"fbp"`               // Facebook的fbp
	Fbc       string `json:"fbc,omitempty" borm:"fbc"`               // Facebook的fbc
	Ch2Id     string `json:"ch2id,omitempty" borm:"ch2id"`           // 推广渠道广告ID
	Ch2cId    string `json:"ch2cid,omitempty" borm:"ch2cid"`         // 推广渠道广告客户ID
	Ttclid    string `json:"ttclid,omitempty" borm:"ttclid"`         // tk 跟踪id
	Ttp       string `json:"ttp,omitempty" borm:"ttp"`               // tk cookie ID
	Utm       string `json:"utm,omitempty" borm:"utm"`               //
	Gclid     string `json:"gclid,omitempty" borm:"gclid"`           //
	Gbraid    string `json:"gbraid,omitempty" borm:"gbraid"`         //
	Wbraid    string `json:"wbraid,omitempty" borm:"wbraid"`         //
	Ga        string `json:"ga,omitempty" borm:"ga"`                 //
	UserAgent string `json:"user_agent,omitempty" borm:"user_agent"` //
	Ip        string `json:"ip,omitempty" borm:"ip"`
	VisitorId string `json:"visitor_id,omitempty" borm:"visitor_id"`
}
