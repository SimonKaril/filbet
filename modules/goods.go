package modules

type Goods struct {
	Id             string `json:"id" borm:"id"`                             // 商品id
	Name           string `json:"name" borm:"name"`                         // 商品名称
	NameTa         string `json:"name_ta" borm:"name_ta"`                   // 商品名称ta
	Summary        string `json:"summary" borm:"summary"`                   // 商品描述
	SummaryTa      string `json:"summary_ta" borm:"summary_ta"`             // 商品描述ta
	ProductType    int64  `json:"product_type" borm:"product_type"`         // 商品类型[1:虚拟商品 2:实物商品]
	ShowImg        string `json:"show_img" borm:"show_img"`                 // 首页展示图片
	Sort           int64  `json:"sort" borm:"sort"`                         // 排序
	SellStatus     int64  `json:"sell_status" borm:"sell_status"`           // 上下架[1:上架 2:下架]
	Stock          int64  `json:"stock" borm:"stock"`                       // 库存
	PriceFilcoin   string `json:"price_filcoin" borm:"price_filcoin"`       // 商城代币价值
	DeliverMethod  int64  `json:"deliver_method" borm:"deliver_method"`     // 发货方式 1自动发货 2人工发货 3到店领取 4人工发货或到店领取
	RechargeCardId string `json:"recharge_card_id" borm:"recharge_card_id"` // 充值卡id
	CreatedAt      int64  `json:"created_at" borm:"created_at"`             // 创建时间
	UpdatedAt      int64  `json:"updated_at" borm:"updated_at"`             // 更新时间
	UpdatedName    string `json:"updated_name" borm:"updated_name"`         // 更新人
	UpdatedUid     string `json:"updated_uid" borm:"updated_uid"`           // 更新人uid
}
