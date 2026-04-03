package modules

type MallOrder struct {
	Id              string `json:"id" borm:"id"`                             // 订单id
	Uid             string `json:"uid" borm:"uid"`                           // uid
	Username        string `json:"username" borm:"username"`                 // 用户名
	Phone           string `json:"phone" borm:"phone"`                       // 手机号
	ProductId       string `json:"product_id" borm:"product_id"`             // 商品id
	ProductName     string `json:"product_name" borm:"product_name"`         // 商品名称
	ProductType     int64  `json:"product_type" borm:"product_type"`         // 商品类型[1:虚拟商品 2:实物商品]
	DeliverMethod   int64  `json:"deliver_method" borm:"deliver_method"`     // 发货方式 1自动发货 2人工发货 3到店领取 4人工发货或到店领取
	TokenPrice      string `json:"token_price" borm:"token_price"`           // 商城代币价值
	Quantity        int64  `json:"quantity" borm:"quantity"`                 // 购买数量
	PayAmount       string `json:"pay_amount" borm:"pay_amount"`             // 付款金额
	RechargeAmount  string `json:"recharge_amount" borm:"recharge_amount"`   // 充值的批索
	ReceiveType     int64  `json:"receive_type" borm:"receive_type"`         // 兑换方式[1=自提 2=快递]
	StoreAddress    string `json:"store_address" borm:"store_address"`       // 门店地址
	DeliveryAddress string `json:"delivery_address" borm:"delivery_address"` // 快递收货地址
	RecipientName   string `json:"recipient_name" borm:"recipient_name"`     // 收件人姓名
	PhoneNumber     string `json:"phone_number" borm:"phone_number"`         // 收件人手机号
	Email           string `json:"email" borm:"email"`                       // 收件人邮箱
	DeliverStatus   int64  `json:"deliver_status" borm:"deliver_status"`     // 发货状态[1已自动给发货 2待人工发货 3已人工发货 4待领取 5已领取]
	DeliverTime     int64  `json:"deliver_time" borm:"deliver_time"`         // 发货时间
	DeliverName     string `json:"deliver_name" borm:"deliver_name"`         // 发货人
	DeliverEditNum  int64  `json:"deliver_edit_num" borm:"deliver_edit_num"` // 发货信息修改次数
	DeliverInfo     string `json:"deliver_info" borm:"deliver_info"`         // 发货信息
	SubmitAt        int64  `json:"submit_at" borm:"submit_at"`               // 提交时间
	TransAt         int64  `json:"trans_at" borm:"trans_at"`                 // 成交时间
	UpdatedAt       int64  `json:"updated_at" borm:"updated_at"`             // 更新时间
	UpdatedName     string `json:"updated_name" borm:"updated_name"`         // 更新人
	UpdatedUid      string `json:"updated_uid" borm:"updated_uid"`           // 更新人uid
	ProductImg      string `borm:"product_img" json:"product_img"`           // 商品图片
}
