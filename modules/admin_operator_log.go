package modules

type AdminOperatorLogDb struct {
	Id            string `borm:"id" json:"id" db:"id"`                                     //id
	UserName      string `borm:"username" json:"username" db:"username"`                   //用户名
	Uid           string `borm:"uid" json:"uid" db:"uid"`                                  //用户id
	Ip            string `borm:"ip" json:"ip" db:"ip"`                                     // ip地址
	CountryCode   string `borm:"country_code" json:"country_code" db:"country_code"`       // 国家code
	Phone         string `borm:"phone" json:"phone" db:"phone"`                            // 电话号码
	OperatorType  string `borm:"operator_type" json:"operator_type" db:"operator_type"`    // 操作类型
	Result        string `borm:"result" json:"result" db:"result"`                         // 内容
	BeforeBody    string `borm:"before_body" json:"before_body" db:"before_body"`          // 内容
	Body          string `borm:"body" json:"body" db:"body"`                               // 内容
	ClientId      string `borm:"client_id" json:"client_id" db:"client_id"`                // 客户端id
	ClientVersion string `borm:"client_version" json:"client_version" db:"client_version"` // 客户端版本
	RegDeviceNo   string `borm:"reg_device_no" json:"reg_device_no" db:"reg_device_no"`    // 设备ID
	State         int64  `borm:"state" json:"state" db:"state"`                            // 提交结果 1成功  0失败
	CreatedAt     int64  `borm:"created_at" json:"created_at" db:"created_at"`             // 提交时间
	TimeConsuming int64  `borm:"time_consuming" json:"time_consuming" db:"time_consuming"` // 耗时毫秒
	TimeResponse  int64  `borm:"time_response" json:"time_response" db:"time_response"`    // 耗时毫秒
	Cmpl          int64  `borm:"cmpl" json:"cmpl" db:"cmpl"`                               // cmpl
}
