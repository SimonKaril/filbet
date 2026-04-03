package modules

type ChannelPromotionData struct {
	ID                 string `json:"id" borm:"id"`
	Day                int64  `json:"day" borm:"day"`                                     // yyyymmdd
	ChannelId          string `json:"channel_id" borm:"channel_id"`                       // 渠道ID
	PanelCost          string `json:"panel_cost" borm:"panel_cost"`                       // 面板消耗
	PanelCostUpdatedAt int64  `json:"panel_cost_updated_at" borm:"panel_cost_updated_at"` // 面板消耗更新时间
	Remark             string `json:"remark" borm:"remark"`                               // 备注
	UpdatedName        string `json:"updated_name" borm:"updated_name"`                   // 修改人
	UpdatedUid         string `json:"updated_uid" borm:"updated_uid"`                     // 修改人ID
	UpdatedAt          int64  `json:"updated_at" borm:"updated_at"`                       // 修改时间
}

type ChannelPromotionCostLog struct {
	ID          string `json:"id" borm:"id"`
	Day         int64  `json:"day" borm:"day"`               // yyyymmdd
	ChannelId   string `json:"channel_id" borm:"channel_id"` // 渠道ID
	PanelCost   string `json:"panel_cost" borm:"panel_cost"` // 面板消耗(变更后)
	UpdatedName string `json:"updated_name" borm:"updated_name"`
	UpdatedUid  string `json:"updated_uid" borm:"updated_uid"`
	CreatedAt   int64  `json:"created_at" borm:"created_at"` // 修改时间(毫秒)
}
