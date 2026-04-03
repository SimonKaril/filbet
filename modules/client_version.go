package modules

type ClientVersionDb struct {
	Id           string `json:"id" borm:"id"`
	Version      string `json:"version" borm:"version"`
	Ty           int    `json:"ty" borm:"ty"`
	UpgradeType  int    `json:"upgrade_type" borm:"upgrade_type"`
	Desc         string `json:"desc" borm:"desc"`
	DownloadLink string `json:"download_link" borm:"download_link"`
	Status       int    `json:"status" borm:"status"`
	CreatedUid   string `json:"created_uid" borm:"created_uid"`
	UpdatedUid   string `json:"updated_uid" borm:"updated_uid"`
	CreatedAt    int64  `json:"created_at" borm:"created_at"`
	UpdatedAt    int64  `json:"updated_at" borm:"updated_at"`
	OpenAt       int64  `json:"open_at" borm:"open_at"`
	CreatedName  string `json:"created_name" borm:"created_name"`
	UpdatedName  string `json:"updated_name" borm:"updated_name"`
	TaskId       uint64 `json:"task_id,omitempty" borm:"task_id"`
}
