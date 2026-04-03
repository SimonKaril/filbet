package modules

type MembersDeviceRecord struct {
	Uid           string `json:"uid,omitempty" borm:"uid"`
	LoginDeviceNo string `json:"login_device_no,omitempty" borm:"login_device_no"` // 登录的设备号
	LoginAt       int64  `json:"login_at" borm:"login_at"`                         // 登录时间
}
