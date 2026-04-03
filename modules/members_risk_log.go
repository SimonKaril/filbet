package modules

type MembersRiskLog struct {
	Id          string `json:"id" borm:"id"`
	Uid         string `json:"uid" borm:"uid"`
	Username    string `json:"username" borm:"username"`
	Phone       string `json:"phone" borm:"phone"`
	CreatedAt   int64  `json:"created_at" borm:"created_at"`
	CreatedName string `json:"created_name" borm:"created_name"`
	BeforeLevel int    `json:"before_level" borm:"before_level"`
	AfterLevel  int    `json:"after_level" borm:"after_level"`
	BeforTag    string `json:"befor_tag" borm:"befor_tag"`
	AfterTag    string `json:"after_tag" borm:"after_tag"`
	Explanation string `json:"explanation" borm:"explanation"`
	Remark      string `json:"remark" borm:"remark"`
}
