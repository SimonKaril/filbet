package modules

type ChannelDb struct {
	ID             string `json:"id,omitempty" borm:"id"`
	Name           string `json:"name,omitempty" borm:"name"`
	Remark         string `json:"remark,omitempty" borm:"remark"`
	SubdomainCount int64  `json:"subdomain_count,omitempty" borm:"subdomain_count"`
	Status         int64  `json:"status,omitempty" borm:"status"`
	CreateName     string `json:"create_name,omitempty" borm:"create_name"`
	CreatedUid     string `json:"created_uid,omitempty" borm:"created_uid"`
	UpdatedUid     string `json:"updated_uid,omitempty" borm:"updated_uid"`
	UpdatedName    string `json:"updated_name,omitempty" borm:"updated_name"`
	CreatedAt      int64  `json:"created_at,omitempty" borm:"created_at"`
	UpdatedAt      int64  `json:"updated_at,omitempty" borm:"updated_at"`
	Ty             string `json:"ty" borm:"ty"`
	BrandTy        string `json:"brand_ty" borm:"brand_ty"`
	KycTy          string `json:"kyc_ty" borm:"kyc_ty"`
}

type Channel struct {
	ID             string `json:"id,omitempty" borm:"id"`
	Name           string `json:"name,omitempty" borm:"name"`
	Remark         string `json:"remark,omitempty" borm:"remark"`
	Status         int64  `json:"status,omitempty" borm:"status"`
	CreatorName    string `json:"creator_name,omitempty" borm:"creator_name"`
	CreatedUid     string `json:"creator_uid,omitempty" borm:"creator_uid"`
	UpdatedUid     string `json:"updated_uid,omitempty" borm:"updated_uid"`
	UpdatedName    string `json:"updated_name,omitempty" borm:"updated_name"`
	CreatedAt      int64  `json:"created_at,omitempty" borm:"created_at"`
	UpdatedAt      int64  `json:"updated_at,omitempty" borm:"updated_at"`
	SubdomainCount int64  `json:"subdomain_count" borm:"subdomain_count"`
	Ty             int64  `json:"ty" borm:"ty"`
	BrandTy        int64  `json:"brand" borm:"brand"`
	KycTy          int64  `json:"kyc_ty" borm:"kyc_ty"`
	TyName         string `json:"ty_name" `
	BrandName      string `json:"brand_name" `
	KycName        string `json:"kyc_name" `
}
