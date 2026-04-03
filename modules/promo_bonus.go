package modules

// PromoBonusDb 活动公共彩金记录表
type PromoBonusDb struct {
	ID          string `json:"id,omitempty" db:"id" borm:"id"`
	Uid         string `json:"uid,omitempty" db:"uid" borm:"uid"`                            // 用户ID
	Username    string `json:"username,omitempty" db:"username" borm:"username"`             // 用户名
	ParentUid   string `json:"parent_uid,omitempty" db:"parent_uid" borm:"parent_uid"`       // 上级UID
	ParentName  string `json:"parent_name,omitempty" db:"parent_name" borm:"parent_name"`    // 上级用户名
	ActivityId  string `json:"activity_id,omitempty" db:"activity_id" borm:"activity_id"`    // 活动ID
	CashType    int64  `json:"cash_type,omitempty" db:"cash_type" borm:"cash_type"`          // 活动类型
	Bonus       string `json:"bonus,omitempty" db:"bonus" borm:"bonus"`                      // 活动奖金金额
	Multiple    string `json:"multiple,omitempty" db:"multiple" borm:"multiple"`             // 打码倍数
	CreatedAt   int64  `json:"created_at,omitempty" db:"created_at" borm:"created_at"`       // 创建时间
	UpdatedAt   int64  `json:"updated_at,omitempty" db:"updated_at" borm:"updated_at"`       // 更新时间
	ReviewState int    `json:"review_state,omitempty" db:"review_state" borm:"review_state"` // 审核状态
	ReviewAt    int64  `json:"review_at,omitempty" db:"review_at" borm:"review_at"`          // 审核时间
	ReviewUid   string `json:"review_uid,omitempty" db:"review_uid" borm:"review_uid"`       // 审核人uid
	ReviewName  string `json:"review_name,omitempty" db:"review_name" borm:"review_name"`    // 审核人名
	Remark      string `json:"remark,omitempty" db:"remark" borm:"remark"`                   // 备注
	CreatedName string `json:"created_name,omitempty" db:"created_name" borm:"created_name"` // 创建人
	SiteId      int64  `json:"site_id,omitempty" db:"site_id" borm:"site_id"`                // site_id

}
