package modules

// 用户信息变更日志表
type MembersChangeLogs struct {
	Id             int64  `borm:"id" json:"id"`                           // 主键ID
	Uid            int64  `borm:"uid" json:"uid"`                         // 用户ID
	Phone          string `borm:"phone" json:"phone"`                     // 手机号
	RealName       string `borm:"real_name" json:"real_name"`             // 用户真实姓名
	MemberStatus   int    `borm:"member_status" json:"member_status"`     // 会员状态：0 正常. 1 封禁
	ChangeType     int    `borm:"change_type" json:"change_type"`         // 变更类型：0更改手机号，1更改真实姓名，2更改会员状态，3绑定方式修改记录
	CreatedAt      int64  `borm:"created_at" json:"created_at"`           // 创建时间（时间戳）
	UpdatedAt      int64  `borm:"updated_at" json:"updated_at"`           // 更新时间（时间戳）
	BanOperator    string `borm:"ban_operator" json:"ban_operator"`       // 封禁操作人姓名
	BanReason      string `borm:"ban_reason" json:"ban_reason"`           // 封禁原因
	WithdrawMethod string `borm:"withdraw_method" json:"withdraw_method"` // 提现方式
	WithdrawStatus int64  `borm:"withdraw_status" json:"withdraw_status"` // 提现方式变动是否有效，0有效，1无效
}
