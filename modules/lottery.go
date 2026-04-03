package modules

// PromoLotteryUserList 抽奖活动总用户名单
type PromoLotteryUserList struct {
	ID              int64  `json:"id" borm:"id"`
	Uid             string `json:"uid" borm:"uid"`                             // uid
	Pid             string `json:"pid" borm:"pid"`                             // 活动ID
	Level           string `json:"level" borm:"level"`                         // 等级
	Username        string `json:"username" borm:"username"`                   // 用户名
	Phone           string `json:"phone" borm:"phone"`                         // phone
	OperatorName    string `json:"operator_name" borm:"operator_name"`         // 操作人
	OperatorTime    int64  `json:"operator_time" borm:"operator_time"`         // 操作时间
	IsDel           int64  `json:"is_del" borm:"is_del"`                       // 0正常，1删除
	DelTime         int64  `json:"del_time" borm:"del_time"`                   // del时间
	DelOperatorName string `json:"del_operator_name" borm:"del_operator_name"` // del操作人
	CreatedAt       int64  `json:"created_at" borm:"created_at"`               // 创建时间
}

// PromoLotteryTask 抽奖任务
type PromoLotteryTask struct {
	ID           string `json:"id" borm:"id"`
	UserNum      int64  `json:"user_num" borm:"user_num"`           // 用户数
	Pid          string `json:"pid" borm:"pid"`                     // 活动ID
	LotteryNum   int64  `json:"lottery_num" borm:"lottery_num"`     // 中奖数
	URL          string `json:"url" borm:"url"`                     // url
	LotteryUser  string `json:"lottery_user" borm:"lottery_user"`   // lottery_user
	Users        string `json:"users" borm:"users"`                 // users
	State        int64  `json:"state" borm:"state"`                 // 活动状态0未抽取,1已抽取
	OperatorName string `json:"operator_name" borm:"operator_name"` // 创建人
	LotteryTime  int64  `json:"lottery_time" borm:"lottery_time"`   // 操作时间
	CreatedAt    int64  `json:"created_at" borm:"created_at"`       // 创建时间
	ActivityName string `json:"activity_name"`
}
