package modules

// FeedbackDb feedback表
type FeedbackDb struct {
	ID              string `json:"id" borm:"id"`
	Uid             string `borm:"uid" db:"uid" json:"uid"`
	Description     string `borm:"description" db:"description" json:"description"`
	PictureList     string `borm:"picture_list" db:"picture_list" json:"picture_list"`
	CategoryId      string `borm:"category_id" db:"category_id" json:"category_id"`
	State           int    `borm:"state" json:"state" db:"state"`
	ReplyContent    string `borm:"reply_content" db:"reply_content" json:"reply_content"`
	IsRead          int    `borm:"is_read" db:"is_read" json:"is_read"`
	ReplyUid        string `borm:"reply_uid" db:"reply_uid" json:"reply_uid"`
	ReplyAt         int    `borm:"reply_at" db:"reply_at" json:"reply_at"`
	ReplyType       int    `borm:"reply_type" db:"reply_type" json:"reply_type"`
	UpdatedReplyUid string `borm:"updated_reply_uid" db:"updated_reply_uid" json:"updated_reply_uid"`
	UpdatedReplyAt  int64  `borm:"updated_reply_at" db:"updated_reply_at" json:"updated_reply_at"`
	CreatedAt       int64  `json:"created_at" borm:"created_at"` // 创建时间
	UpdatedAt       int64  `json:"updated_at" borm:"updated_at"`
}
