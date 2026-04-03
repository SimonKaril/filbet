package modules

// FeedbackTemplateDb feedback_template表
type FeedbackTemplateDb struct {
	ID          string `json:"id" borm:"id"`
	Content     string `borm:"content" json:"content" db:"content"`
	State       int    `borm:"state" json:"state" db:"state"`
	CreatorName string `json:"creator_name,omitempty" borm:"creator_name"`
	CreatedUid  string `json:"creator_uid,omitempty" borm:"creator_uid"`
	UpdatedUid  string `json:"updated_uid,omitempty" borm:"updated_uid"`
	UpdatedName string `json:"updated_name,omitempty" borm:"updated_name"`
	CreatedAt   int64  `json:"created_at,omitempty" borm:"created_at"`
	UpdatedAt   int64  `json:"updated_at,omitempty" borm:"updated_at"`
}
